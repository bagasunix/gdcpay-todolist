package asynq

import (
	"github.com/hibiken/asynq"
	"github.com/phuslu/log"

	"gdcpay-todolist/internal/infrastructure/config"
)

func NewAsynqClient(cfg *config.Config, logger *log.Logger) *asynq.Client {
	opt := redisOpt(cfg)
	client := asynq.NewClient(opt)
	logger.Info().Str("addr", opt.Addr).Msg("asynq client initialized")
	return client
}
