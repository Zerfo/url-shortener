package app

import "github.com/rs/zerolog"

func Initialize(log zerolog.Logger) (err error) {
	log.Debug().Msg("Initializing application")
	log.Debug().Msg("Application initialized")

	return nil
}
