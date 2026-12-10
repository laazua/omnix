package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var actionFields = map[string]func(Resource) string{
	"id":          func(r Resource) string { return strconv.FormatInt(r.ID, 10) },
	"name":        func(r Resource) string { return r.Name },
	"type":        func(r Resource) string { return r.Type },
	"provider":    func(r Resource) string { return r.Provider },
	"external_id": func(r Resource) string { return r.ExternalID },
	"region":      func(r Resource) string { return r.Region },
	"ip":          func(r Resource) string { return r.IP },
	"private_ip":  func(r Resource) string { return r.PrivateIP },
}

var placeholderRe = regexp.MustCompile(`\{([a-z_]+)\}`)

type Action struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ResourceType string `json:"resource_type"`
	Provider     string `json:"provider"`
	Connector    string `json:"connector"`
	URLTemplate  string `json:"url_template"`
}

type ActionsConfig struct {
	Actions []Action `json:"actions"`
}

func loadActions(path string) ([]Action, error) {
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
	case a.Connector != "deeplink":
		return fmt.Errorf("不支持的 connector: %s", a.Connector)
	case strings.TrimSpace(a.URLTemplate) == "":
		return fmt.Errorf("缺少 url_template")
	}
	for _, m := range placeholderRe.FindAllStringSubmatch(a.URLTemplate, -1) {
		if _, ok := actionFields[m[1]]; !ok {
			return fmt.Errorf("未知占位符: {%s}", m[1])
		}
	}
	// 用哨兵值渲染以校验 scheme/host。
	rendered := placeholderRe.ReplaceAllStringFunc(a.URLTemplate, func(s string) string { return "x" })
	return validateTargetURL(rendered)
}

func validateTargetURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("URL 无效: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL 协议不允许: %s", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("URL 缺少 host")
	}
	return nil
}

func matchActions(actions []Action, r Resource) []Action {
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

func renderActionURL(a Action, r Resource) (string, error) {
	var missing []string
	rendered := placeholderRe.ReplaceAllStringFunc(a.URLTemplate, func(ph string) string {
		name := ph[1 : len(ph)-1]
		value := actionFields[name](r)
		if value == "" {
			missing = append(missing, name)
			return ph
		}
		return url.QueryEscape(value)
	})
	if len(missing) > 0 {
		sort.Strings(missing)
		return "", fmt.Errorf("缺少字段: %s", strings.Join(missing, ", "))
	}
	if err := validateTargetURL(rendered); err != nil {
		return "", err
	}
	return rendered, nil
}
