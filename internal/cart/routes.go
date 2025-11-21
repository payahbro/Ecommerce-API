package cart

import "github.com/gofiber/fiber/v2"

func RegisterProtectedRoutes(router fiber.Router, handler *Handler) {
	cartRoutes := router.Group("/cart")
	cartRoutes.Post("/items", handler.AddItem)
	cartRoutes.Get("/", handler.GetCartAllItem)
	cartRoutes.Put("/items/:productId", handler.UpdateItem)
	cartRoutes.Delete("/items/:productId", handler.DeleteItem)

}
