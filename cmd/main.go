package main

import (
	"log"

	"github.com/Pavel-Casp/product-service/configs"
	"github.com/Pavel-Casp/product-service/internal/delivery/http"
	"github.com/Pavel-Casp/product-service/internal/repository"
	"github.com/Pavel-Casp/product-service/internal/usecase"
	"github.com/Pavel-Casp/product-service/pkg/database"
	"github.com/gin-gonic/gin"
	"github.com/pressly/goose/v3"
)

func main() {
	cfg := configs.Load()

	db, err := database.NewPostgresConnection(cfg.DB)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}
	if err := goose.Up(db.DB, "./migrations"); err != nil {
		log.Fatal(err)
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
		log.Fatal(err)
	}
}
