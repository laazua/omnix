package app

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type CloudAccount struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Provider    string   `json:"provider"`
	AccessKeyID string   `json:"access_key_id"`
	SecretMask  string   `json:"secret_masked"`
	HasSecret   bool     `json:"has_secret"`
	Regions     []string `json:"regions"`
	Enabled     bool     `json:"enabled"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

var CloudProviders = []string{"aliyun", "tencent", "aws"}

func migrateCloudAccount(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS cloud_account (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  provider TEXT NOT NULL,
  access_key_id TEXT NOT NULL DEFAULT '',
  secret_ciphertext TEXT NOT NULL DEFAULT '',
  secret_nonce TEXT NOT NULL DEFAULT '',
  regions TEXT NOT NULL DEFAULT '[]',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`)
	return err
}

func cloudEncKey() ([]byte, error) {
	v := strings.TrimSpace(os.Getenv("OMNIX_ENCRYPTION_KEY"))
	if v == "" {
		return nil, fmt.Errorf("未配置 OMNIX_ENCRYPTION_KEY")
	}
	sum := sha256.Sum256([]byte(v))
	return sum[:], nil
}

func encryptSecret(plain string) (ciphertext, nonce string, err error) {
	key, err := cloudEncKey()
	if err != nil {
		return "", "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", "", err
	}
	n := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(n); err != nil {
		return "", "", err
	}
	c := gcm.Seal(nil, n, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(c), base64.StdEncoding.EncodeToString(n), nil
}

func decryptSecret(ciphertext, nonce string) (string, error) {
	if ciphertext == "" || nonce == "" {
		return "", nil
	}
	key, err := cloudEncKey()
	if err != nil {
		return "", err
	}
	c, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	n, err := base64.StdEncoding.DecodeString(nonce)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	p, err := gcm.Open(nil, n, c, nil)
	if err != nil {
		return "", err
	}
	return string(p), nil
}

func maskAccessKey(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	if len(id) <= 8 {
		return "****"
	}
	return "****" + id[len(id)-4:]
}

func normalizeRegions(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range in {
		for _, p := range strings.Split(r, ",") {
			p = strings.TrimSpace(p)
			if p == "" || seen[p] {
				continue
			}
			seen[p] = true
			out = append(out, p)
		}
	}
	if out == nil {
		out = []string{}
	}
	return out
}

func parseRegionsJSON(s string) []string {
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return []string{}
	}
	return normalizeRegions(out)
}

func marshalRegions(regions []string) string {
	b, _ := json.Marshal(normalizeRegions(regions))
	return string(b)
}

func validateCloudAccount(name, provider, accessKeyID string, regions []string) []string {
	var msgs []string
	if strings.TrimSpace(name) == "" {
		msgs = append(msgs, "缺少必填字段: name")
	}
	if !contains(CloudProviders, provider) {
		msgs = append(msgs, "provider 无效: "+provider)
	}
	if strings.TrimSpace(accessKeyID) == "" {
		msgs = append(msgs, "缺少必填字段: access_key_id")
	}
	if len(normalizeRegions(regions)) == 0 {
		msgs = append(msgs, "缺少必填字段: regions")
	}
	return msgs
}

