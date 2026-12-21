package app

import (
	"context"
	"fmt"
	postgres "url-shortener/internal/infrastructure/postgres"

	"github.com/rs/zerolog"
)

func Initialize(ctx context.Context, log zerolog.Logger) (err error) {
	log.Debug().Msg("Initializing application")

	log.Debug().Msg("Initializing postgres")
	err = postgres.Initialize(ctx)
	if err != nil {
		return fmt.Errorf("initialize postgres: %w", err)
	}

	log.Debug().Msg("Application initialized")

	return nil
}
