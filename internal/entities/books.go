package entities

import "time"

type BookEntity struct {
	Id        *int
	Title     string
	CreatedAt *time.Time
	UpdatedAt *time.Time
	Published *time.Time
}
