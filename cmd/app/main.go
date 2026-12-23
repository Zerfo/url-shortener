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

	errChGRPC, errChHTTP, err := app.Start(ctx, log)
	if err != nil {
		return fmt.Errorf("start application: %w", err)
	}

	err = waitForShutdown(errChGRPC, errChHTTP, log)

	return err
}

func waitForShutdown(errChGRPC <-chan error, errChHTTP <-chan error, log zerolog.Logger) error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	select {
	case err := <-errChGRPC:
		if err != nil {
			return fmt.Errorf("grpc server stopped: %w", err)
		}

		return nil
	case err := <-errChHTTP:
		if err != nil {
			return fmt.Errorf("http server stopped: %w", err)
		}

		return nil
	case sig := <-quit:
		log.Info().Str("signal", sig.String()).Msg("Shutdown signal received")
		return nil
	}
}
