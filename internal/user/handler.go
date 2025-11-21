package user

import (
	"context"
	"ecommerce/internal/domain"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	UserRepository Repository
}

func NewHandler(userRepository Repository) *Handler {
	return &Handler{
		UserRepository: userRepository,
	}
}

func (u *Handler) GetProfile(c *fiber.Ctx) error {
	userId := c.Locals("user_id").(int)

	ctx := context.Background()
	userProfile, err := u.UserRepository.GetUser(ctx, int32(userId))
	if err != nil {
		return c.JSON(domain.Info{MSG: "User not found"})
	}

	return c.Status(200).JSON(userProfile)
}
