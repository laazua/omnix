package httpapi

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"omnix/internal/domain"
	"omnix/internal/notify"
	"omnix/internal/store"
	"strconv"
	"strings"
	"unicode/utf8"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

const maxJSONBodyBytes = 1 << 20 // 1MiB

func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func (a *App) apiMe(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	if u == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "未登录", "csrf": csrfFromContext(r)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"username": u.Username, "role": u.Role, "roles": u.Roles,
			"role_ids": u.RoleIDs, "permissions": u.Permissions,
		},
		"csrf": csrfFromContext(r),
	})
}

func (a *App) apiLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	ip := clientIP(r)
	key := loginLimitKey(ip, in.Username)
	ipKey := loginLimitKey(ip, "")
	if ok, _ := defaultLoginLimiter.allow(ipKey); !ok {
		writeAPIError(w, http.StatusTooManyRequests, "登录尝试过于频繁，请稍后再试")
		return
	}
	if ok, _ := defaultLoginLimiter.allow(key); !ok {
		writeAPIError(w, http.StatusTooManyRequests, "登录尝试过于频繁，请稍后再试")
		return
	}

	user, err := store.GetUser(in.Username)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if user == nil || !store.VerifyPassword(in.Password, user.PasswordHash) {
		defaultLoginLimiter.fail(ipKey)
		defaultLoginLimiter.fail(key)
		writeAPIError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	defaultLoginLimiter.reset(key)
	setSession(w, r, user.Username)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiLogout(w http.ResponseWriter, r *http.Request) {
	clearSession(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) internalAPIError(w http.ResponseWriter, err error) {
	writeAPIError(w, http.StatusInternalServerError, err.Error())
}

func apiRequireLogin(w http.ResponseWriter, r *http.Request) *domain.User {
	u := currentUser(r)
	if u == nil {
		writeAPIError(w, http.StatusUnauthorized, "未登录")
		return nil
	}
	return u
}

func parseIDParam(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeAPIError(w, http.StatusBadRequest, "无效ID")
		return 0, false
	}
	return id, true
}

func resourceToMap(r domain.Resource) map[string]any {
	return map[string]any{
		"id": r.ID, "name": r.Name, "type": r.Type, "provider": r.Provider,
		"external_id": r.ExternalID, "cloud_account_id": r.CloudAccountIDValue(),
		"spec": r.Spec, "ip": r.IP, "private_ip": r.PrivateIP,
		"region": r.Region, "status": r.Status, "owner": r.Owner, "department": r.Department,
		"business_system": r.BusinessSystem, "cost_center": r.CostCenter,
		"purchased_on": r.PurchasedOn, "expires_on": r.ExpiresOn, "billing_cycle": r.BillingCycle,
		"cost_amount": r.CostAmount, "currency": r.Currency, "released_at": r.ReleasedAt,
		"tags": r.Tags, "notes": r.Notes, "created_at": r.CreatedAt, "updated_at": r.UpdatedAt,
	}
}

func (a *App) apiResources(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "resource.list") == nil {
		return
	}
	q := r.URL.Query().Get("q")
	rtype := r.URL.Query().Get("type")
	status := r.URL.Query().Get("status")
	department := r.URL.Query().Get("department")
	holding := r.URL.Query().Get("holding")
	if holding == "" {
		holding = "current"
	}
	expiring := r.URL.Query().Get("expiring")
	resources, err := store.ListResources(q, rtype, status, department, holding, expiring)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if resources == nil {
		resources = []domain.Resource{}
	}
	departments, err := store.ListDepartments()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if departments == nil {
		departments = []string{}
	}
	out := make([]map[string]any, 0, len(resources))
	for _, rr := range resources {
		out = append(out, resourceToMap(rr))
	}
	var syncStatus any
	var hasSync bool
	if a.syncer != nil {
		if st, ok := a.syncer.LastStatus(); ok {
			syncStatus = st
			hasSync = true
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": out, "resources": out, "departments": departments,
		"types": domain.Types, "statuses": domain.Statuses, "billing_cycles": domain.BillingCycles,
		"q": q, "type": rtype, "status": status, "department": department,
		"holding": holding, "expiring": expiring,
		"syncStatus": syncStatus, "hasSyncStatus": hasSync,
	})
}

func stringMapFromAny(m map[string]any) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		switch x := v.(type) {
		case string:
			out[k] = x
		case float64:
			out[k] = strconv.FormatInt(int64(x), 10)
		case bool:
			if x {
				out[k] = "true"
			} else {
				out[k] = "false"
			}
		case nil:
			out[k] = ""
		}
	}
	return out
}

func (a *App) apiResourceCreate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.manage")
	if u == nil {
		return
	}
	var raw map[string]any
	if err := readJSON(w, r, &raw); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	in := stringMapFromAny(raw)
	id, warnings, err := store.CreateResource(in, u.Username)
	if err != nil {
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"errors": ve.Messages})
			return
		}
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "warnings": warnings})
}

