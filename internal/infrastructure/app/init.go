package app

import (
	"context"

	"github.com/rs/zerolog"
)

func Initialize(ctx context.Context, log zerolog.Logger) (err error) {
	log.Debug().Msg("Initializing application")
	log.Debug().Msg("Application initialized")

	return nil
}
