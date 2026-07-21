package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/phuslu/log"

	inboundhttp "gdcpay-todolist/internal/adapters/inbounds/http"
	"gdcpay-todolist/internal/infrastructure/config"
	"gdcpay-todolist/internal/infrastructure/logging"
	"gdcpay-todolist/internal/infrastructure/server"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	logging.Init(cfg)
	logger := &log.DefaultLogger

	boot, err := server.NewBootstrap(ctx, cfg, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize application")
	}

	srv := server.NewFiberServer(ctx, cfg, logger)
	inboundhttp.SetupRoutes(srv.App, boot.Auth, boot.Task, boot.Redis, cfg, logger)

	logger.Info().Str("app", cfg.App.Name).Str("env", cfg.App.Env).Int("port", cfg.App.Port).Msg("server starting")

	errs := make(chan error, 1)
	go func() {
		if err := srv.Start(); err != nil {
			errs <- fmt.Errorf("server error: %w", err)
		}
	}()
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		errs <- fmt.Errorf("received signal: %s", <-sig)
	}()

	err = <-errs
	logger.Warn().Err(err).Msg("shutting down")

	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, cfg.App.ShutdownTimeout)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("server shutdown error")
	} else {
		logger.Info().Msg("server shutdown gracefully")
	}

	boot.Close(logger)
}
