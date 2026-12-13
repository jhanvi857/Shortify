package model

import "time"

type URL struct {
	ID        string
	ShortCode string
	LongURL   string
	Custom    string
	UserID    *int
	CreatedAt time.Time
	ExpiresAt *time.Time
}
