package order

import "github.com/gofiber/fiber/v2"

func RegisterProtectedRoutes(router fiber.Router, handler *Handler) {
	orderRoutes := router.Group("/order")
	orderRoutes.Post("/checkout", handler.Checkout)
	orderRoutes.Get("/", handler.GetOrder)
	orderRoutes.Get("/:orderId", handler.GetOrderById)
}
