package app

import (
	"context"
	postgres "url-shortener/internal/infrastructure/postgres"

	"github.com/rs/zerolog"
)

func Stop(ctx context.Context, log zerolog.Logger) {
	log.Debug().Msg("Stopping application")

	log.Debug().Msg("Stopping MasterPool")
	postgres.MasterPool.Close()

	log.Debug().Msg("Stopping SlavePool")
	postgres.SlavePool.Close()

	log.Info().Msg("Application stopped")
}
