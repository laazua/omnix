package store

import (
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"omnix/internal/domain"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

func MigrateRelease(db *sql.DB) error {
	if IsPostgres() {
		stmts := []string{
			`CREATE TABLE IF NOT EXISTS release_credential (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  type TEXT NOT NULL,
  auth_type TEXT NOT NULL DEFAULT '',
  username TEXT NOT NULL DEFAULT '',
  port INTEGER NOT NULL DEFAULT 22,
  secret_ciphertext TEXT NOT NULL DEFAULT '',
  secret_nonce TEXT NOT NULL DEFAULT '',
  meta_json TEXT NOT NULL DEFAULT '{}',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`,
			`CREATE TABLE IF NOT EXISTS release_task (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  status TEXT NOT NULL,
  credential_id BIGINT NOT NULL DEFAULT 0,
  resource_id BIGINT NOT NULL DEFAULT 0,
  resource_ids TEXT NOT NULL DEFAULT '[]',
  config_json TEXT NOT NULL DEFAULT '{}',
  log_text TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL DEFAULT '',
  started_at TEXT NOT NULL DEFAULT '',
  finished_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`,
			`CREATE TABLE IF NOT EXISTS release_task_run (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  task_id BIGINT NOT NULL,
  task_name TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  log_text TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL DEFAULT '',
  started_at TEXT NOT NULL DEFAULT '',
  finished_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);`,
			`CREATE TABLE IF NOT EXISTS release_setting (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL DEFAULT ''
);`,
			`CREATE TABLE IF NOT EXISTS release_sign_request (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  request_id TEXT NOT NULL UNIQUE,
  task_id BIGINT NOT NULL DEFAULT 0,
  task_run_id BIGINT NOT NULL DEFAULT 0,
  credential_id BIGINT NOT NULL DEFAULT 0,
  mode TEXT NOT NULL DEFAULT '',
  public_key TEXT NOT NULL DEFAULT '',
  principals_json TEXT NOT NULL DEFAULT '[]',
  ttl_seconds INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL,
  cert_pem TEXT NOT NULL DEFAULT '',
  cert_meta_json TEXT NOT NULL DEFAULT '{}',
  error_text TEXT NOT NULL DEFAULT '',
  requested_by TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  expires_at TEXT NOT NULL DEFAULT ''
);`,
			`CREATE TABLE IF NOT EXISTS release_ssh_ca_trust_status (
  resource_id BIGINT PRIMARY KEY,
  resource_name TEXT NOT NULL DEFAULT '',
  host TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT '',
  message TEXT NOT NULL DEFAULT '',
  updated_by TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL DEFAULT ''
);`,
		}
		for _, stmt := range stmts {
			if _, err := db.Exec(stmt); err != nil {
				return err
			}
		}
		_, _ = db.Exec(`ALTER TABLE release_credential ADD COLUMN IF NOT EXISTS auth_type TEXT NOT NULL DEFAULT ''`)
		_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN IF NOT EXISTS resource_ids TEXT NOT NULL DEFAULT '[]'`)
		_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN IF NOT EXISTS webhook_token_enc TEXT NOT NULL DEFAULT ''`)
		_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN IF NOT EXISTS webhook_token_nonce TEXT NOT NULL DEFAULT ''`)
		_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN IF NOT EXISTS webhook_token_hash TEXT NOT NULL DEFAULT ''`)
		_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN IF NOT EXISTS webhook_enabled BOOLEAN NOT NULL DEFAULT TRUE`)
		_, _ = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_release_task_webhook_hash ON release_task(webhook_token_hash) WHERE webhook_token_hash <> ''`)
		if err := backfillReleaseTaskWebhooks(db); err != nil {
			return err
		}
		return nil
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS release_credential (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  type TEXT NOT NULL,
  username TEXT NOT NULL DEFAULT '',
  port INTEGER NOT NULL DEFAULT 22,
  secret_ciphertext TEXT NOT NULL DEFAULT '',
  secret_nonce TEXT NOT NULL DEFAULT '',
  meta_json TEXT NOT NULL DEFAULT '{}',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`,
		`CREATE TABLE IF NOT EXISTS release_task (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  status TEXT NOT NULL,
  credential_id INTEGER NOT NULL DEFAULT 0,
  resource_id INTEGER NOT NULL DEFAULT 0,
  resource_ids TEXT NOT NULL DEFAULT '[]',
  config_json TEXT NOT NULL DEFAULT '{}',
  log_text TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL DEFAULT '',
  started_at TEXT NOT NULL DEFAULT '',
  finished_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`,
		`CREATE TABLE IF NOT EXISTS release_task_run (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id INTEGER NOT NULL,
  task_name TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  log_text TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL DEFAULT '',
  started_at TEXT NOT NULL DEFAULT '',
  finished_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);`,
		`CREATE TABLE IF NOT EXISTS release_setting (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL DEFAULT ''
);`,
		`CREATE TABLE IF NOT EXISTS release_sign_request (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  request_id TEXT NOT NULL UNIQUE,
  task_id INTEGER NOT NULL DEFAULT 0,
  task_run_id INTEGER NOT NULL DEFAULT 0,
  credential_id INTEGER NOT NULL DEFAULT 0,
  mode TEXT NOT NULL DEFAULT '',
  public_key TEXT NOT NULL DEFAULT '',
  principals_json TEXT NOT NULL DEFAULT '[]',
  ttl_seconds INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL,
  cert_pem TEXT NOT NULL DEFAULT '',
  cert_meta_json TEXT NOT NULL DEFAULT '{}',
  error_text TEXT NOT NULL DEFAULT '',
  requested_by TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  expires_at TEXT NOT NULL DEFAULT ''
);`,
		`CREATE TABLE IF NOT EXISTS release_ssh_ca_trust_status (
  resource_id INTEGER PRIMARY KEY,
  resource_name TEXT NOT NULL DEFAULT '',
  host TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT '',
  message TEXT NOT NULL DEFAULT '',
  updated_by TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL DEFAULT ''
);`,
	}
	for _, st := range stmts {
		if _, err := db.Exec(st); err != nil {
			return err
		}
	}
	_, _ = db.Exec(`ALTER TABLE release_credential ADD COLUMN auth_type TEXT NOT NULL DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN resource_ids TEXT NOT NULL DEFAULT '[]'`)
	_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN webhook_token_enc TEXT NOT NULL DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN webhook_token_nonce TEXT NOT NULL DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN webhook_token_hash TEXT NOT NULL DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE release_task ADD COLUMN webhook_enabled INTEGER NOT NULL DEFAULT 1`)
	_, _ = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_release_task_webhook_hash ON release_task(webhook_token_hash) WHERE webhook_token_hash <> ''`)
	if err := backfillReleaseTaskWebhooks(db); err != nil {
		return err
	}
	return nil
}

func maskSecret(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if len(s) <= 4 {
		return "****"
	}
	return "****" + s[len(s)-4:]
}

type SSHCAMeta struct {
	CAMode     string   `json:"ca_mode"`
	Principals []string `json:"principals"`
	TTLSeconds int      `json:"ttl_seconds"`
	CAProfile  string   `json:"ca_profile,omitempty"`
}

func normalizeSSHCAMeta(metaJSON string) (SSHCAMeta, string, []string) {
	var m SSHCAMeta
	raw := strings.TrimSpace(metaJSON)
	if raw == "" || raw == "{}" {
		return m, "{}", []string{"缺少必填字段: meta"}
	}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return m, "{}", []string{"meta_json 无效"}
	}
	m.CAMode = strings.TrimSpace(m.CAMode)
	m.CAProfile = strings.TrimSpace(m.CAProfile)
	clean := make([]string, 0, len(m.Principals))
	seen := map[string]struct{}{}
	for _, p := range m.Principals {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		clean = append(clean, p)
	}
	m.Principals = clean
	var msgs []string
	if !domain.Contains([]string{"user", "host"}, m.CAMode) {
		msgs = append(msgs, "ca_mode 无效")
	}
	if len(m.Principals) == 0 {
		msgs = append(msgs, "缺少必填字段: principals")
	}
	if m.TTLSeconds <= 0 || m.TTLSeconds > 86400 {
		msgs = append(msgs, "ttl_seconds 无效")
	}
	b, _ := json.Marshal(m)
	return m, string(b), msgs
}

func ValidateReleaseCredential(name, typ, authType, username string, port int, metaJSON string) []string {
	var msgs []string
	if strings.TrimSpace(name) == "" {
		msgs = append(msgs, "缺少必填字段: name")
	}
	if !domain.Contains(domain.ReleaseCredentialTypes, typ) {
		msgs = append(msgs, "type 无效")
	}
	switch typ {
	case "ssh":
		if authType == "" {
			authType = "password"
		}
		if !domain.Contains([]string{"password", "private_key", "ssh_cert", "ssh_ca_agent"}, authType) {
			msgs = append(msgs, "auth_type 无效")
		}
		if strings.TrimSpace(username) == "" {
			msgs = append(msgs, "缺少必填字段: username")
		}
		if port <= 0 || port > 65535 {
			msgs = append(msgs, "port 无效")
		}
		if authType == "ssh_ca_agent" {
			_, _, m := normalizeSSHCAMeta(metaJSON)
			msgs = append(msgs, m...)
		}
	case "external":
		if !domain.Contains([]string{"token", "basic", "ssh_key"}, authType) {
			msgs = append(msgs, "auth_type 无效")
		}
		if authType == "basic" && strings.TrimSpace(username) == "" {
			msgs = append(msgs, "缺少必填字段: username")
		}
		if port != 0 {
			msgs = append(msgs, "port 无效")
		}
	}
	return msgs
}

func CreateReleaseCredential(name, typ, authType, username string, port int, secret, metaJSON string) (int64, error) {
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	authType = strings.TrimSpace(authType)
	username = strings.TrimSpace(username)
	if typ == "kubernetes" || typ == "external" {
		port = 0
	}
	if typ == "ssh" && port == 0 {
		port = 22
	}
	if typ == "ssh" && authType == "" {
		authType = "password"
	}
	if msgs := ValidateReleaseCredential(name, typ, authType, username, port, metaJSON); len(msgs) > 0 {
		return 0, &domain.ValidationError{Messages: msgs}
	}
	if strings.TrimSpace(metaJSON) == "" {
		metaJSON = "{}"
	}
	var ct, nonce string
	if typ == "ssh" && authType == "ssh_ca_agent" {
		_, normalized, _ := normalizeSSHCAMeta(metaJSON)
		metaJSON = normalized
	} else {
		if strings.TrimSpace(secret) == "" {
			return 0, &domain.ValidationError{Messages: []string{"缺少必填字段: secret"}}
		}
		var err error
		ct, nonce, err = EncryptSecret(secret)
		if err != nil {
			return 0, err
		}
	}
	db, err := Open()
	if err != nil {
		return 0, err
	}
	now := domain.Now()
	res, err := db.Exec(`INSERT INTO release_credential(name,type,auth_type,username,port,secret_ciphertext,secret_nonce,meta_json,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		name, typ, authType, username, port, ct, nonce, metaJSON, now, now)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return 0, fmt.Errorf("凭证名称已存在")
		}
		return 0, err
	}
	return res.LastInsertId()
}

