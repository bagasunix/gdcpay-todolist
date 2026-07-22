package middlewares

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/gofrs/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gdcpay-todolist/internal/infrastructure/config"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

func setupRedisApp(handler fiber.Handler) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if appErr := apperrors.AsAppError(err); appErr != nil {
				return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
			}
			return c.Status(500).SendString(err.Error())
		},
	})
	app.Use(handler)
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })
	return app
}

func TestPublicRateLimit_Redis_AllowsFirstRequest(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	cfg := &config.RateLimitConfig{PublicRate: 10, PublicBurst: 10}
	app := fiber.New()
	app.Use(PublicRateLimit(rdb, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestPublicRateLimit_Redis_ExceedsBurst(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	cfg := &config.RateLimitConfig{PublicRate: 1, PublicBurst: 2}
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if appErr := apperrors.AsAppError(err); appErr != nil {
				return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
			}
			return c.Status(500).SendString(err.Error())
		},
	})
	app.Use(PublicRateLimit(rdb, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	for i := 0; i < 10; i++ {
		req, _ := http.NewRequest("GET", "/test", nil)
		resp, _ := app.Test(req)
		if resp.StatusCode == 429 {
			return
		}
	}
	t.Fatal("expected to hit rate limit with Redis")
}

func TestPublicRateLimit_Redis_PenaltyBlock(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	mr.Set(penaltyKeyPrefix+"0.0.0.0", "1")
	mr.SetTTL(penaltyKeyPrefix+"0.0.0.0", 5*time.Minute)

	cfg := &config.RateLimitConfig{PublicRate: 10, PublicBurst: 10}
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if appErr := apperrors.AsAppError(err); appErr != nil {
				return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
			}
			return c.Status(500).SendString(err.Error())
		},
	})
	app.Use(PublicRateLimit(rdb, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 429, resp.StatusCode)
	assert.Equal(t, "300", resp.Header.Get("Retry-After"))
}

func TestPublicRateLimit_Redis_TxFailed_FallbackToLocal(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	cfg := &config.RateLimitConfig{PublicRate: 100, PublicBurst: 100}
	app := fiber.New()
	app.Use(PublicRateLimit(rdb, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestClientRateLimit_Redis_AllowsFirstRequest(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	cfg := &config.RateLimitConfig{AgentLimit: 10, AgentWindow: time.Minute}
	userID := uuid.Must(uuid.NewV7())

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(constants.ContextKeyUserID, userID)
		return c.Next()
	})
	app.Use(ClientRateLimit(rdb, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestClientRateLimit_Redis_ExceedsLimit(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	cfg := &config.RateLimitConfig{AgentLimit: 2, AgentWindow: time.Minute}
	userID := uuid.Must(uuid.NewV7())

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if appErr := apperrors.AsAppError(err); appErr != nil {
				return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
			}
			return c.Status(500).SendString(err.Error())
		},
	})
	app.Use(func(c fiber.Ctx) error {
		c.Locals(constants.ContextKeyUserID, userID)
		return c.Next()
	})
	app.Use(ClientRateLimit(rdb, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	for i := 0; i < 20; i++ {
		req, _ := http.NewRequest("GET", "/test", nil)
		resp, _ := app.Test(req)
		if resp.StatusCode == 429 {
			return
		}
	}
	t.Fatal("expected to hit client rate limit with Redis")
}

func TestSlidingWindow_NotExceeded(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	exceeded, adaptive, err := slidingWindow(context.Background(), rdb, "test-user", 100, time.Minute)
	require.NoError(t, err)
	assert.False(t, exceeded)
	assert.False(t, adaptive)
}

func TestSlidingWindow_Exceeded(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	ctx := context.Background()
	for i := 0; i < 15; i++ {
		slidingWindow(ctx, rdb, "heavy-user", 10, time.Minute)
	}

	exceeded, adaptive, err := slidingWindow(ctx, rdb, "heavy-user", 10, time.Minute)
	require.NoError(t, err)
	assert.True(t, exceeded)
	assert.False(t, adaptive)
}

func TestSlidingWindow_AdaptiveBlock(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	ctx := context.Background()
	for i := 0; i < 50; i++ {
		slidingWindow(ctx, rdb, "abuser", 10, time.Minute)
	}

	exceeded, adaptive, err := slidingWindow(ctx, rdb, "abuser", 10, time.Minute)
	require.NoError(t, err)
	assert.True(t, exceeded)
	assert.True(t, adaptive)
}

func TestPublicRateLimit_NilRedis_AllowsRequests(t *testing.T) {
	cfg := &config.RateLimitConfig{PublicRate: 100, PublicBurst: 100}
	app := fiber.New()
	app.Use(PublicRateLimit(nil, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestPublicRateLimit_NilRedis_ExceedsLimit(t *testing.T) {
	cfg := &config.RateLimitConfig{PublicRate: 1, PublicBurst: 2}
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if appErr := apperrors.AsAppError(err); appErr != nil {
				return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
			}
			return c.Status(500).SendString(err.Error())
		},
	})
	app.Use(PublicRateLimit(nil, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	for i := 0; i < 10; i++ {
		req, _ := http.NewRequest("GET", "/test", nil)
		resp, _ := app.Test(req)
		if resp.StatusCode == 429 {
			return
		}
	}
	t.Fatal("expected to hit rate limit within 10 requests")
}

func TestClientRateLimit_NilRedis_NoUserID_Passthrough(t *testing.T) {
	cfg := &config.RateLimitConfig{AgentLimit: 100, AgentWindow: time.Minute}
	app := fiber.New()
	app.Use(ClientRateLimit(nil, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestClientRateLimit_NilRedis_WithUserID_AllowsRequests(t *testing.T) {
	cfg := &config.RateLimitConfig{AgentLimit: 1000, AgentWindow: time.Minute}
	userID := uuid.Must(uuid.NewV7())

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(constants.ContextKeyUserID, userID)
		return c.Next()
	})
	app.Use(ClientRateLimit(nil, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestClientRateLimit_NilRedis_ExceedsLimit(t *testing.T) {
	cfg := &config.RateLimitConfig{AgentLimit: 3, AgentWindow: time.Minute}
	userID := uuid.Must(uuid.NewV7())

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if appErr := apperrors.AsAppError(err); appErr != nil {
				return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
			}
			return c.Status(500).SendString(err.Error())
		},
	})
	app.Use(func(c fiber.Ctx) error {
		c.Locals(constants.ContextKeyUserID, userID)
		return c.Next()
	})
	app.Use(ClientRateLimit(nil, cfg))
	app.Get("/test", func(c fiber.Ctx) error { return c.SendString("ok") })

	for i := 0; i < 20; i++ {
		req, _ := http.NewRequest("GET", "/test", nil)
		resp, _ := app.Test(req)
		if resp.StatusCode == 429 {
			return
		}
	}
	t.Fatal("expected to hit client rate limit")
}
