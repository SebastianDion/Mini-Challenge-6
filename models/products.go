package models

import "time"

type Products struct {
	ID         int
	Name       string
	CreatedAt time.Time
	UpdatedAt time.Time
}
