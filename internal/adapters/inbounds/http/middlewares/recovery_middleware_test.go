package middlewares

import (
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/phuslu/log"
	"github.com/stretchr/testify/assert"
)

func TestRecovery_PanicCaught(t *testing.T) {
	app := fiber.New()
	app.Use(Recovery(&log.Logger{}))
	app.Get("/panic", func(c fiber.Ctx) error {
		panic("something broke")
	})
	app.Get("/safe", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	t.Run("panicking handler returns 500", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/panic", nil)
		resp, _ := app.Test(req)
		assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("normal handler unaffected", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/safe", nil)
		resp, _ := app.Test(req)
		assert.Equal(t, 200, resp.StatusCode)
	})
}