func ListReleaseCredentials() ([]domain.ReleaseCredential, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id,name,type,auth_type,username,port,secret_ciphertext,meta_json,created_at,updated_at FROM release_credential ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ReleaseCredential
	for rows.Next() {
		var c domain.ReleaseCredential
		var ct string
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.AuthType, &c.Username, &c.Port, &ct, &c.Meta, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.HasSecret = ct != ""
		if c.HasSecret {
			c.SecretMask = "******"
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func GetReleaseCredential(id int64) (*domain.ReleaseCredential, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var c domain.ReleaseCredential
	var ct string
	err = db.QueryRow(`SELECT id,name,type,auth_type,username,port,secret_ciphertext,meta_json,created_at,updated_at FROM release_credential WHERE id=$1`, id).
		Scan(&c.ID, &c.Name, &c.Type, &c.AuthType, &c.Username, &c.Port, &ct, &c.Meta, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.HasSecret = ct != ""
	if c.HasSecret {
		c.SecretMask = "******"
	}
	return &c, nil
}

func GetReleaseCredentialSecret(id int64) (string, error) {
	db, err := Open()
	if err != nil {
		return "", err
	}
	var ct, nonce string
	err = db.QueryRow(`SELECT secret_ciphertext,secret_nonce FROM release_credential WHERE id=$1`, id).Scan(&ct, &nonce)
	if err != nil {
		return "", err
	}
	return DecryptSecret(ct, nonce)
}

func UpdateReleaseCredential(id int64, name, typ, authType, username string, port int, secret, metaJSON string) error {
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	authType = strings.TrimSpace(authType)
	username = strings.TrimSpace(username)
	if typ == "kubernetes" || typ == "external" {
		port = 0
	}
	if typ == "ssh" && port == 0 {
		port = 22
	}
	if typ == "ssh" && authType == "" {
		authType = "password"
	}
	if msgs := ValidateReleaseCredential(name, typ, authType, username, port, metaJSON); len(msgs) > 0 {
		return &domain.ValidationError{Messages: msgs}
	}
	if strings.TrimSpace(metaJSON) == "" {
		metaJSON = "{}"
	}
	if typ == "ssh" && authType == "ssh_ca_agent" {
		_, normalized, _ := normalizeSSHCAMeta(metaJSON)
		metaJSON = normalized
		secret = ""
	}
	db, err := Open()
	if err != nil {
		return err
	}
	now := domain.Now()
	if typ == "ssh" && authType == "ssh_ca_agent" {
		_, err = db.Exec(`UPDATE release_credential SET name=$1,type=$2,auth_type=$3,username=$4,port=$5,secret_ciphertext=$6,secret_nonce=$7,meta_json=$8,updated_at=$9 WHERE id=$10`,
			name, typ, authType, username, port, "", "", metaJSON, now, id)
		return err
	}
	if strings.TrimSpace(secret) != "" {
		ct, nonce, err := EncryptSecret(secret)
		if err != nil {
			return err
		}
		_, err = db.Exec(`UPDATE release_credential SET name=$1,type=$2,auth_type=$3,username=$4,port=$5,secret_ciphertext=$6,secret_nonce=$7,meta_json=$8,updated_at=$9 WHERE id=$10`,
			name, typ, authType, username, port, ct, nonce, metaJSON, now, id)
		return err
	}
	_, err = db.Exec(`UPDATE release_credential SET name=$1,type=$2,auth_type=$3,username=$4,port=$5,meta_json=$6,updated_at=$7 WHERE id=$8`,
		name, typ, authType, username, port, metaJSON, now, id)
	return err
}

func DeleteReleaseCredential(id int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	_, err = db.Exec(`DELETE FROM release_credential WHERE id=$1`, id)
	return err
}

func normalizeReleaseResourceIDs(ids []int64, legacy int64) []int64 {
	seen := make(map[int64]struct{}, len(ids)+1)
	out := make([]int64, 0, len(ids)+1)
	add := func(v int64) {
		if v <= 0 {
			return
		}
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	for _, v := range ids {
		add(v)
	}
	if len(out) == 0 && legacy > 0 {
		add(legacy)
	}
	return out
}

func marshalReleaseResourceIDs(ids []int64) string {
	if len(ids) == 0 {
		return "[]"
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func parseReleaseResourceIDs(raw string, legacy int64) []int64 {
	raw = strings.TrimSpace(raw)
	var ids []int64
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &ids)
	}
	return normalizeReleaseResourceIDs(ids, legacy)
}

func firstReleaseResourceID(ids []int64) int64 {
	if len(ids) == 0 {
		return 0
	}
	return ids[0]
}

const maxPlaybookContentBytes = 256 * 1024

var releasePlaybookPathRe = regexp.MustCompile(`^[A-Za-z0-9._@:/+=,\-]+$`)
var releaseHelmNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
var releaseHelmChartRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@+\-]{0,511}$`)
var releaseHelmVersionRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+\-]{0,127}$`)
var releaseRepoURLRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@+\-]{1,512}$`)
var releaseGitRefRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/\-]{0,255}$`)
var releaseRoleNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._\-]{0,127}$`)

func strAny(v any) string {
	s, _ := v.(string)
	return s
}

func isPlaybookBasename(name string) bool {
	if name == "" || name != filepathBase(name) || strings.Contains(name, "/") || strings.Contains(name, `\`) || strings.Contains(name, "..") {
		return false
	}
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".yaml")
}

func filepathBase(name string) string {
	// local tiny helper to avoid importing path/filepath in store
	i := strings.LastIndexAny(name, "/\\")
	if i >= 0 {
		return name[i+1:]
	}
	return name
}

func int64Any(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	}
	return 0
}

func normalizeAnsibleRoleReleaseConfig(config map[string]any) (map[string]any, error) {
	if config == nil {
		config = map[string]any{}
	}
	repoURL := strings.TrimSpace(strAny(config["repo_url"]))
	ref := strings.TrimSpace(strAny(config["ref"]))
	roleName := strings.TrimSpace(strAny(config["role_name"]))
	extraVars := strings.TrimSpace(strAny(config["extra_vars"]))
	ansibleBin := strings.TrimSpace(strAny(config["ansible_bin"]))
	pythonPath := strings.TrimSpace(strAny(config["pythonpath"]))
	repoCredID := int64Any(config["repo_credential_id"])
	if ansibleBin == "" {
		ansibleBin = "ansible-playbook"
	}
	if extraVars == "" {
		extraVars = "{}"
	}
	var msgs []string
	if repoURL == "" || !releaseRepoURLRe.MatchString(repoURL) || strings.ContainsAny(repoURL, " \t\r\n") {
		msgs = append(msgs, "repo_url 无效")
	}
	if ref == "" || !releaseGitRefRe.MatchString(ref) || strings.Contains(ref, "..") || strings.HasPrefix(ref, "-") {
		msgs = append(msgs, "ref 无效")
	}
	if roleName == "" || !releaseRoleNameRe.MatchString(roleName) {
		msgs = append(msgs, "role_name 无效")
	}
	if ansibleBin == "" || strings.HasPrefix(ansibleBin, "-") || !releasePlaybookPathRe.MatchString(ansibleBin) {
		msgs = append(msgs, "ansible_bin 无效")
	}
	if pythonPath != "" && (!releasePlaybookPathRe.MatchString(pythonPath) || strings.HasPrefix(pythonPath, "-")) {
		msgs = append(msgs, "pythonpath 无效")
	}
	var extra any
	if err := json.Unmarshal([]byte(extraVars), &extra); err != nil {
		msgs = append(msgs, "extra_vars 必须是 JSON")
	} else if _, ok := extra.(map[string]any); !ok {
		msgs = append(msgs, "extra_vars 必须是 JSON 对象")
	}
	if repoCredID < 0 {
		msgs = append(msgs, "repo_credential_id 无效")
	}
	if len(msgs) > 0 {
		return nil, &domain.ValidationError{Messages: msgs}
	}
	config["repo_url"] = repoURL
	config["ref"] = ref
	config["role_name"] = roleName
	config["repo_credential_id"] = repoCredID
	config["extra_vars"] = extraVars
	config["ansible_bin"] = ansibleBin
	config["pythonpath"] = pythonPath
	return config, nil
}

func normalizeHelmReleaseConfig(config map[string]any) (map[string]any, error) {
	if config == nil {
		config = map[string]any{}
	}
	releaseName := strings.TrimSpace(strAny(config["release_name"]))
	chart := strings.TrimSpace(strAny(config["chart"]))
	namespace := strings.TrimSpace(strAny(config["namespace"]))
	version := strings.TrimSpace(strAny(config["chart_version"]))
	valuesYAML := strAny(config["values_yaml"])
	helmBin := strings.TrimSpace(strAny(config["helm_bin"]))
	if helmBin == "" {
		helmBin = "helm"
	}
	if namespace == "" {
		namespace = "default"
	}
	var msgs []string
	if releaseName == "" || !releaseHelmNameRe.MatchString(releaseName) {
		msgs = append(msgs, "release_name 无效")
	}
	if chart == "" || !releaseHelmChartRe.MatchString(chart) || strings.ContainsAny(chart, " \t\r\n") {
		msgs = append(msgs, "chart 无效")
	}
	if !releaseHelmNameRe.MatchString(namespace) {
		msgs = append(msgs, "namespace 无效")
	}
	if version != "" && !releaseHelmVersionRe.MatchString(version) {
		msgs = append(msgs, "chart_version 无效")
	}
	if helmBin == "" || strings.HasPrefix(helmBin, "-") || !releasePlaybookPathRe.MatchString(helmBin) {
		msgs = append(msgs, "helm_bin 无效")
	}
	if len([]byte(valuesYAML)) > maxPlaybookContentBytes {
		msgs = append(msgs, "values_yaml 超过大小上限(256KB)")
	}
	if strings.TrimSpace(valuesYAML) != "" {
		var v any
		if err := yaml.Unmarshal([]byte(valuesYAML), &v); err != nil {
			msgs = append(msgs, "values_yaml 不是合法 YAML")
		}
	}
	if len(msgs) > 0 {
		return nil, &domain.ValidationError{Messages: msgs}
	}
	config["release_name"] = releaseName
	config["chart"] = chart
	config["namespace"] = namespace
	config["chart_version"] = version
	config["values_yaml"] = valuesYAML
	config["helm_bin"] = helmBin
	return config, nil
}

func normalizeAnsibleReleaseConfig(config map[string]any) (map[string]any, error) {
	if config == nil {
		config = map[string]any{}
	}
	mode := strings.TrimSpace(strAny(config["playbook_mode"]))
	content := strAny(config["playbook_content"])
	playbook := strings.TrimSpace(strAny(config["playbook"]))
	if mode == "" {
		if strings.TrimSpace(content) != "" {
			mode = "inline"
		} else if isPlaybookBasename(playbook) {
			mode = "file"
		} else {
			mode = "path"
		}
	}
	switch mode {
	case "inline":
		if strings.TrimSpace(content) == "" {
			return nil, &domain.ValidationError{Messages: []string{"playbook_content 不能为空"}}
		}
		if len([]byte(content)) > maxPlaybookContentBytes {
			return nil, &domain.ValidationError{Messages: []string{"playbook_content 超过大小上限(256KB)"}}
		}
		var v any
		if err := yaml.Unmarshal([]byte(content), &v); err != nil {
			return nil, &domain.ValidationError{Messages: []string{"playbook_content 不是合法 YAML"}}
		}
		config["playbook_mode"] = "inline"
		config["playbook_content"] = content
		config["playbook"] = playbook
	case "file":
		if !isPlaybookBasename(playbook) {
			return nil, &domain.ValidationError{Messages: []string{"playbook 文件名无效"}}
		}
		config["playbook_mode"] = "file"
		config["playbook"] = playbook
		delete(config, "playbook_content")
	case "path":
		if playbook == "" {
			return nil, &domain.ValidationError{Messages: []string{"playbook 路径不能为空"}}
		}
		if isPlaybookBasename(playbook) {
			config["playbook_mode"] = "file"
			config["playbook"] = playbook
			delete(config, "playbook_content")
			return config, nil
		}
		if !releasePlaybookPathRe.MatchString(playbook) {
			return nil, &domain.ValidationError{Messages: []string{"playbook 路径无效"}}
		}
		config["playbook_mode"] = "path"
		config["playbook"] = playbook
	default:
		return nil, &domain.ValidationError{Messages: []string{"playbook_mode 无效"}}
	}
	return config, nil
}

func newReleaseWebhookToken() (plain, enc, nonce, hash string, err error) {
	plain, err = RandomToken()
	if err != nil {
		return "", "", "", "", err
	}
	enc, nonce, err = EncryptSecret(plain)
	if err != nil {
		return "", "", "", "", err
	}
	sum := sha256.Sum256([]byte(plain))
	hash = hex.EncodeToString(sum[:])
	return plain, enc, nonce, hash, nil
}

func hashReleaseWebhookToken(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}

func backfillReleaseTaskWebhooks(db *sql.DB) error {
	rows, err := db.Query(`SELECT id FROM release_task WHERE webhook_token_hash='' OR webhook_token_enc='' OR webhook_token_nonce=''`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		_, enc, nonce, hash, err := newReleaseWebhookToken()
		if err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE release_task SET webhook_token_enc=$1, webhook_token_nonce=$2, webhook_token_hash=$3, webhook_enabled=CASE WHEN webhook_enabled=0 THEN 0 ELSE 1 END WHERE id=$4`, enc, nonce, hash, id); err != nil {
			return err
		}
	}
	return nil
}

