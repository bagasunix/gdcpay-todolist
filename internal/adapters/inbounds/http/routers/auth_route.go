package routers

import (
	"github.com/gofiber/fiber/v3"

	"gdcpay-todolist/internal/adapters/inbounds/http/handlers"
)

func AuthRoutes(r fiber.Router, h *handlers.AuthHandler) {
	r.Post("/register", h.Register)
	r.Post("/login", h.Login)
}
