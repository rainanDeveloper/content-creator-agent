package profile

import (
	"database/sql"
	"fmt"

	"github.com/rainanmj/content-creator-agent/internal/db"
)

func GetCompany(sqldb *sql.DB) (*db.Company, error) {
	row := sqldb.QueryRow(
		`SELECT id, name, COALESCE(description,''), COALESCE(industry,''), COALESCE(tone,''), COALESCE(audience,''), COALESCE(website,''), created_at, updated_at
		 FROM companies ORDER BY id LIMIT 1`,
	)
	var c db.Company
	err := row.Scan(&c.ID, &c.Name, &c.Description, &c.Industry, &c.Tone, &c.Audience, &c.Website, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func SaveCompany(sqldb *sql.DB, c *db.Company) error {
	if c.ID == 0 {
		res, err := sqldb.Exec(
			`INSERT INTO companies (name, description, industry, tone, audience, website) VALUES (?, ?, ?, ?, ?, ?)`,
			c.Name, c.Description, c.Industry, c.Tone, c.Audience, c.Website,
		)
		if err != nil {
			return err
		}
		c.ID, _ = res.LastInsertId()
		return nil
	}
	_, err := sqldb.Exec(
		`UPDATE companies SET name=?, description=?, industry=?, tone=?, audience=?, website=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		c.Name, c.Description, c.Industry, c.Tone, c.Audience, c.Website, c.ID,
	)
	return err
}

func ListChannels(sqldb *sql.DB, companyID int64) ([]db.Channel, error) {
	rows, err := sqldb.Query(
		`SELECT id, company_id, platform, COALESCE(handle,''), COALESCE(url,''), COALESCE(notes,''), created_at
		 FROM channels WHERE company_id=? ORDER BY platform`,
		companyID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var channels []db.Channel
	for rows.Next() {
		var ch db.Channel
		if err := rows.Scan(&ch.ID, &ch.CompanyID, &ch.Platform, &ch.Handle, &ch.URL, &ch.Notes, &ch.CreatedAt); err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func AddChannel(sqldb *sql.DB, ch *db.Channel) error {
	res, err := sqldb.Exec(
		`INSERT INTO channels (company_id, platform, handle, url, notes) VALUES (?, ?, ?, ?, ?)`,
		ch.CompanyID, ch.Platform, ch.Handle, ch.URL, ch.Notes,
	)
	if err != nil {
		return err
	}
	ch.ID, _ = res.LastInsertId()
	return nil
}

func RemoveChannel(sqldb *sql.DB, channelID int64) error {
	_, err := sqldb.Exec(`DELETE FROM channels WHERE id=?`, channelID)
	return err
}

func Summary(sqldb *sql.DB) (string, error) {
	company, err := GetCompany(sqldb)
	if err != nil {
		return "", err
	}
	if company == nil {
		return "No company profile found. Run 'content-creator init' to set up.", nil
	}
	channels, err := ListChannels(sqldb, company.ID)
	if err != nil {
		return "", err
	}
	s := fmt.Sprintf("Company: %s\nIndustry: %s\nTone: %s\nAudience: %s\n",
		company.Name, company.Industry, company.Tone, company.Audience)
	if len(channels) > 0 {
		s += "Channels:\n"
		for _, ch := range channels {
			s += fmt.Sprintf("  - %s: %s (%s)\n", ch.Platform, ch.Handle, ch.URL)
		}
	}
	return s, nil
}
