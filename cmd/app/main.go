package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"url-shortener/internal/config"
	"url-shortener/internal/infrastructure/app"
	"url-shortener/internal/infrastructure/logger"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
)

func main() {
	log := logger.Initialize()
	if err := run(log); err != nil {
		log.Fatal().Err(err).Msg("Failed to run application")
	}
}

func run(log zerolog.Logger) error {
	ctx := context.Background()

	_ = godotenv.Load()
	if err := config.AssertEnvs(); err != nil {
		return fmt.Errorf("validate configuration: %w", err)
	}

	if err := app.Initialize(ctx, log); err != nil {
		return fmt.Errorf("initialize application: %w", err)
	}
	defer app.Stop(ctx, log)

	if err := app.Start(ctx, log); err != nil {
		return fmt.Errorf("start application: %w", err)
	}

	sig := waitForShutdown()
	log.Info().Str("signal", sig.String()).Msg("Shutdown signal received")
	return nil
}

func waitForShutdown() os.Signal {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	return <-quit
}
