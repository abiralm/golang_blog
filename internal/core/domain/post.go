package domain

import "time"

type Post struct {
	ID        int64
	Title     string
	Content   string
	CreatedAt time.Time
}