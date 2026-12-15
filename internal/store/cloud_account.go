package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"omnix/internal/domain"
	"os"
	"strings"
)

func MigrateCloudAccount(db *sql.DB) error {
	if IsPostgres() {
		_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS cloud_account (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  provider TEXT NOT NULL,
  access_key_id TEXT NOT NULL DEFAULT '',
  secret_ciphertext TEXT NOT NULL DEFAULT '',
  secret_nonce TEXT NOT NULL DEFAULT '',
  regions TEXT NOT NULL DEFAULT '[]',
  endpoint TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`)
		if err != nil {
			return err
		}
		_, err = db.Exec(`ALTER TABLE cloud_account ADD COLUMN IF NOT EXISTS endpoint TEXT NOT NULL DEFAULT ''`)
		return err
	}
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS cloud_account (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  provider TEXT NOT NULL,
  access_key_id TEXT NOT NULL DEFAULT '',
  secret_ciphertext TEXT NOT NULL DEFAULT '',
  secret_nonce TEXT NOT NULL DEFAULT '',
  regions TEXT NOT NULL DEFAULT '[]',
  endpoint TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`ALTER TABLE cloud_account ADD COLUMN endpoint TEXT NOT NULL DEFAULT ''`)
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
		return err
	}
	return nil
}

func isPlaceholderEncryptionKey(v string) bool {
	v = strings.TrimSpace(strings.ToLower(v))
	if v == "" {
		return true
	}
	// 与 .env.example/默认示例一致的占位值。
	placeholders := []string{"change-me", "change-me-encryption-key", "default", "changeme"}
	for _, p := range placeholders {
		if v == p || strings.Contains(v, p) {
			return true
		}
	}
	return false
}

func parseEncryptionKeyMaterial(v string) ([]byte, error) {
	v = strings.TrimSpace(v)
	if isPlaceholderEncryptionKey(v) {
		return nil, fmt.Errorf("未配置安全的 OMNIX_ENCRYPTION_KEY")
	}
	// 推荐：32字节 base64 或 hex。
	if b, err := base64.StdEncoding.DecodeString(v); err == nil && len(b) == 32 {
		return b, nil
	}
	if b, err := base64.RawStdEncoding.DecodeString(v); err == nil && len(b) == 32 {
		return b, nil
	}
	if b, err := hex.DecodeString(v); err == nil && len(b) == 32 {
		return b, nil
	}
	// 兼容旧模式：SHA256 派生（非推荐，但不破坏存量）。
	sum := sha256.Sum256([]byte(v))
	return sum[:], nil
}

func CloudEncKey() ([]byte, error) {
	return parseEncryptionKeyMaterial(os.Getenv("OMNIX_ENCRYPTION_KEY"))
}

// ValidateEncryptionKey checks primary encryption key configuration.
func ValidateEncryptionKey() error {
	_, err := CloudEncKey()
	return err
}

func encryptionKeysForDecrypt() ([][]byte, error) {
	primary, err := parseEncryptionKeyMaterial(os.Getenv("OMNIX_ENCRYPTION_KEY"))
	if err != nil {
		return nil, err
	}
	keys := [][]byte{primary}
	if old := strings.TrimSpace(os.Getenv("OMNIX_ENCRYPTION_KEY_OLD")); old != "" {
		k, err := parseEncryptionKeyMaterial(old)
		if err != nil {
			return nil, fmt.Errorf("OMNIX_ENCRYPTION_KEY_OLD 无效: %w", err)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func EncryptSecret(plain string) (ciphertext, nonce string, err error) {
	key, err := CloudEncKey()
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

func DecryptSecret(ciphertext, nonce string) (string, error) {
	if ciphertext == "" || nonce == "" {
		return "", nil
	}
	keys, err := encryptionKeysForDecrypt()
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
	var lastErr error
	for _, key := range keys {
		block, err := aes.NewCipher(key)
		if err != nil {
			lastErr = err
			continue
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			lastErr = err
			continue
		}
		p, err := gcm.Open(nil, n, c, nil)
		if err == nil {
			return string(p), nil
		}
		lastErr = err
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("解密失败")
}

func MaskAccessKey(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	if len(id) <= 8 {
		return "****"
	}
	return "****" + id[len(id)-4:]
}

func NormalizeRegions(in []string) []string {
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

func ParseRegionsJSON(s string) []string {
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return []string{}
	}
	return NormalizeRegions(out)
}

func MarshalRegions(regions []string) string {
	b, _ := json.Marshal(NormalizeRegions(regions))
	return string(b)
}

func ValidateCloudAccount(name, provider, accessKeyID, endpoint string, regions []string) []string {
	var msgs []string
	if strings.TrimSpace(name) == "" {
		msgs = append(msgs, "缺少必填字段: name")
	}
	if !domain.Contains(domain.CloudProviders, provider) {
		msgs = append(msgs, "provider 无效: "+provider)
	}
	if strings.TrimSpace(accessKeyID) == "" {
		msgs = append(msgs, "缺少必填字段: access_key_id")
	}
	if len(NormalizeRegions(regions)) == 0 {
		msgs = append(msgs, "缺少必填字段: regions")
	}
	endpoint = strings.TrimSpace(endpoint)
	if err := ValidateCloudEndpoint(endpoint); err != nil {
		msgs = append(msgs, err.Error())
	}
	return msgs
}

func CreateCloudAccount(name, provider, accessKeyID, secret, endpoint string, regions []string, enabled bool) (int64, error) {
	name = strings.TrimSpace(name)
	provider = strings.TrimSpace(provider)
	accessKeyID = strings.TrimSpace(accessKeyID)
	endpoint = strings.TrimSpace(endpoint)
	regions = NormalizeRegions(regions)
	if msgs := ValidateCloudAccount(name, provider, accessKeyID, endpoint, regions); len(msgs) > 0 {
		return 0, &domain.ValidationError{Messages: msgs}
	}
	if strings.TrimSpace(secret) == "" {
		return 0, &domain.ValidationError{Messages: []string{"缺少必填字段: secret"}}
	}
	ct, nonce, err := EncryptSecret(secret)
	if err != nil {
		return 0, err
	}
	db, err := Open()
	if err != nil {
		return 0, err
	}
	en := 0
	if enabled {
		en = 1
	}
	res, err := db.Exec(`INSERT INTO cloud_account (name, provider, access_key_id, secret_ciphertext, secret_nonce, regions, endpoint, enabled, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, name, provider, accessKeyID, ct, nonce, MarshalRegions(regions), endpoint, en, domain.Now(), domain.Now())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, domain.NewValidationError("名称已存在: " + name)
		}
		return 0, err
	}
	return res.LastInsertId()
}

