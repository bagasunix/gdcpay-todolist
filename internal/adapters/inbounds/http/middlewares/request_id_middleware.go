package middlewares

import (
	"github.com/gofiber/fiber/v3"

	"gdcpay-todolist/shared/constants"
	"gdcpay-todolist/shared/helpers"
)

func RequestID() fiber.Handler {
	return func(c fiber.Ctx) error {
		id := c.Get("X-Request-Id")
		if id == "" {
			id = helpers.MustGenerateUUIDV4().String()
		}
		c.Locals(constants.RequestIDKey, id)
		c.Set("X-Request-Id", id)
		return c.Next()
	}
}
