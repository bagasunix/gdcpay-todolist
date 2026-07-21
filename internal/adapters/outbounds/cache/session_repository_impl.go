package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"

	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type redisSessionRepository struct {
	client *redis.Client
	prefix string
}

func (r *redisSessionRepository) Save(ctx context.Context, sessionID, userID string, ttl time.Duration) error {
	if err := r.client.Set(ctx, r.prefix+constants.SessionKeyPrefix+sessionID, userID, ttl).Err(); err != nil {
		return apperrors.ErrCache(err)
	}
	return nil
}

func (r *redisSessionRepository) Exists(ctx context.Context, sessionID string) (bool, error) {
	n, err := r.client.Exists(ctx, r.prefix+constants.SessionKeyPrefix+sessionID).Result()
	if err != nil {
		return false, apperrors.ErrCache(err)
	}
	return n > 0, nil
}

func (r *redisSessionRepository) Delete(ctx context.Context, sessionID string) error {
	if err := r.client.Del(ctx, r.prefix+constants.SessionKeyPrefix+sessionID).Err(); err != nil {
		return apperrors.ErrCache(err)
	}
	return nil
}

func NewSessionRepository(client *redis.Client) repositories.SessionRepository {
	return &redisSessionRepository{client: client, prefix: constants.PrefixRedis + ":"}
}
