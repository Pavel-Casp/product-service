package main

import (
	"github.com/Pavel-Casp/product-service/configs"
	"github.com/Pavel-Casp/product-service/internal/delivery/http"
	"github.com/Pavel-Casp/product-service/internal/repository"
	"github.com/Pavel-Casp/product-service/internal/usecase"
	"github.com/Pavel-Casp/product-service/pkg/database"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := configs.Load()

	// Инициализация БД
	db, err := database.NewPostgresConnection(cfg.DB)
	if err != nil {
		panic(err)
	}

	// Инициализация слоёв
	productRepo := repository.NewProductRepository(db)
	productUsecase := usecase.NewProductUsecase(productRepo)
	productHandler := http.NewProductHandler(productUsecase)

	// Настройка HTTP-сервера
	r := gin.Default()

	// Роуты
	r.POST("/products", productHandler.Create)
	r.GET("/products/:id", productHandler.GetByID)

	// Запуск сервера
	r.Run(":" + cfg.Server.Port)
}
