// Package usecase содержит бизнес-логику приложения
package usecase

import (
	"github.com/Pavel-Casp/product-service/internal/domain"
	"github.com/Pavel-Casp/product-service/internal/repository"
)

// ProductUsecase defines the business logic operations for products.
type ProductUsecase interface {
	CreateProduct(product domain.Product) (int, error)
	GetProduct(id int) (domain.Product, error)
}

type productUsecase struct {
	productRepo repository.ProductRepository
}

// NewProductUsecase creates a new product usecase instance.
func NewProductUsecase(repo repository.ProductRepository) ProductUsecase {
	return &productUsecase{productRepo: repo}
}

func (uc *productUsecase) CreateProduct(product domain.Product) (int, error) {
	return uc.productRepo.Create(product)
}

func (uc *productUsecase) GetProduct(id int) (domain.Product, error) {
	return uc.productRepo.GetByID(id)
}
