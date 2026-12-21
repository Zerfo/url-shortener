package model

import "time"

type Link struct {
	ID        int64
	LongURL   string
	ShortCode string
	CreatedAt time.Time
}
