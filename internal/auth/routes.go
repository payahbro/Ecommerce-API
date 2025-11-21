package auth

import "github.com/gofiber/fiber/v2"

func RegisterPublicRoutes(router fiber.Router, handler *Handler) {
	router.Post("/register", handler.SignUp)
	router.Post("/login", handler.Login)
}

func RegisterProtectedRoutes(router fiber.Router, handler *Handler) {
	router.Post("/logout", handler.Logout)
}
