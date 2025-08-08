// Package http настраивает маршрутизацию
package http

import (
	"github.com/Pavel-Casp/product-service/internal/delivery/handler"
	"github.com/Pavel-Casp/product-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

// Handler aggregates all HTTP handlers.
type Handler struct {
	productHandler  *handler.ProductHandler
	categoryHandler *handler.CategoryHandler
}

// NewHandler creates a new Handler instance.
func NewHandler(
	productUsecase usecase.ProductUsecase,
	categoryUsecase usecase.CategoryUsecase,
) *Handler {
	return &Handler{
		productHandler:  handler.NewProductHandler(productUsecase),
		categoryHandler: handler.NewCategoryHandler(categoryUsecase),
	}
}

// SetupRoutes configures all application routes.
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
			categories.GET("/:id", h.categoryHandler.GetByID)
		}
	}
}
