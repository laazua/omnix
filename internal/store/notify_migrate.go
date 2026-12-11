package store

import "database/sql"

func MigrateNotificationSent(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS notification_sent (
		day TEXT NOT NULL,
		kind TEXT NOT NULL,
		sent_at TEXT NOT NULL,
		PRIMARY KEY(day, kind)
	);`)
	return err
}
