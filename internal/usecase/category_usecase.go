// Package usecase содержит бизнес-логику приложения
package usecase

import (
	"github.com/Pavel-Casp/product-service/internal/domain"
	"github.com/Pavel-Casp/product-service/internal/repository"
)

// CategoryUsecase defines the business logic operations for categories.
type CategoryUsecase interface {
	CreateCategory(category domain.Category) (int, error)
	GetCategory(id int) (domain.Category, error)
}

type categoryUsecase struct {
	categoryRepo repository.CategoryRepository
}

// NewCategoryUsecase creates a new category usecase instance.
func NewCategoryUsecase(repo repository.CategoryRepository) CategoryUsecase {
	return &categoryUsecase{categoryRepo: repo}
}

func (uc *categoryUsecase) CreateCategory(category domain.Category) (int, error) {
	return uc.categoryRepo.Create(category)
}

func (uc *categoryUsecase) GetCategory(id int) (domain.Category, error) {
	return uc.categoryRepo.GetByID(id)
}
