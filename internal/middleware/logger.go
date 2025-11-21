package middleware

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"time"
)

func Logger(ctx *fiber.Ctx) error {
	method := ctx.Method()

	path := ctx.Path()
	ip := ctx.IP()

	fmt.Printf("[%s] %s %s %s\n",
		time.Now().Format("15:04:05"),
		ip,
		method,
		path,
	)

	err := ctx.Next()

	return err
}