func CreateReleaseTask(name, typ string, credentialID, resourceID int64, resourceIDs []int64, config map[string]any, createdBy string) (int64, error) {
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	ids := normalizeReleaseResourceIDs(resourceIDs, resourceID)
	resourceID = firstReleaseResourceID(ids)
	if name == "" {
		return 0, &domain.ValidationError{Messages: []string{"缺少必填字段: name"}}
	}
	if !domain.Contains(domain.ReleaseTaskTypes, typ) {
		return 0, &domain.ValidationError{Messages: []string{"type 无效"}}
	}
	if credentialID <= 0 {
		return 0, &domain.ValidationError{Messages: []string{"缺少必填字段: credential_id"}}
	}
	if (typ == "ansible_host" || typ == "ansible_role") && len(ids) == 0 {
		return 0, &domain.ValidationError{Messages: []string{"缺少必填字段: resource_ids"}}
	}
	if typ == "ansible_host" {
		nc, err := normalizeAnsibleReleaseConfig(config)
		if err != nil {
			return 0, err
		}
		config = nc
	}
	if typ == "helm" {
		nc, err := normalizeHelmReleaseConfig(config)
		if err != nil {
			return 0, err
		}
		config = nc
	}
	if typ == "ansible_role" {
		nc, err := normalizeAnsibleRoleReleaseConfig(config)
		if err != nil {
			return 0, err
		}
		config = nc
		if rid := int64Any(config["repo_credential_id"]); rid > 0 {
			cred, err := GetReleaseCredential(rid)
			if err != nil {
				return 0, err
			}
			if cred == nil || cred.Type != "external" {
				return 0, &domain.ValidationError{Messages: []string{"repo_credential_id 无效"}}
			}
		}
	}
	b, _ := json.Marshal(config)
	db, err := Open()
	if err != nil {
		return 0, err
	}
	_, enc, nonce, hash, err := newReleaseWebhookToken()
	if err != nil {
		return 0, err
	}
	now := domain.Now()
	res, err := db.Exec(`INSERT INTO release_task(name,type,status,credential_id,resource_id,resource_ids,config_json,log_text,created_by,started_at,finished_at,created_at,updated_at,webhook_token_enc,webhook_token_nonce,webhook_token_hash,webhook_enabled)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`, name, typ, "pending", credentialID, resourceID, marshalReleaseResourceIDs(ids), string(b), "", createdBy, "", "", now, now, enc, nonce, hash, 1)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func scanReleaseTask(scanner interface{ Scan(dest ...any) error }) (domain.ReleaseTask, error) {
	var t domain.ReleaseTask
	var rawIDs string
	var enc, nonce, hash string
	var enabled int
	if err := scanner.Scan(&t.ID, &t.Name, &t.Type, &t.Status, &t.CredentialID, &t.ResourceID, &rawIDs, &t.Config, &t.CreatedBy, &t.StartedAt, &t.FinishedAt, &t.CreatedAt, &t.UpdatedAt, &enc, &nonce, &hash, &enabled); err != nil {
		return domain.ReleaseTask{}, err
	}
	t.ResourceIDs = parseReleaseResourceIDs(rawIDs, t.ResourceID)
	t.ResourceID = firstReleaseResourceID(t.ResourceIDs)
	t.WebhookEnabled = enabled != 0
	if enc != "" && nonce != "" {
		plain, err := DecryptSecret(enc, nonce)
		if err != nil {
			return domain.ReleaseTask{}, err
		}
		t.WebhookToken = plain
	}
	_ = hash
	return t, nil
}

const releaseTaskSelect = `SELECT id,name,type,status,credential_id,resource_id,resource_ids,config_json,created_by,started_at,finished_at,created_at,updated_at,webhook_token_enc,webhook_token_nonce,webhook_token_hash,webhook_enabled FROM release_task`

func ListReleaseTasks() ([]domain.ReleaseTask, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(releaseTaskSelect + ` ORDER BY id DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ReleaseTask
	for rows.Next() {
		t, err := scanReleaseTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func GetReleaseTask(id int64) (*domain.ReleaseTask, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var t domain.ReleaseTask
	var rawIDs string
	var enc, nonce, hash string
	var enabled int
	err = db.QueryRow(`SELECT id,name,type,status,credential_id,resource_id,resource_ids,config_json,created_by,started_at,finished_at,created_at,updated_at,webhook_token_enc,webhook_token_nonce,webhook_token_hash,webhook_enabled,log_text FROM release_task WHERE id=$1`, id).
		Scan(&t.ID, &t.Name, &t.Type, &t.Status, &t.CredentialID, &t.ResourceID, &rawIDs, &t.Config, &t.CreatedBy, &t.StartedAt, &t.FinishedAt, &t.CreatedAt, &t.UpdatedAt, &enc, &nonce, &hash, &enabled, &t.LogText)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.ResourceIDs = parseReleaseResourceIDs(rawIDs, t.ResourceID)
	t.ResourceID = firstReleaseResourceID(t.ResourceIDs)
	t.WebhookEnabled = enabled != 0
	if enc != "" && nonce != "" {
		plain, err := DecryptSecret(enc, nonce)
		if err != nil {
			return nil, err
		}
		t.WebhookToken = plain
	}
	_ = hash
	return &t, nil
}

func GetReleaseTaskByWebhookToken(token string) (*domain.ReleaseTask, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	h := hashReleaseWebhookToken(token)
	var t domain.ReleaseTask
	var rawIDs string
	var enc, nonce, hash string
	var enabled int
	err = db.QueryRow(`SELECT id,name,type,status,credential_id,resource_id,resource_ids,config_json,created_by,started_at,finished_at,created_at,updated_at,webhook_token_enc,webhook_token_nonce,webhook_token_hash,webhook_enabled,log_text FROM release_task WHERE webhook_token_hash=$1`, h).
		Scan(&t.ID, &t.Name, &t.Type, &t.Status, &t.CredentialID, &t.ResourceID, &rawIDs, &t.Config, &t.CreatedBy, &t.StartedAt, &t.FinishedAt, &t.CreatedAt, &t.UpdatedAt, &enc, &nonce, &hash, &enabled, &t.LogText)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	plain, err := DecryptSecret(enc, nonce)
	if err != nil {
		return nil, err
	}
	if subtle.ConstantTimeCompare([]byte(plain), []byte(token)) != 1 {
		return nil, nil
	}
	t.ResourceIDs = parseReleaseResourceIDs(rawIDs, t.ResourceID)
	t.ResourceID = firstReleaseResourceID(t.ResourceIDs)
	t.WebhookEnabled = enabled != 0
	t.WebhookToken = plain
	if !t.WebhookEnabled {
		return nil, nil
	}
	return &t, nil
}

func RegenerateReleaseTaskWebhook(id int64) (*domain.ReleaseTask, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	_, enc, nonce, hash, err := newReleaseWebhookToken()
	if err != nil {
		return nil, err
	}
	res, err := db.Exec(`UPDATE release_task SET webhook_token_enc=$1, webhook_token_nonce=$2, webhook_token_hash=$3, updated_at=$4 WHERE id=$5`, enc, nonce, hash, domain.Now(), id)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, nil
	}
	return GetReleaseTask(id)
}

func SetReleaseTaskWebhookEnabled(id int64, enabled bool) (*domain.ReleaseTask, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	v := 0
	if enabled {
		v = 1
	}
	res, err := db.Exec(`UPDATE release_task SET webhook_enabled=$1, updated_at=$2 WHERE id=$3`, v, domain.Now(), id)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, nil
	}
	return GetReleaseTask(id)
}

func UpdateReleaseTaskStatus(id int64, status, logText, startedAt, finishedAt string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	_, err = db.Exec(`UPDATE release_task SET status=$1, log_text=$2, started_at=CASE WHEN $3!='' THEN $4 ELSE started_at END, finished_at=$5, updated_at=$6 WHERE id=$7`,
		status, logText, startedAt, startedAt, finishedAt, domain.Now(), id)
	return err
}

func AppendReleaseTaskLog(id int64, chunk string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	_, err = db.Exec(`UPDATE release_task SET log_text = CASE WHEN length(log_text) > 256000 THEN log_text ELSE log_text || $1 END, updated_at=$2 WHERE id=$3`, chunk, domain.Now(), id)
	return err
}

func MarkReleaseTaskRunning(id int64) (bool, error) {
	db, err := Open()
	if err != nil {
		return false, err
	}
	now := domain.Now()
	res, err := db.Exec(`UPDATE release_task SET status='running', log_text='', started_at=$1, finished_at='', updated_at=$2 WHERE id=$3 AND status IN ('pending','failed','success')`, now, now, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func FinishReleaseTask(id int64, status, logText string) error {
	return UpdateReleaseTaskStatus(id, status, logText, "", domain.Now())
}

func ReleaseKeepRuns() int {
	n := 10
	if db, err := Open(); err == nil {
		var v string
		_ = db.QueryRow(`SELECT value FROM release_setting WHERE key='keep_runs'`).Scan(&v)
		v = strings.TrimSpace(v)
		if v != "" {
			fmt.Sscanf(v, "%d", &n)
		}
	}
	if n <= 0 {
		v := strings.TrimSpace(EnvOr("OMNIX_RELEASE_KEEP_RUNS", "10"))
		fmt.Sscanf(v, "%d", &n)
	}
	if n <= 0 {
		n = 10
	}
	if n > 100 {
		n = 100
	}
	return n
}

func GetReleaseKeepRuns() (int, error) { return ReleaseKeepRuns(), nil }

func SetReleaseKeepRuns(n int) error {
	if n <= 0 || n > 100 {
		return &domain.ValidationError{Messages: []string{"保留次数需在 1-100 之间"}}
	}
	db, err := Open()
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO release_setting(key,value) VALUES('keep_runs',$1) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, fmt.Sprintf("%d", n))
	return err
}

func CreateReleaseTaskRun(taskID int64, taskName, createdBy string) (int64, error) {
	db, err := Open()
	if err != nil {
		return 0, err
	}
	now := domain.Now()
	var id int64
	err = db.QueryRow(`INSERT INTO release_task_run(task_id,task_name,status,log_text,created_by,started_at,finished_at,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		taskID, taskName, "running", "", createdBy, now, "", now).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func AppendReleaseTaskRunLog(taskID, runID int64, chunk string) error {
	if chunk == "" {
		return nil
	}
	db, err := Open()
	if err != nil {
		return err
	}
	now := domain.Now()
	if runID > 0 {
		_, _ = db.Exec(`UPDATE release_task_run SET log_text = CASE WHEN length(log_text) > 256000 THEN log_text ELSE log_text || $1 END WHERE id=$2 AND task_id=$3`, chunk, runID, taskID)
	}
	_, err = db.Exec(`UPDATE release_task SET log_text = CASE WHEN length(log_text) > 256000 THEN log_text ELSE log_text || $1 END, updated_at=$2 WHERE id=$3`, chunk, now, taskID)
	return err
}

func FinishReleaseTaskRun(taskID, runID int64, status, logText string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	now := domain.Now()
	if runID > 0 {
		_, _ = db.Exec(`UPDATE release_task_run SET status=$1, log_text=$2, finished_at=$3 WHERE id=$4 AND task_id=$5`, status, logText, now, runID, taskID)
	}
	_, err = db.Exec(`UPDATE release_task SET status=$1, log_text=$2, finished_at=$3, updated_at=$4 WHERE id=$5`, status, logText, now, now, taskID)
	if err != nil {
		return err
	}
	return cleanupReleaseTaskRuns(db, taskID)
}

func cleanupReleaseTaskRuns(db *sql.DB, taskID int64) error {
	keep := ReleaseKeepRuns()
	_, err := db.Exec(`DELETE FROM release_task_run WHERE task_id=$1 AND id NOT IN (SELECT id FROM release_task_run WHERE task_id=$2 ORDER BY id DESC LIMIT $3)`, taskID, taskID, keep)
	return err
}

func ListReleaseTaskRuns(taskID int64, limit int) ([]domain.ReleaseTaskRun, error) {
	if limit <= 0 {
		limit = ReleaseKeepRuns()
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id,task_id,task_name,status,log_text,created_by,started_at,finished_at,created_at FROM release_task_run WHERE task_id=$1 ORDER BY id DESC LIMIT $2`, taskID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ReleaseTaskRun
	for rows.Next() {
		var it domain.ReleaseTaskRun
		if err := rows.Scan(&it.ID, &it.TaskID, &it.TaskName, &it.Status, &it.LogText, &it.CreatedBy, &it.StartedAt, &it.FinishedAt, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func UpdateReleaseTask(id int64, name, typ string, credentialID, resourceID int64, resourceIDs []int64, config map[string]any) error {
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	ids := normalizeReleaseResourceIDs(resourceIDs, resourceID)
	resourceID = firstReleaseResourceID(ids)
	if name == "" {
		return &domain.ValidationError{Messages: []string{"缺少必填字段: name"}}
	}
	if !domain.Contains(domain.ReleaseTaskTypes, typ) {
		return &domain.ValidationError{Messages: []string{"type 无效"}}
	}
	if credentialID <= 0 {
		return &domain.ValidationError{Messages: []string{"缺少必填字段: credential_id"}}
	}
	if (typ == "ansible_host" || typ == "ansible_role") && len(ids) == 0 {
		return &domain.ValidationError{Messages: []string{"缺少必填字段: resource_ids"}}
	}
	if typ == "ansible_host" {
		nc, err := normalizeAnsibleReleaseConfig(config)
		if err != nil {
			return err
		}
		config = nc
	}
	if typ == "helm" {
		nc, err := normalizeHelmReleaseConfig(config)
		if err != nil {
			return err
		}
		config = nc
	}
	if typ == "ansible_role" {
		nc, err := normalizeAnsibleRoleReleaseConfig(config)
		if err != nil {
			return err
		}
		config = nc
		if rid := int64Any(config["repo_credential_id"]); rid > 0 {
			cred, err := GetReleaseCredential(rid)
			if err != nil {
				return err
			}
			if cred == nil || cred.Type != "external" {
				return &domain.ValidationError{Messages: []string{"repo_credential_id 无效"}}
			}
		}
	}
	b, _ := json.Marshal(config)
	db, err := Open()
	if err != nil {
		return err
	}
	res, err := db.Exec(`UPDATE release_task SET name=$1, type=$2, credential_id=$3, resource_id=$4, resource_ids=$5, config_json=$6, updated_at=$7 WHERE id=$8 AND status <> 'running'`,
		name, typ, credentialID, resourceID, marshalReleaseResourceIDs(ids), string(b), domain.Now(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("任务不存在或正在执行中")
	}
	return nil
}
