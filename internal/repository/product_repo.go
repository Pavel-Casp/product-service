// Package repository реализует слой доступа к данным
package repository

import (
	"github.com/Pavel-Casp/product-service/internal/domain"
	"github.com/jmoiron/sqlx"
)

// ProductRepository defines the interface for product data operations.
type ProductRepository interface {
	Create(product domain.Product) (int, error)
	GetByID(id int) (domain.Product, error)
}

type productRepo struct {
	db *sqlx.DB
}

// NewProductRepository creates a new product repository instance.
func NewProductRepository(db *sqlx.DB) ProductRepository {
	return &productRepo{db: db}
}

func (r *productRepo) Create(product domain.Product) (int, error) {
	var id int
	err := r.db.QueryRow(
		`INSERT INTO products (name, category_id, price) 
         VALUES ($1, $2, $3) RETURNING id`,
		product.Name, product.CategoryID, product.Price,
	).Scan(&id)

	return id, err
}

func (r *productRepo) GetByID(id int) (domain.Product, error) {
	var product domain.Product
	err := r.db.Get(&product, "SELECT * FROM products WHERE id = $1", id)
	return product, err
}
