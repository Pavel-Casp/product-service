// Package handler содержит HTTP-обработчики
package handler

import (
	"net/http"
	"strconv"

	"github.com/Pavel-Casp/product-service/internal/domain"
	"github.com/Pavel-Casp/product-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

// ProductHandler handles HTTP requests for products.
type ProductHandler struct {
	uc usecase.ProductUsecase
}

// NewProductHandler creates a new ProductHandler instance.
func NewProductHandler(uc usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{uc: uc}
}

// Create handles product creation requests.
func (h *ProductHandler) Create(c *gin.Context) {
	var product domain.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := h.uc.CreateProduct(product)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// GetByID handles product retrieval requests by ID.
func (h *ProductHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	product, err := h.uc.GetProduct(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}
