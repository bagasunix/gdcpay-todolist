package asynq

import (
	"time"

	hibiken "github.com/hibiken/asynq"

	"gdcpay-todolist/internal/infrastructure/config"
)

func NewServer(cfg *config.Config, queues map[string]int) *hibiken.Server {
	return hibiken.NewServer(redisOpt(cfg), hibiken.Config{
		Concurrency: 10,
		Queues:      queues,
		RetryDelayFunc: func(n int, err error, t *hibiken.Task) time.Duration {
			return time.Duration(n*n) * time.Second
		},
	})
}
