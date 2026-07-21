package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"

	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type idempotencyResponse struct {
	StatusCode int    `json:"status_code"`
	Body       []byte `json:"body"`
}

type redisIdempotencyRepository struct {
	client *redis.Client
	prefix string
}

func (r *redisIdempotencyRepository) TryLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	ok, err := r.client.SetNX(ctx, r.prefix+constants.IdempotencyLockKeyPrefix+key, "locked", ttl).Result()
	if err != nil {
		return false, apperrors.ErrCache(err)
	}
	return ok, nil
}

func (r *redisIdempotencyRepository) Unlock(ctx context.Context, key string) error {
	if err := r.client.Del(ctx, r.prefix+constants.IdempotencyLockKeyPrefix+key).Err(); err != nil {
		return apperrors.ErrCache(err)
	}
	return nil
}

func (r *redisIdempotencyRepository) Lookup(ctx context.Context, key string) ([]byte, int, bool, error) {
	val, err := r.client.Get(ctx, r.prefix+constants.IdempotencyResponseKeyPrefix+key).Bytes()
	if err == redis.Nil {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, false, apperrors.ErrCache(err)
	}

	var resp idempotencyResponse
	if err := json.Unmarshal(val, &resp); err != nil {
		return nil, 0, false, apperrors.ErrInternal(err)
	}
	return resp.Body, resp.StatusCode, true, nil
}

func (r *redisIdempotencyRepository) Cache(ctx context.Context, key string, statusCode int, body []byte, ttl time.Duration) error {
	resp := idempotencyResponse{StatusCode: statusCode, Body: body}
	data, err := json.Marshal(resp)
	if err != nil {
		return apperrors.ErrInternal(err)
	}
	if err := r.client.Set(ctx, r.prefix+constants.IdempotencyResponseKeyPrefix+key, data, ttl).Err(); err != nil {
		return apperrors.ErrCache(err)
	}
	return nil
}

func NewIdempotencyRepository(client *redis.Client) repositories.IdempotencyRepository {
	return &redisIdempotencyRepository{client: client, prefix: constants.PrefixRedis + ":"}
}
