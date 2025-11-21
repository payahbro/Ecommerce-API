package product

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterPublicRoutes(router fiber.Router, handler *Handler) {
	productRoutes := router.Group("/products")

	productRoutes.Get("/", handler.GetAllProducts)
	productRoutes.Get("/slug/:slug", handler.GetProductSlug)
	productRoutes.Get("/id/:id", handler.GetProductId)
}
