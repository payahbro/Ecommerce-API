package auth

import (
	"context"
	"ecommerce/internal/db"
	"ecommerce/internal/domain"
	"ecommerce/internal/user"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"log"
	"time"
)

type Handler struct {
	UserRepository user.Repository
	SecretKey      []byte
}

func NewHandler(userRepository user.Repository, secretKey []byte) *Handler {
	return &Handler{
		UserRepository: userRepository,
		SecretKey:      secretKey,
	}
}

func (a *Handler) SignUp(c *fiber.Ctx) error {
	// parsing json body to struct
	body := new(domain.Register)
	err := c.BodyParser(body)
	if err != nil {
		return c.Status(400).JSON(domain.Info{MSG: "Invalid request"})
	}

	// validate
	err = domain.Validate.Struct(body)
	if err != nil {
		return c.Status(400).JSON(domain.ValidateError{
			Message: "Input isn't valid",
			Error:   domain.FormatValidateError(err),
		})
	}

	// hash password
	passwordHash, err := hashPassword(body.Password)
	if err != nil {
		log.Printf("[SignUp] hashing error: %v", err)
		return c.Status(500).JSON(domain.Info{MSG: "Error while hashing password"})
	}

	// database
	users := db.RegisterUserParams{
		Email:        body.Email,
		PasswordHash: passwordHash,
		FullName:     body.FullName,
		Phone:        body.Phone,
	}
	ctx := context.Background()
	err = a.UserRepository.RegisterUser(ctx, users)
	if err != nil {
		log.Printf("[SignUp] DB insert error: %v", err)
		c.Status(500).JSON(domain.Info{MSG: "Failed to create user"})
	}

	return c.JSON(domain.Info{MSG: "Created!"})
}

func (a *Handler) Login(c *fiber.Ctx) error {
	// parse json body to struct
	body := new(domain.Login)
	err := c.BodyParser(body)
	if err != nil {
		return c.Status(400).JSON(domain.Info{MSG: "Invalid request"})
	}

	// check password
	ctx := context.Background()
	users, err := a.UserRepository.LoginUser(ctx, body.Email)
	if err != nil {
		return c.Status(500).JSON(domain.Info{MSG: "Email not found"})
	}

	err = comparePassword(users.PasswordHash, body.Password)
	if err != nil {
		return c.Status(500).JSON(domain.Info{MSG: "Wrong password"})
	}

	// create jwt with authorization:bearer<token>
	claims := jwt.MapClaims{
		"user_id": users.ID,
		"name":    users.FullName,
		"exp":     time.Now().Add(time.Minute * 15).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString(a.SecretKey)
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return c.JSON(domain.LoginResponse{
		Message: fmt.Sprintf("Hello %s", users.FullName),
		Token:   t,
	})
}

func (a *Handler) Logout(ctx *fiber.Ctx) error {
	return ctx.JSON(domain.Info{MSG: "Logout!"})
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return string(bytes), err
}

func comparePassword(hashedPassword string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
