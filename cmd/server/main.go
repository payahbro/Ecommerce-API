package main

import (
	"context"
	"ecommerce/internal/auth"
	"ecommerce/internal/cart"
	"ecommerce/internal/db"
	"ecommerce/internal/middleware"
	"ecommerce/internal/order"
	"ecommerce/internal/product"
	"ecommerce/internal/user"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/jackc/pgx/v5/pgxpool"
)

var secretKey = []byte("my-super-secret-key")

func main() {
	dbpool, err := pgxpool.New(context.Background(), "postgres://postgres:admin@localhost:5432/ecommerce?sslmode=disable")
	if err != nil {
		log.Fatalf("Cannot connect to database: %v\n", err)
	}
	defer dbpool.Close()

	queries := db.New(dbpool)

	// start fiber app
	app := fiber.New()

	// dependency injection

	userRepository := user.NewRepositoryImpl(queries)
	productRepository := product.NewRepositoryImpl(queries)
	cartRepository := cart.NewRepositoryImpl(queries)
	orderRepository := order.NewRepositoryImpl(queries)

	authHandler := auth.NewHandler(userRepository, secretKey)
	userHandler := user.NewHandler(userRepository)
	productHandler := product.NewHandler(productRepository)
	cartHandler := cart.NewHandler(cartRepository, productRepository, dbpool)
	orderHandler := order.NewHandler(orderRepository, dbpool)

	// global middleware
	app.Use(middleware.Logger)

	// routing
	api := app.Group("/api")
	auth.RegisterPublicRoutes(api.Group("/auth"), authHandler)
	product.RegisterPublicRoutes(api, productHandler)

	api.Use(middleware.JWTAuth(secretKey))
	user.RegisterProtectedRoutes(api, userHandler)
	auth.RegisterProtectedRoutes(api.Group("/auth"), authHandler)
	cart.RegisterProtectedRoutes(api, cartHandler)
	order.RegisterProtectedRoutes(api, orderHandler)

	app.Listen("0.0.0.0:3000")
}
