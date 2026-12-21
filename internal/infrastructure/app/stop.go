package app

import (
	"context"

	"github.com/rs/zerolog"
)

func Stop(ctx context.Context, log zerolog.Logger) {
	log.Debug().Msg("Stopping application")
	log.Info().Msg("Application stopped")
}
