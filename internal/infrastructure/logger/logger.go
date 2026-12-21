package logger

import (
	"os"

	"github.com/rs/zerolog"
)

func Initialize() zerolog.Logger {
	return zerolog.New(os.Stdout).With().Timestamp().Str("service", "url-shortener").Logger()
}
