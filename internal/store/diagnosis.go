package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"omnix/internal/domain"
)

type DiagnosisConnection struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Type         string  `json:"type"` // ssh | k8s
	Host         string  `json:"host,omitempty"`
	Port         int     `json:"port,omitempty"`
	Username     string  `json:"username,omitempty"`
	KubeContext  string  `json:"kube_context,omitempty"`
	CredentialID int64   `json:"credential_id,omitempty"`
	HasSecret    bool    `json:"has_secret"`
	ResourceIDs  []int64 `json:"resource_ids"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

type DiagnosisModelConfig struct {
	BaseURL   string `json:"base_url"`
	Model     string `json:"model"`
	HasAPIKey bool   `json:"has_api_key"`
	UpdatedAt string `json:"updated_at"`
}

type DiagnosisRun struct {
	ID           int64  `json:"id"`
	ConnectionID int64  `json:"connection_id"`
	ResourceID   *int64 `json:"resource_id,omitempty"`
	Requester    string `json:"requester"`
	Symptom      string `json:"symptom"`
	Evidence     string `json:"evidence"`
	Report       string `json:"report"`
	Model        string `json:"model"`
	Status       string `json:"status"` // running|success|failed
	Error        string `json:"error,omitempty"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

func MigrateDiagnosis(db *sql.DB) error {
	var stmts []string
	if IsPostgres() {
		stmts = []string{
			`CREATE TABLE IF NOT EXISTS diagnosis_connection (
				id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
				name TEXT NOT NULL,
				type TEXT NOT NULL,
				host TEXT NOT NULL DEFAULT '',
				port INTEGER NOT NULL DEFAULT 0,
				username TEXT NOT NULL DEFAULT '',
				kube_context TEXT NOT NULL DEFAULT '',
				secret_cipher TEXT NOT NULL DEFAULT '',
				secret_nonce TEXT NOT NULL DEFAULT '',
				credential_id BIGINT NOT NULL DEFAULT 0,
				created_at TEXT NOT NULL DEFAULT '',
				updated_at TEXT NOT NULL DEFAULT ''
			)`,
			`CREATE TABLE IF NOT EXISTS diagnosis_connection_resource (
				connection_id BIGINT NOT NULL,
				resource_id BIGINT NOT NULL,
				PRIMARY KEY(connection_id, resource_id)
			)`,
			`CREATE TABLE IF NOT EXISTS diagnosis_model_config (
				id INTEGER PRIMARY KEY CHECK (id = 1),
				base_url TEXT NOT NULL DEFAULT '',
				model TEXT NOT NULL DEFAULT '',
				api_key_cipher TEXT NOT NULL DEFAULT '',
				api_key_nonce TEXT NOT NULL DEFAULT '',
				updated_at TEXT NOT NULL DEFAULT ''
			)`,
			`CREATE TABLE IF NOT EXISTS diagnosis_run (
				id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
				connection_id BIGINT NOT NULL,
				resource_id BIGINT,
				requester TEXT NOT NULL DEFAULT '',
				symptom TEXT NOT NULL DEFAULT '',
				evidence TEXT NOT NULL DEFAULT '',
				report TEXT NOT NULL DEFAULT '',
				model TEXT NOT NULL DEFAULT '',
				status TEXT NOT NULL DEFAULT '',
				error TEXT NOT NULL DEFAULT '',
				created_at TEXT NOT NULL DEFAULT '',
				updated_at TEXT NOT NULL DEFAULT ''
			)`,
		}
	} else {
		stmts = []string{
			`CREATE TABLE IF NOT EXISTS diagnosis_connection (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				type TEXT NOT NULL,
				host TEXT NOT NULL DEFAULT '',
				port INTEGER NOT NULL DEFAULT 0,
				username TEXT NOT NULL DEFAULT '',
				kube_context TEXT NOT NULL DEFAULT '',
				secret_cipher TEXT NOT NULL DEFAULT '',
				secret_nonce TEXT NOT NULL DEFAULT '',
				credential_id INTEGER NOT NULL DEFAULT 0,
				created_at TEXT NOT NULL DEFAULT '',
				updated_at TEXT NOT NULL DEFAULT ''
			)`,
			`CREATE TABLE IF NOT EXISTS diagnosis_connection_resource (
				connection_id INTEGER NOT NULL,
				resource_id INTEGER NOT NULL,
				PRIMARY KEY(connection_id, resource_id)
			)`,
			`CREATE TABLE IF NOT EXISTS diagnosis_model_config (
				id INTEGER PRIMARY KEY CHECK (id = 1),
				base_url TEXT NOT NULL DEFAULT '',
				model TEXT NOT NULL DEFAULT '',
				api_key_cipher TEXT NOT NULL DEFAULT '',
				api_key_nonce TEXT NOT NULL DEFAULT '',
				updated_at TEXT NOT NULL DEFAULT ''
			)`,
			`CREATE TABLE IF NOT EXISTS diagnosis_run (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				connection_id INTEGER NOT NULL,
				resource_id INTEGER,
				requester TEXT NOT NULL DEFAULT '',
				symptom TEXT NOT NULL DEFAULT '',
				evidence TEXT NOT NULL DEFAULT '',
				report TEXT NOT NULL DEFAULT '',
				model TEXT NOT NULL DEFAULT '',
				status TEXT NOT NULL DEFAULT '',
				error TEXT NOT NULL DEFAULT '',
				created_at TEXT NOT NULL DEFAULT '',
				updated_at TEXT NOT NULL DEFAULT ''
			)`,
		}
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	// best-effort migration for existing DBs
	if IsPostgres() {
		_, _ = db.Exec(`ALTER TABLE diagnosis_connection ADD COLUMN IF NOT EXISTS credential_id BIGINT NOT NULL DEFAULT 0`)
	} else {
		_, _ = db.Exec(`ALTER TABLE diagnosis_connection ADD COLUMN credential_id INTEGER NOT NULL DEFAULT 0`)
	}
	return nil
}

func nowTS() string { return time.Now().UTC().Format(time.RFC3339) }

func normalizeConnType(v string) (string, error) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v != "ssh" && v != "k8s" {
		return "", fmt.Errorf("连接类型不支持")
	}
	return v, nil
}

