package app

import "github.com/rs/zerolog"

func Start(log zerolog.Logger) (err error) {
	log.Debug().Msg("Starting application")
	log.Info().Msg("Application started")
	return nil
}
