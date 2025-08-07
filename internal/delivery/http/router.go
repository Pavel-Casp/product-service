package http

import (
	"github.com/Pavel-Casp/product-service/internal/delivery/handler"
	"github.com/Pavel-Casp/product-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	productHandler  *handler.ProductHandler
	categoryHandler *handler.CategoryHandler
}

func NewHandler(
	productUsecase usecase.ProductUsecase,
	categoryUsecase usecase.CategoryUsecase,
) *Handler {
	return &Handler{
		productHandler:  handler.NewProductHandler(productUsecase),
		categoryHandler: handler.NewCategoryHandler(categoryUsecase),
	}
}

func (h *Handler) SetupRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		products := api.Group("/products")
		{
			products.POST("", h.productHandler.Create)
			products.GET("/:id", h.productHandler.GetByID)
		}

		categories := api.Group("/categories")
		{
			categories.POST("", h.categoryHandler.Create)

		}
	}
}