func validateDiagnosisCredential(connType string, cred *domain.ReleaseCredential) error {
	switch connType {
	case "ssh":
		if cred.Type != "ssh" || (cred.AuthType != "" && cred.AuthType != "password" && cred.AuthType != "private_key" && cred.AuthType != "ssh_cert" && cred.AuthType != "ssh_ca_agent") {
			return fmt.Errorf("SSH 诊断仅支持 SSH 凭证（password/private_key/ssh_cert/ssh_ca_agent）")
		}
		if cred.AuthType == "ssh_ca_agent" {
			if _, _, msgs := normalizeSSHCAMeta(cred.Meta); len(msgs) > 0 {
				return fmt.Errorf("凭证CA元数据无效: %s", strings.Join(msgs, "; "))
			}
		}
	case "k8s":
		if cred.Type != "kubernetes" {
			return fmt.Errorf("K8s 诊断仅支持 kubernetes 凭证")
		}
	}
	return nil
}

func normalizeCredentialRef(connType string, credentialID int64) (int64, error) {
	if credentialID <= 0 {
		return 0, nil
	}
	cred, err := GetReleaseCredential(credentialID)
	if err != nil {
		return 0, err
	}
	if cred == nil {
		return 0, fmt.Errorf("凭证不存在")
	}
	if err := validateDiagnosisCredential(connType, cred); err != nil {
		return 0, err
	}
	return credentialID, nil
}

func normalizeDiagnosisResourceIDs(resourceIDs []int64) ([]int64, error) {
	var out []int64
	seen := map[int64]bool{}
	for _, rid := range resourceIDs {
		if rid <= 0 || seen[rid] {
			continue
		}
		seen[rid] = true
		res, err := GetResource(rid)
		if err != nil {
			return nil, err
		}
		if res == nil {
			return nil, fmt.Errorf("关联资源不存在: %d", rid)
		}
		out = append(out, rid)
	}
	return out, nil
}

