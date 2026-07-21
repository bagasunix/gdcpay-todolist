package server

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/favicon"
	"github.com/phuslu/log"

	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/responses"
	"gdcpay-todolist/internal/infrastructure/config"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type FiberServer struct {
	App    *fiber.App
	Config *config.Config
}

func NewFiberServer(_ context.Context, cfg *config.Config, logger *log.Logger) *FiberServer {
	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		UnescapePath: true,
		JSONEncoder:  sonic.Marshal,
		JSONDecoder:  sonic.Unmarshal,
		ErrorHandler: newErrorHandler(cfg, logger),
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORS.Origins(),
		AllowHeaders: cfg.CORS.Headers(),
		AllowMethods: cfg.CORS.Methods(),
	}))

	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestCompression,
	}))

	app.Use(favicon.New())

	app.Use(func(c fiber.Ctx) error {
		c.Locals(constants.StartTimeKey, time.Now())
		c.Locals(constants.AppEnvKey, cfg.App.Env)
		return c.Next()
	})

	return &FiberServer{
		App:    app,
		Config: cfg,
	}
}

func (s *FiberServer) Start() error {
	return s.App.Listen(fmt.Sprintf(":%d", s.Config.App.Port))
}

func (s *FiberServer) Shutdown(ctx context.Context) error {
	return s.App.ShutdownWithContext(ctx)
}

var sanitizedMessages = map[constants.ErrorCode]string{
	constants.ErrCodeInternal: "an unexpected error occurred",
	constants.ErrCodeDatabase: "data store unavailable",
	constants.ErrCodeCache:    "data store unavailable",
	constants.ErrCodeTimeout:  "request timed out",
}

func newErrorHandler(cfg *config.Config, logger *log.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		if appErr := apperrors.AsAppError(err); appErr != nil {
			msg := appErr.Message
			if cfg.App.IsProduction() && is5xx(appErr.Code) {
				if safe, ok := sanitizedMessages[appErr.Code]; ok {
					msg = safe
				}
			}

			if is5xx(appErr.Code) {
				logger.Error().
					Str("path", c.Path()).
					Str("method", c.Method()).
					Str("code", string(appErr.Code)).
					Err(appErr.Err).
					Msg(appErr.Message)
			}

			return c.Status(appErr.HTTPStatus()).JSON(responses.ErrorResponse{
				Status:    "error",
				Code:      string(appErr.Code),
				Message:   msg,
				Details:   appErr.Details,
				Timestamp: time.Now(),
				RequestID: responses.GetRequestID(c),
			})
		}

		httpCode := fiber.StatusInternalServerError
		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			httpCode = fiberErr.Code
		}

		msg := "an unexpected error occurred"
		if !cfg.App.IsProduction() {
			msg = err.Error()
		}

		logger.Error().
			Str("path", c.Path()).
			Str("method", c.Method()).
			Err(err).
			Msg("unhandled error")

		return c.Status(httpCode).JSON(responses.ErrorResponse{
			Status:    "error",
			Code:      string(constants.ErrCodeInternal),
			Message:   msg,
			Timestamp: time.Now(),
			RequestID: responses.GetRequestID(c),
		})
	}
}

func is5xx(code constants.ErrorCode) bool {
	return constants.HTTPStatusMap[code] >= 500
}
