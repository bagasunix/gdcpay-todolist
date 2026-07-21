package server

import (
	"context"

	"github.com/phuslu/log"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"gdcpay-todolist/internal/adapters/outbounds/cache"
	"gdcpay-todolist/internal/adapters/outbounds/persistence/postgresql"
	"gdcpay-todolist/internal/application/usecases"
	cacheInfra "gdcpay-todolist/internal/infrastructure/cache"
	"gdcpay-todolist/internal/infrastructure/config"
	"gdcpay-todolist/internal/infrastructure/database"
)

type Bootstrap struct {
	Auth  usecases.AuthUsecase
	Task  usecases.TaskUsecase
	Repos postgresql.Repositories
	db    *gorm.DB
	redis *redis.Client
}

func NewBootstrap(ctx context.Context, cfg *config.Config, logger *log.Logger) (*Bootstrap, error) {
	db, err := database.NewDatabase(ctx, cfg, logger)
	if err != nil {
		return nil, err
	}

	if err := database.RunMigrations(cfg, logger); err != nil {
		return nil, err
	}

	redisClient, err := cacheInfra.NewCache(ctx, cfg, logger)
	if err != nil {
		return nil, err
	}

	repos := postgresql.NewRepositoriesPostgres(db)
	idemRepo := cache.NewIdempotencyRepository(redisClient)

	return &Bootstrap{
		Auth:  usecases.NewAuthUsecase(repos, &cfg.Auth, logger),
		Task:  usecases.NewTaskUsecase(repos, idemRepo, logger),
		Repos: repos,
		db:    db,
		redis: redisClient,
	}, nil
}

func (b *Bootstrap) Close(logger *log.Logger) {
	if b.redis != nil {
		if err := b.redis.Close(); err != nil {
			logger.Warn().Err(err).Msg("error closing redis")
		}
	}
	if b.db != nil {
		if sqlDB, err := b.db.DB(); err == nil && sqlDB != nil {
			sqlDB.Close()
		}
	}
}