func (a *App) apiResourceDetail(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "resource.list") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	res, err := store.GetResource(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if res == nil {
		writeAPIError(w, http.StatusNotFound, "资源不存在")
		return
	}
	logs, err := store.ListLogs(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	logItems := make([]map[string]any, 0, len(logs))
	for _, l := range logs {
		logItems = append(logItems, map[string]any{"id": l.ID, "actor": l.Actor, "action": l.Action, "changes": l.Changes, "created_at": l.CreatedAt, "rows": l.Rows()})
	}
	actionLogs, err := store.ListActionLogs(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	acts := matchActions(a.actions, *res)
	// hide callback token from requester? we do in template; do same here
	u := currentUser(r)
	if u != nil && !userHas(u, "resource.manage") {
		for i := range actionLogs {
			actionLogs[i].CallbackToken = ""
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"resource": resourceToMap(*res), "logs": logItems, "actionLogs": actionLogs, "actions": acts,
		"types": domain.Types, "statuses": domain.Statuses,
	})
}

func (a *App) apiResourceUpdate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.manage")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	var raw map[string]any
	if err := readJSON(w, r, &raw); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	in := stringMapFromAny(raw)
	changes, warnings, err := store.UpdateResource(id, in, u.Username)
	if err != nil {
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"errors": ve.Messages})
			return
		}
		a.internalAPIError(w, err)
		return
	}
	if changes == nil && warnings == nil {
		writeAPIError(w, http.StatusNotFound, "不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "warnings": warnings})
}

func (a *App) apiResourceDelete(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.manage")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	okDel, err := store.DeleteResource(id, u.Username)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if !okDel {
		writeAPIError(w, http.StatusNotFound, "资源不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiResourceRelease(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.tickets")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	ticketID, err := store.CreateRelease(id, u.Username)
	if err != nil {
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"errors": ve.Messages})
			return
		}
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "id": ticketID})
}

