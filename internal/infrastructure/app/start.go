package app

import (
	"context"

	"github.com/rs/zerolog"
)

func Start(ctx context.Context, log zerolog.Logger) (err error) {
	log.Debug().Msg("Starting application")
	log.Info().Msg("Application started")
	return nil
}
