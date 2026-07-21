package asynq

import (
	hibiken "github.com/hibiken/asynq"

	"gdcpay-todolist/internal/infrastructure/config"
)

func redisOpt(cfg *config.Config) hibiken.RedisClientOpt {
	return hibiken.RedisClientOpt{Addr: cfg.Cache.Addr(), Password: cfg.Cache.Password, DB: cfg.Cache.DB}
}
