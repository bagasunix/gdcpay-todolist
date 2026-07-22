package middlewares

import (
	"errors"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/phuslu/log"
	"github.com/stretchr/testify/assert"

	apperrors "gdcpay-todolist/shared/errors"
)

func loggerApp(handler fiber.Handler, nextErr error) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if appErr := apperrors.AsAppError(err); appErr != nil {
				return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
			}
			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				return c.Status(fiberErr.Code).JSON(fiber.Map{"error": fiberErr.Message})
			}
			return c.Status(500).SendString(err.Error())
		},
	})
	app.Use(handler)
	app.Get("/test", func(c fiber.Ctx) error {
		if nextErr != nil {
			return nextErr
		}
		return c.SendString("ok")
	})
	return app
}

func TestRequestLogger_Status200(t *testing.T) {
	app := loggerApp(RequestLogger(&log.Logger{}), nil)

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestRequestLogger_Status400_FiberError(t *testing.T) {
	app := loggerApp(RequestLogger(&log.Logger{}), fiber.NewError(400, "bad request"))

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestRequestLogger_Status500_InternalError(t *testing.T) {
	app := loggerApp(RequestLogger(&log.Logger{}), errors.New("unexpected failure"))

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 500, resp.StatusCode)
}

func TestRequestLogger_AppError_Status404(t *testing.T) {
	app := loggerApp(RequestLogger(&log.Logger{}), apperrors.ErrNotFound("resource"))

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 404, resp.StatusCode)
}

func TestRequestLogger_Status429_TooManyRequests(t *testing.T) {
	app := loggerApp(RequestLogger(&log.Logger{}), apperrors.ErrTooManyRequests("slow down"))

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 429, resp.StatusCode)
}
