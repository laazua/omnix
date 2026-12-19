package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"omnix/internal/domain"
	"omnix/internal/store"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var actionFields = map[string]func(domain.Resource) string{
	"id":          func(r domain.Resource) string { return strconv.FormatInt(r.ID, 10) },
	"name":        func(r domain.Resource) string { return r.Name },
	"type":        func(r domain.Resource) string { return r.Type },
	"provider":    func(r domain.Resource) string { return r.Provider },
	"external_id": func(r domain.Resource) string { return r.ExternalID },
	"region":      func(r domain.Resource) string { return r.Region },
	"ip":          func(r domain.Resource) string { return r.IP },
	"private_ip":  func(r domain.Resource) string { return r.PrivateIP },
}

var placeholderRe = regexp.MustCompile(`\{([a-z_]+)\}`)
var allowedMethods = map[string]bool{"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}

type Action struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	ResourceType string            `json:"resource_type"`
	Provider     string            `json:"provider"`
	Connector    string            `json:"connector"`
	URLTemplate  string            `json:"url_template"`
	Method       string            `json:"method"`
	Headers      map[string]string `json:"headers"`
	BodyTemplate string            `json:"body_template"`
}

type ActionsConfig struct {
	Actions []Action `json:"actions"`
}

func LoadActions(path string) ([]Action, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var cfg ActionsConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析操作配置失败: %w", err)
	}
	seen := map[string]bool{}
	for i, a := range cfg.Actions {
		if err := validateAction(a); err != nil {
			return nil, fmt.Errorf("actions[%d]: %w", i, err)
		}
		if seen[a.ID] {
			return nil, fmt.Errorf("actions[%d]: id 重复: %s", i, a.ID)
		}
		seen[a.ID] = true
	}
	return cfg.Actions, nil
}

func validateAction(a Action) error {
	switch {
	case strings.TrimSpace(a.ID) == "":
		return fmt.Errorf("缺少 id")
	case strings.TrimSpace(a.Name) == "":
		return fmt.Errorf("缺少 name")
	case strings.TrimSpace(a.ResourceType) == "":
		return fmt.Errorf("缺少 resource_type")
	case strings.TrimSpace(a.URLTemplate) == "":
		return fmt.Errorf("缺少 url_template")
	}
	if err := validatePlaceholders(a.URLTemplate); err != nil {
		return err
	}
	switch a.Connector {
	case "deeplink":
		rendered := renderWith(a.URLTemplate, func(string) string { return "x" })
		return validateTargetURL(rendered)
	case "webhook":
		method := strings.ToUpper(strings.TrimSpace(a.Method))
		if method == "" {
			method = "POST"
		}
		if !allowedMethods[method] {
			return fmt.Errorf("不支持的 method: %s", a.Method)
		}
		rendered := renderWith(a.URLTemplate, func(string) string { return "x" })
		if err := validateTargetURL(rendered); err != nil {
			return err
		}
		for k, v := range a.Headers {
			if strings.TrimSpace(k) == "" {
				return fmt.Errorf("header 名不能为空")
			}
			if err := validatePlaceholders(v); err != nil {
				return fmt.Errorf("header %s: %w", k, err)
			}
		}
		return validatePlaceholders(a.BodyTemplate)
	default:
		return fmt.Errorf("不支持的 connector: %s", a.Connector)
	}
}

func validatePlaceholders(s string) error {
	for _, m := range placeholderRe.FindAllStringSubmatch(s, -1) {
		if _, ok := actionFields[m[1]]; !ok {
			return fmt.Errorf("未知占位符: {%s}", m[1])
		}
	}
	return nil
}

func renderWith(tmpl string, fn func(string) string) string {
	return placeholderRe.ReplaceAllStringFunc(tmpl, func(ph string) string {
		return fn(ph[1 : len(ph)-1])
	})
}

func validateTargetURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("URL 无效: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return domain.NewValidationError("URL 协议不允许: " + u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("URL 缺少 host")
	}
	if err := store.ValidateCloudEndpoint(raw); err != nil {
		return domain.NewValidationError("URL 目标不被允许")
	}
	return nil
}

func matchActions(actions []Action, r domain.Resource) []Action {
	var out []Action
	for _, a := range actions {
		if a.ResourceType != r.Type {
			continue
		}
		if a.Provider != "" && a.Provider != r.Provider {
			continue
		}
		out = append(out, a)
	}
	return out
}

func renderTemplateValue(tmpl string, r domain.Resource) (string, error) {
	var missing []string
	rendered := renderWith(tmpl, func(name string) string {
		value := actionFields[name](r)
		if value == "" {
			missing = append(missing, name)
			return "{" + name + "}"
		}
		return url.QueryEscape(value)
	})
	if len(missing) > 0 {
		sort.Strings(missing)
		return "", domain.NewValidationError("缺少字段: " + strings.Join(missing, ", "))
	}
	return rendered, nil
}

func renderActionURL(a Action, r domain.Resource) (string, error) {
	rendered, err := renderTemplateValue(a.URLTemplate, r)
	if err != nil {
		return "", err
	}
	if err := validateTargetURL(rendered); err != nil {
		return "", err
	}
	return rendered, nil
}

func renderWebhook(a Action, r domain.Resource) (method, target string, headers map[string]string, body string, err error) {
	target, err = renderActionURL(a, r)
	if err != nil {
		return "", "", nil, "", err
	}
	method = strings.ToUpper(strings.TrimSpace(a.Method))
	if method == "" {
		method = "POST"
	}
	headers = map[string]string{}
	for k, v := range a.Headers {
		rv, e := renderTemplateValue(v, r)
		if e != nil {
			return "", "", nil, "", fmt.Errorf("header %s: %w", k, e)
		}
		headers[k] = rv
	}
	body, err = renderTemplateValue(a.BodyTemplate, r)
	if err != nil {
		return "", "", nil, "", err
	}
	return method, target, headers, body, nil
}

func runWebhookAction(logID int64, a Action, r domain.Resource) {
	_, ok, summary := executeWebhook(a, r)
	status := "failed"
	if ok {
		status = "success"
	}
	_ = store.UpdateActionLogStatus(logID, status, summary)
}

func executeWebhook(a Action, r domain.Resource) (target string, ok bool, summary string) {
	method, target, headers, body, err := renderWebhook(a, r)
	if err != nil {
		return target, false, err.Error()
	}
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequest(method, target, bytes.NewBufferString(body))
	if err != nil {
		return target, false, err.Error()
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if body != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return target, false, err.Error()
	}
	defer resp.Body.Close()
	snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	msg := fmt.Sprintf("HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(snippet)))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return target, true, msg
	}
	return target, false, msg
}
