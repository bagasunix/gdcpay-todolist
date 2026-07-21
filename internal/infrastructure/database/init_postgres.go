package database

import (
	"context"
	"fmt"
	stdlog "log"
	"os"
	"time"

	"github.com/phuslu/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"

	"gdcpay-todolist/internal/infrastructure/config"
)

func NewDatabase(ctx context.Context, cfg *config.Config, logger *log.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN()), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger: gormlogger.New(
			stdlog.New(os.Stdout, "\r\n", stdlog.LstdFlags),
			resolveGormLoggerConfig(cfg.App.Env, cfg.App.Debug),
		),
	})
	if err != nil {
		logger.Error().Err(err).
			Str("host", cfg.Database.Host).
			Int("port", cfg.Database.Port).
			Str("name", cfg.Database.Name).
			Msg("failed to open database connection")
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.Use(dbresolver.Register(dbresolver.Config{}).
		SetMaxOpenConns(cfg.Database.MaxOpenConns).
		SetMaxIdleConns(cfg.Database.MaxIdleConns).
		SetConnMaxLifetime(cfg.Database.ConnMaxLifetime).
		SetConnMaxIdleTime(cfg.Database.ConnMaxIdleTime),
	); err != nil {
		logger.Error().Err(err).Msg("failed to configure connection pool")
		return nil, fmt.Errorf("configure pool: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		logger.Error().Err(err).Msg("failed to get sql.DB instance")
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}

	const maxRetries = 5
	var pingErr error
	for i := 0; i < maxRetries; i++ {
		ctxPing, cancel := context.WithTimeout(ctx, 5*time.Second)
		pingErr = sqlDB.PingContext(ctxPing)
		cancel()
		if pingErr == nil {
			break
		}
		logger.Warn().Err(pingErr).
			Int("attempt", i+1).
			Int("max", maxRetries).
			Msg("db ping failed, retrying")
		time.Sleep(time.Duration(i+1) * time.Second)
	}
	if pingErr != nil {
		logger.Error().Err(pingErr).
			Str("host", cfg.Database.Host).
			Int("port", cfg.Database.Port).
			Msg("failed to ping database after retries")
		return nil, fmt.Errorf("ping database: %w", pingErr)
	}

	logger.Info().
		Str("host", cfg.Database.Host).
		Int("port", cfg.Database.Port).
		Str("name", cfg.Database.Name).
		Int("max_open_conns", cfg.Database.MaxOpenConns).
		Int("max_idle_conns", cfg.Database.MaxIdleConns).
		Msg("database connected")

	return db, nil
}

func resolveGormLoggerConfig(env string, debug bool) gormlogger.Config {
	if debug || env == "development" {
		return gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  gormlogger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		}
	}
	return gormlogger.Config{
		SlowThreshold:             500 * time.Millisecond,
		LogLevel:                  gormlogger.Error,
		IgnoreRecordNotFoundError: true,
		Colorful:                  false,
	}
}
