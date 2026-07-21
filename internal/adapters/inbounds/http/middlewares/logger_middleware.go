package middlewares

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/phuslu/log"

	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

func RequestLogger(logger *log.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()

		chainErr := c.Next()

		latencyMs := time.Since(start).Milliseconds()
		status := c.Response().StatusCode()

		if chainErr != nil {
			var fiberErr *fiber.Error
			switch {
			case errors.As(chainErr, &fiberErr):
				status = fiberErr.Code
			case apperrors.AsAppError(chainErr) != nil:
				status = apperrors.AsAppError(chainErr).HTTPStatus()
			default:
				status = fiber.StatusInternalServerError
			}
		}

		level := logger.Info()
		switch {
		case status >= 500:
			level = logger.Error()
		case status >= 400:
			level = logger.Warn()
		}

		requestID, _ := c.Locals(constants.RequestIDKey).(string)

		event := level.
			Str("request_id", requestID).
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", status).
			Int64("latency_ms", latencyMs).
			Str("ip", c.IP())

		if chainErr != nil {
			event = event.Err(chainErr)
		}
		event.Msg("request")

		return chainErr
	}
}