func CreateDiagnosisConnection(name, connType, host string, port int, username, kubeContext, secret string, credentialID int64, resourceIDs []int64) (int64, error) {
	connType, err := normalizeConnType(connType)
	if err != nil {
		return 0, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, fmt.Errorf("连接名称不能为空")
	}
	credentialID, err = normalizeCredentialRef(connType, credentialID)
	if err != nil {
		return 0, err
	}
	resourceIDs, err = normalizeDiagnosisResourceIDs(resourceIDs)
	if err != nil {
		return 0, err
	}
	if connType == "ssh" {
		if strings.TrimSpace(host) == "" && len(resourceIDs) == 0 {
			return 0, fmt.Errorf("SSH 主机不能为空")
		}
		if credentialID <= 0 && strings.TrimSpace(username) == "" {
			return 0, fmt.Errorf("SSH 用户名不能为空")
		}
		if port <= 0 {
			port = 22
		}
	} else {
		host, username, port = "", "", 0
	}
	var cipher, nonce string
	if credentialID <= 0 && strings.TrimSpace(secret) != "" {
		cipher, nonce, err = EncryptSecret(secret)
		if err != nil {
			return 0, err
		}
	}
	db, err := Open()
	if err != nil {
		return 0, err
	}
	ts := nowTS()
	res, err := db.Exec(`INSERT INTO diagnosis_connection(name,type,host,port,username,kube_context,secret_cipher,secret_nonce,credential_id,created_at,updated_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$10)`, name, connType, strings.TrimSpace(host), port, strings.TrimSpace(username), strings.TrimSpace(kubeContext), cipher, nonce, credentialID, ts)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		// postgres
		err = db.QueryRow(`SELECT id FROM diagnosis_connection WHERE name=$1 AND created_at=$2 ORDER BY id DESC LIMIT 1`, name, ts).Scan(&id)
		if err != nil {
			return 0, err
		}
	}
	if err := setDiagnosisConnectionResources(db, id, resourceIDs); err != nil {
		return 0, err
	}
	return id, nil
}

func setDiagnosisConnectionResources(db *sql.DB, connID int64, resourceIDs []int64) error {
	if _, err := db.Exec(`DELETE FROM diagnosis_connection_resource WHERE connection_id=$1`, connID); err != nil {
		return err
	}
	for _, rid := range resourceIDs {
		if _, err := db.Exec(`INSERT INTO diagnosis_connection_resource(connection_id,resource_id) VALUES($1,$2)`, connID, rid); err != nil {
			return err
		}
	}
	return nil
}

