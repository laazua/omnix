package domain

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	Types          = []string{"物理服务器", "云主机", "数据库", "其他"}
	Statuses       = []string{"空闲", "在用", "维护中", "已回收"}
	Roles          = []string{"admin", "ops", "requester"}
	TicketTypes    = []string{"申请", "回收"}
	TicketStatuses = []string{"待审批", "已驳回", "待处理", "处理中", "已完成", "已取消"}
	BillingCycles  = []string{"", "月付", "年付", "按量", "一次性"}
	Required       = []string{"name", "type", "status", "owner", "department"}
	Columns        = []string{
		"name", "type", "provider", "external_id", "cloud_account_id", "spec", "ip", "private_ip",
		"region", "status", "owner", "department", "business_system",
		"cost_center", "purchased_on", "expires_on", "billing_cycle", "cost_amount", "currency", "released_at", "tags", "notes",
	}
)

type ValidationError struct {
	Messages []string
}

func (e *ValidationError) Error() string { return strings.Join(e.Messages, "；") }

func NewValidationError(messages ...string) *ValidationError {
	return &ValidationError{Messages: messages}
}

type ImportRowError struct {
	Line   int      `json:"row"`
	Name   string   `json:"name"`
	Errors []string `json:"errors"`
}

type ImportValidationError struct {
	Rows []ImportRowError
}

func (e *ImportValidationError) Error() string { return "导入校验失败" }

type User struct {
	ID             int64    `json:"id"`
	Username       string   `json:"username"`
	PasswordHash   string   `json:"-"`
	Role           string   `json:"role,omitempty"`
	Roles          []string `json:"roles,omitempty"`
	RoleIDs        []int64  `json:"role_ids,omitempty"`
	Permissions    []string `json:"permissions,omitempty"`
	SessionVersion int64    `json:"-"`
}

type Resource struct {
	ID             int64
	Name           string
	Type           string
	Provider       string
	ExternalID     string
	CloudAccountID sql.NullInt64
	Spec           string
	IP             string
	PrivateIP      string
	Region         string
	Status         string
	Owner          string
	Department     string
	BusinessSystem string
	CostCenter     string
	PurchasedOn    string
	ExpiresOn      string
	BillingCycle   string
	CostAmount     string
	Currency       string
	ReleasedAt     string
	Tags           string
	Notes          string
	CreatedAt      string
	UpdatedAt      string
}

func (r Resource) CloudAccountIDValue() any {
	if r.CloudAccountID.Valid {
		return r.CloudAccountID.Int64
	}
	return nil
}

func (r Resource) CloudAccountIDString() string {
	if r.CloudAccountID.Valid {
		return strconv.FormatInt(r.CloudAccountID.Int64, 10)
	}
	return ""
}

