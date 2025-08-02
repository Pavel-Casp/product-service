package repository

import (
	"context"

	"github.com/Pavel-Casp/product-service/internal/domain"
	"github.com/jackc/pgx/v5"
)

type ProductRepo struct {
	db *pgx.Conn
}

func NewProductRepo(db *pgx.Conn) *ProductRepo {
	return &ProductRepo{db: db}
}

func (r *ProductRepo) Create(ctx context.Context, product domain.Product) error {
	_, err := r.db.Exec(ctx, "INSERT INTO products (name, category_id, price) VALUES ($1, $2, $3)",
		product.Name, product.CategoryID, product.Price)
	return err
}
