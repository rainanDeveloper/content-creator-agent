package db

import "time"

type Company struct {
	ID          int64
	Name        string
	Description string
	Industry    string
	Tone        string
	Audience    string
	Website     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Channel struct {
	ID        int64
	CompanyID int64
	Platform  string
	Handle    string
	URL       string
	Notes     string
	CreatedAt time.Time
}

type Session struct {
	ID         int64
	CompanyID  int64
	Topic      string
	Goal       string
	Transcript string
	Output     string
	CreatedAt  time.Time
}

type Asset struct {
	ID          int64
	Filename    string
	Path        string
	Type        string
	Description string
	CreatedAt   time.Time
}
