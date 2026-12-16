package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"omnix/internal/domain"
)

type ReleaseSignRequest struct {
	ID           int64    `json:"id"`
	RequestID    string   `json:"request_id"`
	TaskID       int64    `json:"task_id"`
	TaskRunID    int64    `json:"task_run_id"`
	CredentialID int64    `json:"credential_id"`
	Mode         string   `json:"mode"`
	PublicKey    string   `json:"public_key"`
	Principals   []string `json:"principals"`
	TTLSeconds   int      `json:"ttl_seconds"`
	Status       string   `json:"status"`
	CertPEM      string   `json:"certificate,omitempty"`
	CertMeta     string   `json:"cert_meta_json,omitempty"`
	ErrorText    string   `json:"error,omitempty"`
	RequestedBy  string   `json:"requested_by,omitempty"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
	ExpiresAt    string   `json:"expires_at"`
}

var ErrSignRequestConflict = errors.New("sign request state conflict")

func CreateReleaseSignRequest(req ReleaseSignRequest) error {
	req.RequestID = strings.TrimSpace(req.RequestID)
	if req.RequestID == "" {
		return errors.New("request_id required")
	}
	if req.Status == "" {
		req.Status = "pending"
	}
	principals, _ := jsonMarshal(req.Principals)
	if strings.TrimSpace(principals) == "" {
		principals = "[]"
	}
	meta := strings.TrimSpace(req.CertMeta)
	if meta == "" {
		meta = "{}"
	}
	db, err := Open()
	if err != nil {
		return err
	}
	now := domain.Now()
	expires := req.ExpiresAt
	if strings.TrimSpace(expires) == "" {
		expires = time.Now().UTC().Add(60 * time.Second).Format(time.RFC3339)
	}
	_, err = db.Exec(`INSERT INTO release_sign_request(request_id,task_id,task_run_id,credential_id,mode,public_key,principals_json,ttl_seconds,status,cert_pem,cert_meta_json,error_text,requested_by,created_at,updated_at,expires_at)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
		req.RequestID, req.TaskID, req.TaskRunID, req.CredentialID, req.Mode, req.PublicKey, principals, req.TTLSeconds, req.Status, req.CertPEM, meta, req.ErrorText, req.RequestedBy, now, now, expires)
	return err
}

func jsonMarshal(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func scanSignRequest(scanner interface{ Scan(dest ...any) error }) (ReleaseSignRequest, error) {
	var r ReleaseSignRequest
	var principals string
	if err := scanner.Scan(&r.ID, &r.RequestID, &r.TaskID, &r.TaskRunID, &r.CredentialID, &r.Mode, &r.PublicKey, &principals, &r.TTLSeconds, &r.Status, &r.CertPEM, &r.CertMeta, &r.ErrorText, &r.RequestedBy, &r.CreatedAt, &r.UpdatedAt, &r.ExpiresAt); err != nil {
		return r, err
	}
	_ = json.Unmarshal([]byte(principals), &r.Principals)
	if r.Principals == nil {
		r.Principals = []string{}
	}
	return r, nil
}

const signRequestCols = `id,request_id,task_id,task_run_id,credential_id,mode,public_key,principals_json,ttl_seconds,status,cert_pem,cert_meta_json,error_text,requested_by,created_at,updated_at,expires_at`

func GetReleaseSignRequest(requestID string) (*ReleaseSignRequest, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	row := db.QueryRow(`SELECT `+signRequestCols+` FROM release_sign_request WHERE request_id=$1`, requestID)
	r, err := scanSignRequest(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func PullPendingReleaseSignRequests(limit int) ([]ReleaseSignRequest, error) {
	if limit <= 0 {
		limit = 10
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	rows, err := db.Query(`SELECT `+signRequestCols+` FROM release_sign_request WHERE status='pending' AND (expires_at='' OR expires_at > $1) ORDER BY id ASC LIMIT $2`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReleaseSignRequest
	for rows.Next() {
		r, err := scanSignRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func SubmitReleaseSignResult(requestID, status, certPEM, certMeta, errText string) (*ReleaseSignRequest, error) {
	requestID = strings.TrimSpace(requestID)
	status = strings.TrimSpace(status)
	if requestID == "" {
		return nil, errors.New("request_id required")
	}
	if status != "signed" && status != "denied" && status != "error" {
		return nil, errors.New("invalid status")
	}
	if strings.TrimSpace(certMeta) == "" {
		certMeta = "{}"
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	now := domain.Now()
	res, err := db.Exec(`UPDATE release_sign_request SET status=$1, cert_pem=$2, cert_meta_json=$3, error_text=$4, updated_at=$5 WHERE request_id=$6 AND status='pending'`,
		status, certPEM, certMeta, errText, now, requestID)
	if err != nil {
		return nil, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		// idempotent: return existing if already terminal
		existing, gerr := GetReleaseSignRequest(requestID)
		if gerr != nil {
			return nil, gerr
		}
		if existing == nil {
			return nil, sql.ErrNoRows
		}
		return existing, nil
	}
	return GetReleaseSignRequest(requestID)
}

func ExpireReleaseSignRequest(requestID string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	now := domain.Now()
	_, err = db.Exec(`UPDATE release_sign_request SET status='expired', updated_at=$1 WHERE request_id=$2 AND status='pending'`, now, requestID)
	return err
}

type ReleaseSignRequestFilter struct {
	Status string
	TaskID int64
	Limit  int
}

func ListReleaseSignRequests(filter ReleaseSignRequestFilter) ([]ReleaseSignRequest, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	where := []string{"1=1"}
	args := []any{}
	add := func(cond, val string) {
		args = append(args, val)
		where = append(where, cond+"$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(filter.Status); v != "" {
		add("status=", v)
	}
	if filter.TaskID > 0 {
		args = append(args, filter.TaskID)
		where = append(where, "task_id=$"+itoa(len(args)))
	}
	args = append(args, limit)
	q := `SELECT ` + signRequestCols + ` FROM release_sign_request WHERE ` + strings.Join(where, " AND ") + ` ORDER BY id DESC LIMIT $` + itoa(len(args))
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReleaseSignRequest{}
	for rows.Next() {
		r, err := scanSignRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
