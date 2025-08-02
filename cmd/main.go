package main

import (
	"context"
	"log"

	"github.com/Pavel-Casp/product-service/internal/domain"
	"github.com/Pavel-Casp/product-service/internal/repository"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://postgres:mysecretpassword@localhost:5432/product_db")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	repo := repository.NewProductRepo(conn)
	err = repo.Create(ctx, domain.Product{Name: "Laptop", CategoryID: 1, Price: 999.99})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Product created!")
}
