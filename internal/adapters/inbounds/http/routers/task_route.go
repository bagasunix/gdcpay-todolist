package routers

import (
	"github.com/gofiber/fiber/v3"

	"gdcpay-todolist/internal/adapters/inbounds/http/handlers"
)

func TaskRoutes(r fiber.Router, h *handlers.TaskHandler) {
	r.Post("/", h.Create)
	r.Get("/", h.List)
	r.Get("/:id", h.Get)
	r.Put("/:id", h.Update)
	r.Delete("/:id", h.Delete)
	r.Post("/:id/assign", h.Assign)
}