func ListCloudAccounts() ([]domain.CloudAccount, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, name, provider, access_key_id, secret_ciphertext, regions, endpoint, enabled, created_at, updated_at FROM cloud_account ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.CloudAccount
	for rows.Next() {
		var a domain.CloudAccount
		var ct, regions string
		var enabled int
		if err := rows.Scan(&a.ID, &a.Name, &a.Provider, &a.AccessKeyID, &ct, &regions, &a.Endpoint, &enabled, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		a.HasSecret = ct != ""
		a.SecretMask = MaskAccessKey(a.AccessKeyID)
		a.Regions = ParseRegionsJSON(regions)
		a.Enabled = enabled == 1
		out = append(out, a)
	}
	return out, rows.Err()
}

func GetCloudAccount(id int64) (*domain.CloudAccount, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var a domain.CloudAccount
	var ct, regions string
	var enabled int
	err = db.QueryRow(`SELECT id, name, provider, access_key_id, secret_ciphertext, regions, endpoint, enabled, created_at, updated_at FROM cloud_account WHERE id=$1`, id).
		Scan(&a.ID, &a.Name, &a.Provider, &a.AccessKeyID, &ct, &regions, &a.Endpoint, &enabled, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.HasSecret = ct != ""
	a.SecretMask = MaskAccessKey(a.AccessKeyID)
	a.Regions = ParseRegionsJSON(regions)
	a.Enabled = enabled == 1
	return &a, nil
}

func GetCloudAccountSecret(id int64) (string, error) {
	db, err := Open()
	if err != nil {
		return "", err
	}
	var ct, nonce string
	err = db.QueryRow(`SELECT secret_ciphertext, secret_nonce FROM cloud_account WHERE id=$1`, id).Scan(&ct, &nonce)
	if err != nil {
		return "", err
	}
	return DecryptSecret(ct, nonce)
}

func UpdateCloudAccount(id int64, name, provider, accessKeyID, secret, endpoint string, regions []string, enabled bool) (*domain.CloudAccount, error) {
	name = strings.TrimSpace(name)
	provider = strings.TrimSpace(provider)
	accessKeyID = strings.TrimSpace(accessKeyID)
	endpoint = strings.TrimSpace(endpoint)
	regions = NormalizeRegions(regions)
	if msgs := ValidateCloudAccount(name, provider, accessKeyID, endpoint, regions); len(msgs) > 0 {
		return nil, &domain.ValidationError{Messages: msgs}
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	en := 0
	if enabled {
		en = 1
	}
	if strings.TrimSpace(secret) != "" {
		ct, nonce, err := EncryptSecret(secret)
		if err != nil {
			return nil, err
		}
		_, err = db.Exec(`UPDATE cloud_account SET name=$1, provider=$2, access_key_id=$3, secret_ciphertext=$4, secret_nonce=$5, regions=$6, endpoint=$7, enabled=$8, updated_at=$9 WHERE id=$10`,
			name, provider, accessKeyID, ct, nonce, MarshalRegions(regions), endpoint, en, domain.Now(), id)
		if err != nil {
			return nil, MapCloudAccountWriteErr(err, name)
		}
	} else {
		_, err = db.Exec(`UPDATE cloud_account SET name=$1, provider=$2, access_key_id=$3, regions=$4, endpoint=$5, enabled=$6, updated_at=$7 WHERE id=$8`,
			name, provider, accessKeyID, MarshalRegions(regions), endpoint, en, domain.Now(), id)
		if err != nil {
			return nil, MapCloudAccountWriteErr(err, name)
		}
	}
	return GetCloudAccount(id)
}

func MapCloudAccountWriteErr(err error, name string) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return domain.NewValidationError("名称已存在: " + name)
	}
	return err
}

func DeleteCloudAccount(id int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	_, err = db.Exec(`DELETE FROM cloud_account WHERE id=$1`, id)
	return err
}
