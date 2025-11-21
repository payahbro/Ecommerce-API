package user

import "github.com/gofiber/fiber/v2"

func RegisterProtectedRoutes(router fiber.Router, handler *Handler) {
	userRoutes := router.Group("/users")
	userRoutes.Get("/me", handler.GetProfile)
}
