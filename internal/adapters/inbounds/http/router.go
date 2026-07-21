package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/phuslu/log"
	"github.com/redis/go-redis/v9"

	"gdcpay-todolist/internal/adapters/inbounds/http/handlers"
	"gdcpay-todolist/internal/adapters/inbounds/http/middlewares"
	"gdcpay-todolist/internal/adapters/inbounds/http/routers"
	"gdcpay-todolist/internal/application/usecases"
	"gdcpay-todolist/internal/infrastructure/config"
)

func SetupRoutes(app *fiber.App, authUC usecases.AuthUsecase, taskUC usecases.TaskUsecase, redisClient *redis.Client, cfg *config.Config, logger *log.Logger) {
	app.Use(middlewares.RequestID())
	app.Use(middlewares.Recovery(logger))
	app.Use(middlewares.RequestLogger(logger))

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	authHandler := handlers.NewAuthHandler(authUC)
	taskHandler := handlers.NewTaskHandler(taskUC)

	v1 := app.Group("/api/v1")

	authGroup := v1.Group("/auth", middlewares.PublicRateLimit(redisClient, &cfg.RateLimit))
	routers.AuthRoutes(authGroup, authHandler)
	authGroup.Post("/logout", middlewares.AuthMiddleware(authUC), authHandler.Logout)

	taskGroup := v1.Group("/tasks", middlewares.AuthMiddleware(authUC), middlewares.ClientRateLimit(redisClient, &cfg.RateLimit))
	routers.TaskRoutes(taskGroup, taskHandler)
}