func (r Resource) TagsList() []string {
	var list []string
	if err := json.Unmarshal([]byte(r.Tags), &list); err == nil {
		return list
	}
	var out []string
	for _, t := range strings.Split(r.Tags, ";") {
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

type Log struct {
	ID        int64
	Actor     string
	Action    string
	Changes   map[string]any
	CreatedAt string
}

type ChangeRow struct {
	Field string `json:"field"`
	Text  string `json:"text"`
}

// Rows 把日志变更展开为模板可直接渲染的键值文本。
func (l Log) Rows() []ChangeRow {
	fields := make([]string, 0, len(l.Changes))
	for f := range l.Changes {
		fields = append(fields, f)
	}
	sort.Strings(fields)
	rows := make([]ChangeRow, 0, len(fields))
	for _, f := range fields {
		rows = append(rows, ChangeRow{Field: f, Text: changeText(l.Changes[f])})
	}
	return rows
}

func changeText(value any) string {
	if m, ok := value.(map[string]any); ok {
		return valueOrEmpty(m["from"]) + " → " + valueOrEmpty(m["to"])
	}
	return fmt.Sprint(value)
}

func valueOrEmpty(v any) string {
	if v == nil {
		return "空"
	}
	s := fmt.Sprint(v)
	if s == "" {
		return "空"
	}
	return s
}

type Ticket struct {
	ID           int64
	Type         string
	Title        string
	Requester    string
	Department   string
	ResourceType string
	Spec         string
	Quantity     int
	Purpose      string
	DueDate      string
	Status       string
	RejectReason string
	Assignee     string
	ResourceID   sql.NullInt64
	CreatedAt    string
	UpdatedAt    string
}

func Now() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05-07:00")
}

func Clean(data map[string]string) map[string]string {
	out := make(map[string]string, len(Columns))
	for _, col := range Columns {
		out[col] = strings.TrimSpace(data[col])
	}
	tags := out["tags"]
	if tags != "" && !strings.HasPrefix(tags, "[") {
		var parts []string
		for _, t := range strings.Split(tags, ";") {
			if t = strings.TrimSpace(t); t != "" {
				parts = append(parts, t)
			}
		}
		encoded, _ := json.Marshal(parts)
		out["tags"] = string(encoded)
	} else if tags == "" {
		out["tags"] = "[]"
	}
	if out["currency"] == "" {
		out["currency"] = "CNY"
	}
	out["currency"] = strings.ToUpper(out["currency"])
	out["cloud_account_id"] = strings.TrimSpace(out["cloud_account_id"])
	out["cost_amount"] = strings.TrimSpace(out["cost_amount"])
	out["purchased_on"] = strings.TrimSpace(out["purchased_on"])
	out["expires_on"] = strings.TrimSpace(out["expires_on"])
	out["released_at"] = strings.TrimSpace(out["released_at"])
	return out
}

func Validate(data map[string]string) []string {
	var errors []string
	for _, field := range Required {
		if data[field] == "" {
			errors = append(errors, "缺少必填字段: "+field)
		}
	}
	if t := data["type"]; t != "" && !Contains(Types, t) {
		errors = append(errors, "类型无效: "+t)
	}
	if s := data["status"]; s != "" && !Contains(Statuses, s) {
		errors = append(errors, "状态无效: "+s)
	}
	if b := data["billing_cycle"]; b != "" && !Contains(BillingCycles, b) {
		errors = append(errors, "计费周期无效: "+b)
	}
	for _, f := range []string{"purchased_on", "expires_on"} {
		if v := data[f]; v != "" && !IsValidDate(v) {
			errors = append(errors, "日期格式无效: "+f)
		}
	}
	if v := data["released_at"]; v != "" && !IsValidDateTime(v) {
		errors = append(errors, "日期格式无效: released_at")
	}
	if v := data["cost_amount"]; v != "" && !IsValidAmount(v) {
		errors = append(errors, "金额格式无效: cost_amount")
	}
	if v := data["cloud_account_id"]; v != "" {
		if _, err := strconv.ParseInt(v, 10, 64); err != nil {
			errors = append(errors, "cloud_account_id 格式无效")
		}
	}
	return errors
}

func IsValidDate(v string) bool {
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

func IsValidDateTime(v string) bool {
	if _, err := time.Parse(time.RFC3339, v); err == nil {
		return true
	}
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

func IsValidAmount(v string) bool {
	if v == "" {
		return true
	}
	// allow plain decimal like 123 or 123.45
	dot := false
	for i, r := range v {
		if r == '.' {
			if dot || i == 0 || i == len(v)-1 {
				return false
			}
			dot = true
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return v != "."
}

func Contains(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

type ActionLog struct {
	ID            int64
	ResourceID    int64
	Actor         string
	ActionID      string
	ActionName    string
	Provider      string
	Connector     string
	TargetURL     string
	Status        string
	Reason        string
	CallbackToken string
	CreatedAt     string
	UpdatedAt     string
}

type CloudAccount struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Provider    string   `json:"provider"`
	AccessKeyID string   `json:"access_key_id"`
	SecretMask  string   `json:"secret_masked"`
	HasSecret   bool     `json:"has_secret"`
	Regions     []string `json:"regions"`
	Endpoint    string   `json:"endpoint"`
	Enabled     bool     `json:"enabled"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

var CloudProviders = []string{"aliyun", "tencent", "aws"}
