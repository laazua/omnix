package store

import (
	"database/sql"
	"time"
)

type ReleaseSSHCATrustStatus struct {
	ResourceID   int64  `json:"resource_id"`
	ResourceName string `json:"resource_name"`
	Host         string `json:"host"`
	Status       string `json:"status"`
	Message      string `json:"message"`
	UpdatedBy    string `json:"updated_by"`
	UpdatedAt    string `json:"updated_at"`
}

func UpsertReleaseSSHCATrustStatus(resourceID int64, name, host, status, message, updatedBy string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	_, err = db.Exec(`INSERT INTO release_ssh_ca_trust_status (resource_id, resource_name, host, status, message, updated_by, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT(resource_id) DO UPDATE SET resource_name=excluded.resource_name, host=excluded.host, status=excluded.status, message=excluded.message, updated_by=excluded.updated_by, updated_at=excluded.updated_at`,
		resourceID, name, host, status, message, updatedBy, now)
	return err
}

func ListReleaseSSHCATrustStatuses() ([]ReleaseSSHCATrustStatus, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT resource_id, resource_name, host, status, message, updated_by, updated_at FROM release_ssh_ca_trust_status ORDER BY resource_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReleaseSSHCATrustStatus{}
	for rows.Next() {
		var it ReleaseSSHCATrustStatus
		var updatedBy, updatedAt sql.NullString
		if err := rows.Scan(&it.ResourceID, &it.ResourceName, &it.Host, &it.Status, &it.Message, &updatedBy, &updatedAt); err != nil {
			return nil, err
		}
		it.UpdatedBy = updatedBy.String
		it.UpdatedAt = updatedAt.String
		out = append(out, it)
	}
	return out, rows.Err()
}
