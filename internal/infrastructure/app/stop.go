package app

import "github.com/rs/zerolog"

func Stop(log zerolog.Logger) {
	log.Debug().Msg("Stopping application")
	log.Info().Msg("Application stopped")
}
