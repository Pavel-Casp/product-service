// Package domain содержит доменные модели и интерфейсы
package domain

// Category represents a product category in the system.
type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name" validate:"required"`
}
