package store

import (
	"omnix/internal/domain"
)

func ListResourcesExpiringOn(date string) ([]domain.Resource, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ResourceSelect+" WHERE released_at='' AND expires_on=$1 ORDER BY department, name, id", date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Resource
	for rows.Next() {
		r, err := ScanResource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func HasNotificationSent(day, kind string) (bool, error) {
	db, err := Open()
	if err != nil {
		return false, err
	}
	var n int
	err = db.QueryRow(`SELECT COUNT(1) FROM notification_sent WHERE day=$1 AND kind=$2`, day, kind).Scan(&n)
	return n > 0, err
}

func MarkNotificationSent(day, kind string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO notification_sent(day, kind, sent_at) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, day, kind, domain.Now())
	return err
}
