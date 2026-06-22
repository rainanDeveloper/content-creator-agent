package agent

import (
	"database/sql"

	"github.com/rainanmj/content-creator-agent/internal/db"
)

func SaveSession(sqldb *sql.DB, companyID int64, topic, goal, transcript, output string) error {
	_, err := sqldb.Exec(
		`INSERT INTO sessions (company_id, topic, goal, transcript, output) VALUES (?, ?, ?, ?, ?)`,
		companyID, topic, goal, transcript, output,
	)
	return err
}

func ListSessions(sqldb *sql.DB, companyID int64) ([]db.Session, error) {
	rows, err := sqldb.Query(
		`SELECT id, company_id, COALESCE(topic,''), COALESCE(goal,''), COALESCE(transcript,''), COALESCE(output,''), created_at
		 FROM sessions WHERE company_id=? ORDER BY created_at DESC LIMIT 20`,
		companyID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sessions []db.Session
	for rows.Next() {
		var s db.Session
		if err := rows.Scan(&s.ID, &s.CompanyID, &s.Topic, &s.Goal, &s.Transcript, &s.Output, &s.CreatedAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}