func (a *App) apiResourceAction(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.list")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	actionID := r.PathValue("actionID")
	res, err := store.GetResource(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if res == nil {
		writeAPIError(w, http.StatusNotFound, "资源不存在")
		return
	}
	var action *Action
	for i := range a.actions {
		if a.actions[i].ID == actionID {
			action = &a.actions[i]
			break
		}
	}
	if action == nil {
		writeAPIError(w, http.StatusNotFound, "操作不存在")
		return
	}
	// ensure action matches resource
	matched := false
	for _, m := range matchActions(a.actions, *res) {
		if m.ID == actionID {
			matched = true
			break
		}
	}
	if !matched {
		writeAPIError(w, http.StatusBadRequest, "操作不适用于该资源")
		return
	}

	switch action.Connector {
	case "deeplink":
		target, err := renderActionURL(*action, *res)
		if err != nil {
			_ = store.AddActionLog(res.ID, u.Username, action.ID, action.Name, res.Provider, action.Connector, "", "failed", err.Error())
			writeAPIError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := store.AddActionLog(res.ID, u.Username, action.ID, action.Name, res.Provider, action.Connector, target, "success", ""); err != nil {
			a.internalAPIError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "redirect": target})
	case "webhook":
		target, _, _, _, err := renderWebhook(*action, *res)
		if err != nil {
			_ = store.AddActionLog(res.ID, u.Username, action.ID, action.Name, res.Provider, action.Connector, target, "failed", err.Error())
			writeAPIError(w, http.StatusBadRequest, err.Error())
			return
		}
		token, err := store.RandomToken()
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		logID, _, err := store.InsertActionLog(res.ID, u.Username, action.ID, action.Name, res.Provider, action.Connector, target, "running", "执行中", token)
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		go runWebhookAction(logID, *action, *res)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": action.Name + ": 已触发（执行中）"})
	default:
		writeAPIError(w, http.StatusBadRequest, "不支持的操作类型")
	}
}

func (a *App) apiSyncAliyun(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.manage")
	if u == nil {
		return
	}
	if a.syncer == nil {
		writeAPIError(w, http.StatusBadRequest, "同步未配置")
		return
	}
	var in struct {
		CloudAccountID int64 `json:"cloud_account_id"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := readJSON(w, r, &in); err != nil && !errors.Is(err, io.EOF) {
			writeAPIError(w, http.StatusBadRequest, "请求格式错误")
			return
		}
	}
	sum, err := a.syncer.SyncAccount("manual", in.CloudAccountID)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": sum.Failed == 0, "message": sum.Message(), "summary": sum})
}

func (a *App) apiRunExpiryNotification(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.manage")
	if u == nil {
		return
	}
	results, msg, err := notify.RunExpiryNotification(true)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "results": results})
}

func ticketToMap(t domain.Ticket) map[string]any {
	m := map[string]any{
		"id": t.ID, "type": t.Type, "title": t.Title, "requester": t.Requester,
		"department": t.Department, "resource_type": t.ResourceType, "spec": t.Spec,
		"quantity": t.Quantity, "purpose": t.Purpose, "due_date": t.DueDate,
		"status": t.Status, "reject_reason": t.RejectReason, "assignee": t.Assignee,
		"created_at": t.CreatedAt, "updated_at": t.UpdatedAt,
	}
	if t.ResourceID.Valid {
		m["resource_id"] = t.ResourceID.Int64
	} else {
		m["resource_id"] = nil
	}
	return m
}

func (a *App) apiTickets(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.tickets")
	if u == nil {
		return
	}
	requester := ""
	if !userHasAny(u, "resource.tickets.manage", "resource.tickets.approve") {
		requester = u.Username
	}
	items, err := store.ListTickets(requester, r.URL.Query().Get("status"), r.URL.Query().Get("type"))
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, t := range items {
		out = append(out, ticketToMap(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "statuses": domain.TicketStatuses, "types": domain.TicketTypes})
}

func (a *App) apiTicketCreate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.tickets")
	if u == nil {
		return
	}
	var in struct {
		Type         string `json:"type"`
		Department   string `json:"department"`
		ResourceType string `json:"resource_type"`
		Spec         string `json:"spec"`
		Quantity     int    `json:"quantity"`
		Purpose      string `json:"purpose"`
		DueDate      string `json:"due_date"`
		ResourceID   int64  `json:"resource_id"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	var id int64
	var err error
	if in.Type == "回收" {
		id, err = store.CreateRelease(in.ResourceID, u.Username)
	} else {
		data := map[string]string{
			"department": in.Department, "resource_type": in.ResourceType, "spec": in.Spec,
			"quantity": strconv.Itoa(in.Quantity), "purpose": in.Purpose, "due_date": in.DueDate,
		}
		id, err = store.CreateApplication(data, u.Username)
	}
	if err != nil {
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"errors": ve.Messages})
			return
		}
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (a *App) apiTicketDetail(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.tickets")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	t, err := store.GetTicket(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if t == nil {
		writeAPIError(w, http.StatusNotFound, "工单不存在")
		return
	}
	if !userHasAny(u, "resource.tickets.manage", "resource.tickets.approve") && t.Requester != u.Username {
		writeAPIError(w, http.StatusForbidden, "无权限")
		return
	}
	logs, err := store.ListTicketLogs(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	logItems := make([]map[string]any, 0, len(logs))
	for _, l := range logs {
		logItems = append(logItems, map[string]any{"id": l.ID, "actor": l.Actor, "action": l.Action, "changes": l.Changes, "created_at": l.CreatedAt, "rows": l.Rows()})
	}
	var resource *map[string]any
	if t.ResourceID.Valid {
		res, _ := store.GetResource(t.ResourceID.Int64)
		if res != nil {
			m := resourceToMap(*res)
			resource = &m
		}
	}
	cand := []map[string]any{}
	if t.Type == "申请" && t.Status == "处理中" && userHasAny(u, "resource.tickets.manage", "resource.tickets.approve") {
		candidates, _ := store.ListResources("", "", "空闲", "", "current", "")
		for _, c := range candidates {
			cand = append(cand, resourceToMap(c))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticketToMap(*t), "logs": logItems, "resource": resource, "candidates": cand})
}

func (a *App) apiTicketApprove(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.tickets.approve")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	if err := store.ApproveTicket(id, u.Username); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
func (a *App) apiTicketReject(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.tickets.approve")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	_ = readJSON(w, r, &in)
	if err := store.RejectTicket(id, u.Username, in.Reason); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
func (a *App) apiTicketStart(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.tickets.manage")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	if err := store.StartTicket(id, u.Username); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
func (a *App) apiTicketCancel(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.tickets")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	t, err := store.GetTicket(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if t == nil {
		writeAPIError(w, http.StatusNotFound, "工单不存在")
		return
	}
	if !userHasAny(u, "resource.tickets.manage", "resource.tickets.approve") && t.Requester != u.Username {
		writeAPIError(w, http.StatusForbidden, "无权限")
		return
	}
	if err := store.CancelTicket(id, u.Username); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
func (a *App) apiTicketFulfill(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.tickets.manage")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	var in struct {
		ResourceID *int64 `json:"resource_id"`
	}
	_ = readJSON(w, r, &in)
	if err := store.FulfillTicket(id, u.Username, in.ResourceID); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func cloudAccountPayload(w http.ResponseWriter, r *http.Request) (name, provider, accessKeyID, secret, endpoint string, regions []string, enabled bool, err error) {
	var in struct {
		Name        string   `json:"name"`
		Provider    string   `json:"provider"`
		AccessKeyID string   `json:"access_key_id"`
		Secret      string   `json:"secret"`
		Endpoint    string   `json:"endpoint"`
		Regions     []string `json:"regions"`
		RegionsText string   `json:"regions_text"`
		Enabled     *bool    `json:"enabled"`
	}
	if err = readJSON(w, r, &in); err != nil {
		return
	}
	name = in.Name
	provider = in.Provider
	accessKeyID = in.AccessKeyID
	secret = in.Secret
	endpoint = in.Endpoint
	regions = in.Regions
	if len(regions) == 0 && in.RegionsText != "" {
		regions = strings.Split(in.RegionsText, ",")
	}
	enabled = true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	return
}

func (a *App) apiCloudAccounts(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "resource.cloud_accounts") == nil {
		return
	}
	items, err := store.ListCloudAccounts()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if items == nil {
		items = []domain.CloudAccount{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "providers": domain.CloudProviders})
}

func (a *App) apiCloudAccountCreate(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "resource.cloud_accounts") == nil {
		return
	}
	name, provider, accessKeyID, secret, endpoint, regions, enabled, err := cloudAccountPayload(w, r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	id, err := store.CreateCloudAccount(name, provider, accessKeyID, secret, endpoint, regions, enabled)
	if err != nil {
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"errors": ve.Messages})
			return
		}
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (a *App) apiCloudAccountDetail(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "resource.cloud_accounts") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	item, err := store.GetCloudAccount(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if item == nil {
		writeAPIError(w, http.StatusNotFound, "不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"account": item, "providers": domain.CloudProviders})
}

func (a *App) apiCloudAccountUpdate(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "resource.cloud_accounts") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	name, provider, accessKeyID, secret, endpoint, regions, enabled, err := cloudAccountPayload(w, r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	item, err := store.UpdateCloudAccount(id, name, provider, accessKeyID, secret, endpoint, regions, enabled)
	if err != nil {
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"errors": ve.Messages})
			return
		}
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	if item == nil {
		writeAPIError(w, http.StatusNotFound, "不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "account": item})
}

func (a *App) apiCloudAccountDelete(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "resource.cloud_accounts") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	if err := store.DeleteCloudAccount(id); err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiUsers(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.users") == nil {
		return
	}
	users, err := store.ListUsers()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(users))
	for _, u := range users {
		items = append(items, map[string]any{
			"id": u.ID, "username": u.Username, "role": u.Role, "roles": u.Roles, "role_ids": u.RoleIDs,
		})
	}
	roles, err := store.ListRoles()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	roleItems := make([]map[string]any, 0, len(roles))
	for _, role := range roles {
		roleItems = append(roleItems, map[string]any{"id": role.ID, "name": role.Name, "code": role.Code})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "roles": roleItems})
}

func (a *App) apiUserCreate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "system.users")
	if u == nil {
		return
	}
	var in struct {
		Username string  `json:"username"`
		Password string  `json:"password"`
		Role     string  `json:"role"`
		RoleIDs  []int64 `json:"role_ids"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	roleIDs := in.RoleIDs
	if len(roleIDs) == 0 && in.Role != "" {
		role, err := store.GetRoleByCode(in.Role)
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		if role == nil {
			writeAPIError(w, http.StatusBadRequest, "未知角色: "+in.Role)
			return
		}
		roleIDs = []int64{role.ID}
	}
	targetPerms, err := store.PermissionCodesByRoleIDs(roleIDs)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if miss := missingPermissions(targetPerms, u.Permissions); len(miss) > 0 {
		writeAPIError(w, http.StatusForbidden, "不能分配超出自身权限范围的角色")
		return
	}
	if err := store.CreateUserWithRoles(in.Username, in.Password, roleIDs); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (a *App) apiImport(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "resource.manage")
	if u == nil {
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "请选择 CSV 文件")
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(file)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(raw) {
		writeAPIError(w, http.StatusBadRequest, "文件无法解析，请使用 UTF-8 编码的 CSV")
		return
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil || len(records) < 2 {
		msg := "文件无法解析，请使用 UTF-8 编码的 CSV"
		if err == nil {
			msg = "文件中没有数据行"
		}
		writeAPIError(w, http.StatusBadRequest, msg)
		return
	}
	headerRow := records[0]
	rows := make([]map[string]string, 0, len(records)-1)
	for _, record := range records[1:] {
		row := make(map[string]string, len(headerRow))
		for i, name := range headerRow {
			if i < len(record) {
				row[name] = record[i]
			}
		}
		rows = append(rows, row)
	}
	count, warnings, err := store.ImportCSV(rows, u.Username)
	if err != nil {
		var validation *domain.ImportValidationError
		if errors.As(err, &validation) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"errors": validation.Rows})
			return
		}
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": count, "warnings": warnings})
}