func listDiagnosisConnectionResourceIDs(db *sql.DB, connID int64) ([]int64, error) {
	rows, err := db.Query(`SELECT resource_id FROM diagnosis_connection_resource WHERE connection_id=$1 ORDER BY resource_id`, connID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func ListDiagnosisConnections() ([]DiagnosisConnection, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id,name,type,host,port,username,kube_context,credential_id,CASE WHEN secret_cipher<>'' OR credential_id>0 THEN 1 ELSE 0 END,created_at,updated_at FROM diagnosis_connection ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	var out []DiagnosisConnection
	for rows.Next() {
		var c DiagnosisConnection
		var has int
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.Host, &c.Port, &c.Username, &c.KubeContext, &c.CredentialID, &has, &c.CreatedAt, &c.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		c.HasSecret = has == 1
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range out {
		rids, err := listDiagnosisConnectionResourceIDs(db, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].ResourceIDs = rids
	}
	return out, nil
}

func GetDiagnosisConnection(id int64) (*DiagnosisConnection, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var c DiagnosisConnection
	var has int
	err = db.QueryRow(`SELECT id,name,type,host,port,username,kube_context,credential_id,CASE WHEN secret_cipher<>'' OR credential_id>0 THEN 1 ELSE 0 END,created_at,updated_at FROM diagnosis_connection WHERE id=$1`, id).
		Scan(&c.ID, &c.Name, &c.Type, &c.Host, &c.Port, &c.Username, &c.KubeContext, &c.CredentialID, &has, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	c.HasSecret = has == 1
	rids, err := listDiagnosisConnectionResourceIDs(db, c.ID)
	if err != nil {
		return nil, err
	}
	c.ResourceIDs = rids
	return &c, nil
}

func UpdateDiagnosisConnection(id int64, name, connType, host string, port int, username, kubeContext, secret string, credentialID int64, resourceIDs []int64) error {
	connType, err := normalizeConnType(connType)
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("连接名称不能为空")
	}
	credentialID, err = normalizeCredentialRef(connType, credentialID)
	if err != nil {
		return err
	}
	resourceIDs, err = normalizeDiagnosisResourceIDs(resourceIDs)
	if err != nil {
		return err
	}
	if connType == "ssh" {
		if strings.TrimSpace(host) == "" && len(resourceIDs) == 0 {
			return fmt.Errorf("SSH 主机不能为空")
		}
		if credentialID <= 0 && strings.TrimSpace(username) == "" {
			return fmt.Errorf("SSH 用户名不能为空")
		}
		if port <= 0 {
			port = 22
		}
	} else {
		host, username, port = "", "", 0
	}
	db, err := Open()
	if err != nil {
		return err
	}
	ts := nowTS()
	if credentialID > 0 {
		// bind credential, clear stored secret copy
		_, err = db.Exec(`UPDATE diagnosis_connection SET name=$1,type=$2,host=$3,port=$4,username=$5,kube_context=$6,secret_cipher='',secret_nonce='',credential_id=$7,updated_at=$8 WHERE id=$9`,
			name, connType, strings.TrimSpace(host), port, strings.TrimSpace(username), strings.TrimSpace(kubeContext), credentialID, ts, id)
	} else if strings.TrimSpace(secret) != "" {
		cipher, nonce, e := EncryptSecret(secret)
		if e != nil {
			return e
		}
		_, err = db.Exec(`UPDATE diagnosis_connection SET name=$1,type=$2,host=$3,port=$4,username=$5,kube_context=$6,secret_cipher=$7,secret_nonce=$8,credential_id=0,updated_at=$9 WHERE id=$10`,
			name, connType, strings.TrimSpace(host), port, strings.TrimSpace(username), strings.TrimSpace(kubeContext), cipher, nonce, ts, id)
	} else {
		_, err = db.Exec(`UPDATE diagnosis_connection SET name=$1,type=$2,host=$3,port=$4,username=$5,kube_context=$6,credential_id=$7,updated_at=$8 WHERE id=$9`,
			name, connType, strings.TrimSpace(host), port, strings.TrimSpace(username), strings.TrimSpace(kubeContext), credentialID, ts, id)
	}
	if err != nil {
		return err
	}
	return setDiagnosisConnectionResources(db, id, resourceIDs)
}

func DeleteDiagnosisConnection(id int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM diagnosis_connection_resource WHERE connection_id=$1`, id); err != nil {
		return err
	}
	_, err = db.Exec(`DELETE FROM diagnosis_connection WHERE id=$1`, id)
	return err
}

func GetDiagnosisConnectionSecret(id int64) (string, error) {
	db, err := Open()
	if err != nil {
		return "", err
	}
	var cipher, nonce string
	var credentialID int64
	err = db.QueryRow(`SELECT secret_cipher, secret_nonce, credential_id FROM diagnosis_connection WHERE id=$1`, id).Scan(&cipher, &nonce, &credentialID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("连接不存在")
		}
		return "", err
	}
	if credentialID > 0 {
		return GetReleaseCredentialSecret(credentialID)
	}
	if strings.TrimSpace(cipher) == "" {
		return "", nil
	}
	return DecryptSecret(cipher, nonce)
}

type DiagnosisResolvedAuth struct {
	Host           string
	Port           int
	Username       string
	AuthType       string
	Secret         string
	KubeContext    string
	Resource       *domain.Resource
	CredentialID   int64
	CredentialMeta string
}

func selectDiagnosisTargetResource(conn *DiagnosisConnection, resourceID *int64) (int64, error) {
	if resourceID != nil && *resourceID > 0 {
		for _, id := range conn.ResourceIDs {
			if id == *resourceID {
				return *resourceID, nil
			}
		}
		return 0, fmt.Errorf("目标资源不属于该连接")
	}
	if len(conn.ResourceIDs) == 1 {
		return conn.ResourceIDs[0], nil
	}
	return 0, fmt.Errorf("请选择目标主机")
}

func ResolveDiagnosisConnectionAuth(conn *DiagnosisConnection, resourceID *int64) (*DiagnosisResolvedAuth, error) {
	if conn == nil {
		return nil, fmt.Errorf("连接不存在")
	}
	out := &DiagnosisResolvedAuth{Host: conn.Host, Port: conn.Port, Username: conn.Username, KubeContext: conn.KubeContext}
	if conn.CredentialID > 0 {
		cred, cerr := GetReleaseCredential(conn.CredentialID)
		if cerr != nil {
			return nil, cerr
		}
		if cred == nil {
			return nil, fmt.Errorf("凭证不存在")
		}
		sec, serr := GetReleaseCredentialSecret(conn.CredentialID)
		if serr != nil {
			return nil, serr
		}
		out.Secret = sec
		out.AuthType = cred.AuthType
		out.CredentialID = cred.ID
		out.CredentialMeta = cred.Meta
		if err := validateDiagnosisCredential(conn.Type, cred); err != nil {
			return nil, err
		}
		switch conn.Type {
		case "ssh":
			out.Username = cred.Username
			if cred.Port > 0 {
				out.Port = cred.Port
			}
		}
	} else {
		sec, serr := GetDiagnosisConnectionSecret(conn.ID)
		if serr != nil {
			return nil, serr
		}
		out.Secret = sec
	}

	switch conn.Type {
	case "ssh":
		if len(conn.ResourceIDs) > 0 {
			rid, err := selectDiagnosisTargetResource(conn, resourceID)
			if err != nil {
				return nil, err
			}
			res, err := GetResource(rid)
			if err != nil {
				return nil, err
			}
			if res == nil {
				return nil, fmt.Errorf("关联资源不存在: %d", rid)
			}
			if strings.TrimSpace(res.ReleasedAt) != "" {
				return nil, fmt.Errorf("资源已回收: %s", res.Name)
			}
			host := strings.TrimSpace(res.IP)
			if host == "" {
				host = strings.TrimSpace(res.PrivateIP)
			}
			if host == "" {
				return nil, fmt.Errorf("资源缺少可用 IP: %s", res.Name)
			}
			out.Host = host
			out.Resource = res
			if out.Port <= 0 {
				out.Port = 22
			}
			if strings.TrimSpace(out.Username) == "" {
				return nil, fmt.Errorf("SSH 用户名不能为空")
			}
		}
	case "k8s":
		// resource is context only; best-effort lookup, never blocks execution
		if resourceID != nil && *resourceID > 0 {
			for _, id := range conn.ResourceIDs {
				if id == *resourceID {
					if res, err := GetResource(id); err == nil && res != nil {
						out.Resource = res
					}
					break
				}
			}
		} else if len(conn.ResourceIDs) == 1 {
			if res, err := GetResource(conn.ResourceIDs[0]); err == nil && res != nil {
				out.Resource = res
			}
		}
	}
	return out, nil
}

func GetDiagnosisModelConfig() (*DiagnosisModelConfig, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var cfg DiagnosisModelConfig
	var cipher string
	err = db.QueryRow(`SELECT base_url, model, CASE WHEN api_key_cipher<>'' THEN 1 ELSE 0 END, updated_at FROM diagnosis_model_config WHERE id=1`).Scan(&cfg.BaseURL, &cfg.Model, &cfg.HasAPIKey, &cfg.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return &DiagnosisModelConfig{}, nil
	}
	if err != nil {
		return nil, err
	}
	_ = cipher
	return &cfg, nil
}

func GetDiagnosisModelConfigSecret() (baseURL, model, apiKey string, err error) {
	db, err := Open()
	if err != nil {
		return "", "", "", err
	}
	var cipher, nonce string
	err = db.QueryRow(`SELECT base_url, model, api_key_cipher, api_key_nonce FROM diagnosis_model_config WHERE id=1`).Scan(&baseURL, &model, &cipher, &nonce)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", fmt.Errorf("AI 模型未配置")
	}
	if err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(cipher) == "" {
		return baseURL, model, "", nil
	}
	apiKey, err = DecryptSecret(cipher, nonce)
	return baseURL, model, apiKey, err
}

func SaveDiagnosisModelConfig(baseURL, model, apiKey string) error {
	baseURL = strings.TrimSpace(baseURL)
	model = strings.TrimSpace(model)
	if baseURL == "" || model == "" {
		return fmt.Errorf("base_url 和 model 不能为空")
	}
	db, err := Open()
	if err != nil {
		return err
	}
	ts := nowTS()
	var cipher, nonce string
	if strings.TrimSpace(apiKey) != "" {
		cipher, nonce, err = EncryptSecret(apiKey)
		if err != nil {
			return err
		}
	} else {
		// keep existing key if any
		_ = db.QueryRow(`SELECT api_key_cipher, api_key_nonce FROM diagnosis_model_config WHERE id=1`).Scan(&cipher, &nonce)
	}
	// upsert
	_, err = db.Exec(`DELETE FROM diagnosis_model_config WHERE id=1`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO diagnosis_model_config(id,base_url,model,api_key_cipher,api_key_nonce,updated_at) VALUES(1,$1,$2,$3,$4,$5)`,
		baseURL, model, cipher, nonce, ts)
	return err
}

func CreateDiagnosisRun(connID int64, resourceID *int64, requester, symptom string) (int64, error) {
	db, err := Open()
	if err != nil {
		return 0, err
	}
	ts := nowTS()
	res, err := db.Exec(`INSERT INTO diagnosis_run(connection_id,resource_id,requester,symptom,evidence,report,model,status,error,created_at,updated_at)
		VALUES($1,$2,$3,$4,'','','','running','',$5,$5)`, connID, resourceID, requester, strings.TrimSpace(symptom), ts)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		err = db.QueryRow(`SELECT id FROM diagnosis_run WHERE connection_id=$1 AND created_at=$2 ORDER BY id DESC LIMIT 1`, connID, ts).Scan(&id)
		if err != nil {
			return 0, err
		}
	}
	return id, nil
}

func FinishDiagnosisRun(id int64, evidence, report, model, status, errMsg string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	_, err = db.Exec(`UPDATE diagnosis_run SET evidence=$1,report=$2,model=$3,status=$4,error=$5,updated_at=$6 WHERE id=$7`,
		evidence, report, model, status, errMsg, nowTS(), id)
	return err
}

func ListDiagnosisRuns(limit int) ([]DiagnosisRun, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id,connection_id,resource_id,requester,symptom,evidence,report,model,status,error,created_at,updated_at FROM diagnosis_run ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DiagnosisRun
	for rows.Next() {
		var r DiagnosisRun
		var rid sql.NullInt64
		if err := rows.Scan(&r.ID, &r.ConnectionID, &rid, &r.Requester, &r.Symptom, &r.Evidence, &r.Report, &r.Model, &r.Status, &r.Error, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		if rid.Valid {
			v := rid.Int64
			r.ResourceID = &v
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func GetDiagnosisRun(id int64) (*DiagnosisRun, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var r DiagnosisRun
	var rid sql.NullInt64
	err = db.QueryRow(`SELECT id,connection_id,resource_id,requester,symptom,evidence,report,model,status,error,created_at,updated_at FROM diagnosis_run WHERE id=$1`, id).
		Scan(&r.ID, &r.ConnectionID, &rid, &r.Requester, &r.Symptom, &r.Evidence, &r.Report, &r.Model, &r.Status, &r.Error, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if rid.Valid {
		v := rid.Int64
		r.ResourceID = &v
	}
	return &r, nil
}

func (c DiagnosisConnection) Redacted() DiagnosisConnection {
	// secrets never loaded here
	return c
}

func MarshalEvidence(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func ValidateDiagnosisSymptom(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return fmt.Errorf("故障现象不能为空")
	}
	if len([]rune(s)) > 2000 {
		return fmt.Errorf("故障现象过长")
	}
	return nil
}

func ValidateDiagnosisConnectionInput(name, connType string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("连接名称不能为空")
	}
	_, err := normalizeConnType(connType)
	return err
}

var _ = domain.Now
