package model

import "time"

type URL struct {
	ID        string
	Short     string
	Original  string
	Custom    string
	CreatedAt time.Time
}