func createCloudAccount(name, provider, accessKeyID, secret string, regions []string, enabled bool) (int64, error) {
	name = strings.TrimSpace(name)
	provider = strings.TrimSpace(provider)
	accessKeyID = strings.TrimSpace(accessKeyID)
	regions = normalizeRegions(regions)
	if msgs := validateCloudAccount(name, provider, accessKeyID, regions); len(msgs) > 0 {
		return 0, &ValidationError{Messages: msgs}
	}
	if strings.TrimSpace(secret) == "" {
		return 0, &ValidationError{Messages: []string{"缺少必填字段: secret"}}
	}
	ct, nonce, err := encryptSecret(secret)
	if err != nil {
		return 0, err
	}
	db, err := open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	en := 0
	if enabled {
		en = 1
	}
	res, err := db.Exec(`INSERT INTO cloud_account (name, provider, access_key_id, secret_ciphertext, secret_nonce, regions, enabled, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, name, provider, accessKeyID, ct, nonce, marshalRegions(regions), en, now(), now())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, validationError("名称已存在: " + name)
		}
		return 0, err
	}
	return res.LastInsertId()
}

func listCloudAccounts() ([]CloudAccount, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, name, provider, access_key_id, secret_ciphertext, regions, enabled, created_at, updated_at FROM cloud_account ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CloudAccount
	for rows.Next() {
		var a CloudAccount
		var ct, regions string
		var enabled int
		if err := rows.Scan(&a.ID, &a.Name, &a.Provider, &a.AccessKeyID, &ct, &regions, &enabled, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		a.HasSecret = ct != ""
		a.SecretMask = maskAccessKey(a.AccessKeyID)
		a.Regions = parseRegionsJSON(regions)
		a.Enabled = enabled == 1
		out = append(out, a)
	}
	return out, rows.Err()
}

func getCloudAccount(id int64) (*CloudAccount, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var a CloudAccount
	var ct, regions string
	var enabled int
	err = db.QueryRow(`SELECT id, name, provider, access_key_id, secret_ciphertext, regions, enabled, created_at, updated_at FROM cloud_account WHERE id=?`, id).
		Scan(&a.ID, &a.Name, &a.Provider, &a.AccessKeyID, &ct, &regions, &enabled, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.HasSecret = ct != ""
	a.SecretMask = maskAccessKey(a.AccessKeyID)
	a.Regions = parseRegionsJSON(regions)
	a.Enabled = enabled == 1
	return &a, nil
}

func getCloudAccountSecret(id int64) (string, error) {
	db, err := open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	var ct, nonce string
	err = db.QueryRow(`SELECT secret_ciphertext, secret_nonce FROM cloud_account WHERE id=?`, id).Scan(&ct, &nonce)
	if err != nil {
		return "", err
	}
	return decryptSecret(ct, nonce)
}

func updateCloudAccount(id int64, name, provider, accessKeyID, secret string, regions []string, enabled bool) (*CloudAccount, error) {
	name = strings.TrimSpace(name)
	provider = strings.TrimSpace(provider)
	accessKeyID = strings.TrimSpace(accessKeyID)
	regions = normalizeRegions(regions)
	if msgs := validateCloudAccount(name, provider, accessKeyID, regions); len(msgs) > 0 {
		return nil, &ValidationError{Messages: msgs}
	}
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	en := 0
	if enabled {
		en = 1
	}
	if strings.TrimSpace(secret) != "" {
		ct, nonce, err := encryptSecret(secret)
		if err != nil {
			return nil, err
		}
		_, err = db.Exec(`UPDATE cloud_account SET name=?, provider=?, access_key_id=?, secret_ciphertext=?, secret_nonce=?, regions=?, enabled=?, updated_at=? WHERE id=?`,
			name, provider, accessKeyID, ct, nonce, marshalRegions(regions), en, now(), id)
		if err != nil {
			return nil, mapCloudAccountWriteErr(err, name)
		}
	} else {
		_, err = db.Exec(`UPDATE cloud_account SET name=?, provider=?, access_key_id=?, regions=?, enabled=?, updated_at=? WHERE id=?`,
			name, provider, accessKeyID, marshalRegions(regions), en, now(), id)
		if err != nil {
			return nil, mapCloudAccountWriteErr(err, name)
		}
	}
	return getCloudAccount(id)
}

func mapCloudAccountWriteErr(err error, name string) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return validationError("名称已存在: " + name)
	}
	return err
}

func deleteCloudAccount(id int64) error {
	db, err := open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`DELETE FROM cloud_account WHERE id=?`, id)
	return err
}
