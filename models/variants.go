package models

import "time"

type Variants struct {
	ID          int
	VariantName string
	Quantity    int
	ProductId   int
	Product Products
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
