package model

import "time"

type URL struct {
	ID        string
	Short     string
	Original  string
	custom    string
	timestamp time.Time
}
