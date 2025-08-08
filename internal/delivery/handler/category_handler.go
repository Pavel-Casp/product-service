// Package handler содержит HTTP-обработчики
package handler

import (
	"net/http"
	"strconv"

	"github.com/Pavel-Casp/product-service/internal/domain"
	"github.com/Pavel-Casp/product-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

// CategoryHandler handles HTTP requests for categories.
type CategoryHandler struct {
	uc usecase.CategoryUsecase
}

// NewCategoryHandler creates a new CategoryHandler instance.
func NewCategoryHandler(uc usecase.CategoryUsecase) *CategoryHandler {
	return &CategoryHandler{uc: uc}
}

// Create handles category creation requests.
func (h *CategoryHandler) Create(c *gin.Context) {
	var category domain.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := h.uc.CreateCategory(category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// GetByID handles category retrieval requests by ID.
func (h *CategoryHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	category, err := h.uc.GetCategory(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
		return
	}

	c.JSON(http.StatusOK, category)
}
