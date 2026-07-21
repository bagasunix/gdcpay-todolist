package middlewares

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofrs/uuid"
	"github.com/redis/go-redis/v9"

	"gdcpay-todolist/internal/infrastructure/config"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

// localBucket adalah fallback in-memory ketika Redis down.
type localBucket struct {
	tokens float64
	ts     float64
	mu     sync.Mutex
}

var (
	localBuckets   = sync.Map{} // key → *localBucket
	localWindowMu  sync.Mutex
	localWindowMap = make(map[string]int64)
)

// ──────────────────────────────────────────────────────────────────────────────
// PublicRateLimit — token bucket + sliding window per IP.
// Untuk endpoint publik (register/login).
// ──────────────────────────────────────────────────────────────────────────────
func PublicRateLimit(redisClient *redis.Client, cfg *config.RateLimitConfig) fiber.Handler {
	rate := cfg.PublicRate
	burst := cfg.PublicBurst
	// derived window: waktu untuk mengisi bucket penuh
	window := time.Duration(float64(time.Second) * float64(burst) / rate)
	if window < time.Second {
		window = time.Second
	}

	return func(c fiber.Ctx) error {
		ip := c.IP()
		ctx := c.Context()

		if redisClient == nil {
			return localLimit(c, ip, rate, burst, window)
		}

		// 1. Penalty check
		penaltyKey := fmt.Sprintf("penalty:%s", ip)
		if v, _ := redisClient.Get(ctx, penaltyKey).Result(); v != "" {
			c.Set("Retry-After", "300")
			return apperrors.ErrTooManyRequests("too many requests — temporary block active")
		}

		// 2. Token bucket (WATCH/MULTI optimistic lock)
		bucketKey := fmt.Sprintf("rate:tb:%s", ip)
		err := redisClient.Watch(ctx, func(tx *redis.Tx) error {
			vals, err := tx.HMGet(ctx, bucketKey, "tokens", "ts").Result()
			if err != nil {
				return err
			}

			now := float64(time.Now().UnixNano()) / 1e9
			tokens := float64(burst)
			lastTs := now

			if vals[0] != nil {
				tokens, _ = strconv.ParseFloat(vals[0].(string), 64)
			}
			if vals[1] != nil {
				lastTs, _ = strconv.ParseFloat(vals[1].(string), 64)
			}

			elapsed := now - lastTs
			if elapsed < 0 {
				elapsed = 0
			}
			tokens = math.Min(float64(burst), tokens+elapsed*rate)
			if tokens < 1 {
				return apperrors.ErrTooManyRequests("too many requests, please slow down")
			}
			tokens--

			pipe := tx.TxPipeline()
			pipe.HSet(ctx, bucketKey, "tokens", tokens, "ts", now)
			pipe.Expire(ctx, bucketKey, window*2)
			_, err = pipe.Exec(ctx)
			return err
		}, bucketKey)

		if err == redis.TxFailedErr {
			return localLimit(c, ip, rate, burst, window)
		}
		if err != nil {
			if apperrors.AsAppError(err) != nil {
				return err
			}
			return localLimit(c, ip, rate, burst, window)
		}

		// 3. Sliding window
		exceeded, adaptive, err := slidingWindow(ctx, redisClient, ip, burst, window)
		if err != nil {
			return localLimit(c, ip, rate, burst, window)
		}
		if adaptive {
			redisClient.Set(ctx, penaltyKey, "1", 5*time.Minute)
			return apperrors.ErrTooManyRequests("adaptive block triggered")
		}
		if exceeded {
			return apperrors.ErrTooManyRequests("rate limit exceeded")
		}

		return c.Next()
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// ClientRateLimit — sliding window per authenticated user, keyed off the JWT
// claims AuthMiddleware puts in context. Must be mounted after AuthMiddleware.
// ──────────────────────────────────────────────────────────────────────────────
func ClientRateLimit(redisClient *redis.Client, cfg *config.RateLimitConfig) fiber.Handler {
	limit := cfg.AgentLimit
	window := cfg.AgentWindow

	return func(c fiber.Ctx) error {
		userID, ok := c.Locals(constants.ContextKeyUserID).(uuid.UUID)
		if !ok {
			return c.Next()
		}

		ctx := c.Context()
		id := userID.String()

		if redisClient == nil {
			return localSlidingWindow(c, id, limit, window)
		}

		exceeded, _, err := slidingWindow(ctx, redisClient, id, limit, window)
		if err != nil {
			return localSlidingWindow(c, id, limit, window)
		}
		if exceeded {
			return apperrors.ErrTooManyRequests("client rate limit exceeded")
		}
		return c.Next()
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// helpers
// ──────────────────────────────────────────────────────────────────────────────

func slidingWindow(ctx context.Context, client *redis.Client, id string, limit int, window time.Duration) (exceeded bool, adaptive bool, err error) {
	now := time.Now().Unix()
	winSec := int64(window.Seconds())
	if winSec <= 0 {
		winSec = 1
	}

	currWin := now / winSec
	prevWin := currWin - 1
	keyCurr := fmt.Sprintf("rate:sw:%s:%d", id, currWin)
	keyPrev := fmt.Sprintf("rate:sw:%s:%d", id, prevWin)

	pipe := client.TxPipeline()
	incrCmd := pipe.Incr(ctx, keyCurr)
	pipe.Expire(ctx, keyCurr, window*2)
	if _, err = pipe.Exec(ctx); err != nil {
		return false, false, err
	}

	currCount := incrCmd.Val()
	prevCount, _ := client.Get(ctx, keyPrev).Int64()

	elapsed := now % winSec
	est := float64(currCount) + float64(prevCount)*(1-float64(elapsed)/float64(winSec))

	if est > float64(limit*3) {
		return true, true, nil
	}
	if est > float64(limit) {
		return true, false, nil
	}
	return false, false, nil
}

func localLimit(c fiber.Ctx, ip string, rate float64, burst int, window time.Duration) error {
	now := float64(time.Now().UnixNano()) / 1e9

	raw, _ := localBuckets.LoadOrStore(ip, &localBucket{tokens: float64(burst), ts: now})
	b := raw.(*localBucket)

	b.mu.Lock()
	elapsed := now - b.ts
	if elapsed < 0 {
		elapsed = 0
	}
	b.tokens = math.Min(float64(burst), b.tokens+elapsed*rate)
	b.ts = now
	if b.tokens < 1 {
		b.mu.Unlock()
		return apperrors.ErrTooManyRequests("too many requests (local limit)")
	}
	b.tokens--
	b.mu.Unlock()

	return localSlidingWindow(c, ip, burst, window)
}

func localSlidingWindow(c fiber.Ctx, id string, limit int, window time.Duration) error {
	now := time.Now().Unix()
	winSec := int64(window.Seconds())
	if winSec <= 0 {
		winSec = 1
	}

	currKey := fmt.Sprintf("lsw:%s:%d", id, now/winSec)
	prevKey := fmt.Sprintf("lsw:%s:%d", id, now/winSec-1)

	localWindowMu.Lock()
	localWindowMap[currKey]++
	curr := localWindowMap[currKey]
	prev := localWindowMap[prevKey]
	localWindowMu.Unlock()

	elapsed := now % winSec
	est := float64(curr) + float64(prev)*(1-float64(elapsed)/float64(winSec))
	if est > float64(limit) {
		return apperrors.ErrTooManyRequests("rate limit exceeded (local limit)")
	}
	return c.Next()
}
