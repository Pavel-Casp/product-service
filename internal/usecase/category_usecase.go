package usecase

import (
	"github.com/Pavel-Casp/product-service/internal/domain"
	"github.com/Pavel-Casp/product-service/internal/repository"
)

type CategoryUsecase interface {
	CreateCategory(category domain.Category) (int, error)
	GetCategory(id int) (domain.Category, error)
}

type categoryUsecase struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryUsecase(repo repository.CategoryRepository) CategoryUsecase {
	return &categoryUsecase{categoryRepo: repo}
}

func (uc *categoryUsecase) CreateCategory(category domain.Category) (int, error) {
	return uc.categoryRepo.Create(category)
}

func (uc *categoryUsecase) GetCategory(id int) (domain.Category, error) {
	return uc.categoryRepo.GetByID(id)
}
