// Package domain содержит доменные модели и интерфейсы
package domain

// Product represents a product in the system.
type Product struct {
	ID         int     `json:"id"`
	Name       string  `json:"name" validate:"required"`
	CategoryID int     `json:"category_id" validate:"required"`
	Price      float64 `json:"price" validate:"required,gt=0"`
}
