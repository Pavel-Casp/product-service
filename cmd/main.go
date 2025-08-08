// Package main является точкой входа в приложение
package main

import (
	"log"
	"os"

	"github.com/Pavel-Casp/product-service/configs"
	"github.com/Pavel-Casp/product-service/internal/delivery/http"
	"github.com/Pavel-Casp/product-service/internal/repository"
	"github.com/Pavel-Casp/product-service/internal/usecase"
	"github.com/Pavel-Casp/product-service/pkg/database"
	"github.com/gin-gonic/gin"
	"github.com/pressly/goose/v3"
)

func run() int {
	cfg := configs.Load()

	db, err := database.NewPostgresConnection(cfg.DB)
	if err != nil {
		log.Printf("failed to connect to database: %v", err)
		return 1
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close database connection: %v", err)
		}
	}()

	if err := goose.SetDialect("postgres"); err != nil {
		log.Printf("failed to set goose dialect: %v", err)
		return 1
	}

	if err := goose.Up(db.DB, "./migrations"); err != nil {
		log.Printf("failed to run migrations: %v", err)
		return 1
	}

	productRepo := repository.NewProductRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	productUsecase := usecase.NewProductUsecase(productRepo)
	categoryUsecase := usecase.NewCategoryUsecase(categoryRepo)

	router := gin.Default()
	httpHandler := http.NewHandler(productUsecase, categoryUsecase)
	httpHandler.SetupRoutes(router)

	log.Printf("Server started on :%s", cfg.Server.Port)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Printf("failed to start server: %v", err)
		return 1
	}

	return 0
}

func main() {
	os.Exit(run())
}
