package releaseexec

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const maxPlaybookBytes = 256 * 1024

type PlaybookFile struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime string `json:"mod_time"`
}

func PlaybookDir() string {
	d := strings.TrimSpace(os.Getenv("OMNIX_PLAYBOOK_DIR"))
	if d == "" {
		return "./playbooks"
	}
	return d
}

func ValidatePlaybookName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("playbook 文件名不能为空")
	}
	if name != filepath.Base(name) || strings.Contains(name, "/") || strings.Contains(name, `\`) || strings.Contains(name, "..") {
		return fmt.Errorf("playbook 文件名无效")
	}
	lower := strings.ToLower(name)
	if !strings.HasSuffix(lower, ".yml") && !strings.HasSuffix(lower, ".yaml") {
		return fmt.Errorf("playbook 文件必须是 .yml 或 .yaml")
	}
	return nil
}

func ResolvePlaybookPath(name string) (string, error) {
	if err := ValidatePlaybookName(name); err != nil {
		return "", err
	}
	dir := PlaybookDir()
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	p := filepath.Join(absDir, filepath.Base(strings.TrimSpace(name)))
	absP, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absDir, absP)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("playbook 路径无效")
	}
	return absP, nil
}

func ListPlaybooks() ([]PlaybookFile, error) {
	dir := PlaybookDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []PlaybookFile{}, nil
		}
		return nil, err
	}
	out := make([]PlaybookFile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if err := ValidatePlaybookName(name); err != nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, PlaybookFile{Name: name, Size: info.Size(), ModTime: info.ModTime().UTC().Format("2006-01-02 15:04:05")})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func ReadPlaybook(name string) (string, error) {
	p, err := ResolvePlaybookPath(name)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func SavePlaybook(name, content string) error {
	if err := ValidatePlaybookName(name); err != nil {
		return err
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("playbook 内容不能为空")
	}
	if len([]byte(content)) > maxPlaybookBytes {
		return fmt.Errorf("playbook 内容超过大小上限(256KB)")
	}
	var v any
	if err := yaml.Unmarshal([]byte(content), &v); err != nil {
		return fmt.Errorf("playbook 内容不是合法 YAML")
	}
	dir := PlaybookDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	p, err := ResolvePlaybookPath(name)
	if err != nil {
		return err
	}
	return os.WriteFile(p, []byte(content), 0o644)
}
