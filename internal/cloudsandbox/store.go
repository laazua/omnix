package cloudsandbox

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Instance struct {
	ID         int64  `json:"id"`
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
	Name       string `json:"name"`
	Spec       string `json:"spec"`
	PublicIP   string `json:"public_ip"`
	PrivateIP  string `json:"private_ip"`
	Region     string `json:"region"`
	Status     string `json:"status"`
}

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS instance (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		provider TEXT NOT NULL,
		external_id TEXT NOT NULL,
		name TEXT NOT NULL DEFAULT '',
		spec TEXT NOT NULL DEFAULT '',
		public_ip TEXT NOT NULL DEFAULT '',
		private_ip TEXT NOT NULL DEFAULT '',
		region TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'running',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		UNIQUE(provider, external_id)
	)`); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) List(provider, region string) ([]Instance, error) {
	q := `SELECT id,provider,external_id,name,spec,public_ip,private_ip,region,status FROM instance WHERE 1=1`
	var args []any
	if strings.TrimSpace(provider) != "" {
		q += ` AND provider=?`
		args = append(args, provider)
	}
	if strings.TrimSpace(region) != "" {
		q += ` AND region=?`
		args = append(args, region)
	}
	q += ` ORDER BY id DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Instance
	for rows.Next() {
		var it Instance
		if err := rows.Scan(&it.ID, &it.Provider, &it.ExternalID, &it.Name, &it.Spec, &it.PublicIP, &it.PrivateIP, &it.Region, &it.Status); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) Create(it Instance) (int64, error) {
	if err := validate(it); err != nil {
		return 0, err
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.db.Exec(`INSERT INTO instance(provider,external_id,name,spec,public_ip,private_ip,region,status,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?)`, it.Provider, it.ExternalID, it.Name, it.Spec, it.PublicIP, it.PrivateIP, it.Region, it.Status, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) Update(id int64, it Instance) error {
	if err := validate(it); err != nil {
		return err
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.db.Exec(`UPDATE instance SET provider=?,external_id=?,name=?,spec=?,public_ip=?,private_ip=?,region=?,status=?,updated_at=? WHERE id=?`,
		it.Provider, it.ExternalID, it.Name, it.Spec, it.PublicIP, it.PrivateIP, it.Region, it.Status, now, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("实例不存在")
	}
	return nil
}

func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM instance WHERE id=?`, id)
	return err
}

func validate(it Instance) error {
	switch it.Provider {
	case "aliyun", "tencent", "aws":
	default:
		return fmt.Errorf("provider 无效")
	}
	if strings.TrimSpace(it.ExternalID) == "" {
		return fmt.Errorf("external_id 必填")
	}
	if strings.TrimSpace(it.Region) == "" {
		return fmt.Errorf("region 必填")
	}
	if strings.TrimSpace(it.Name) == "" {
		return fmt.Errorf("name 必填")
	}
	if strings.TrimSpace(it.Status) == "" {
		return fmt.Errorf("status 必填")
	}
	return nil
}

func EnvOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}
