package repository

import (
	"github.com/Pavel-Casp/product-service/internal/domain"
	"github.com/jmoiron/sqlx"
)

type CategoryRepository interface {
	Create(category domain.Category) (int, error)
	GetByID(id int) (domain.Category, error)
}

type categoryRepo struct {
	db *sqlx.DB
}

func NewCategoryRepository(db *sqlx.DB) CategoryRepository {
	return &categoryRepo{db: db}
}

func (r *categoryRepo) Create(category domain.Category) (int, error) {
	var id int
	err := r.db.QueryRow(
		`INSERT INTO categories (name) VALUES ($1) RETURNING id`,
		category.Name,
	).Scan(&id)
	return id, err
}

func (r *categoryRepo) GetByID(id int) (domain.Category, error) {
	var category domain.Category
	err := r.db.Get(&category, "SELECT * FROM categories WHERE id = $1", id)
	return category, err
}
