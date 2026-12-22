package app

import (
	"context"
	"fmt"
	"time"
	postgres "url-shortener/internal/infrastructure/postgres"

	"github.com/rs/zerolog"
)

func Start(ctx context.Context, log zerolog.Logger) (err error) {
	log.Debug().Msg("Starting application")

	log.Debug().Msg("Checking database connection")
	postgresMasterCtx, cancelPostgresMasterCtx := context.WithTimeout(ctx, 5*time.Second)
	defer cancelPostgresMasterCtx()

	err = postgres.Ping(postgresMasterCtx, postgres.MasterPool)
	if err != nil {
		return fmt.Errorf("ping master pool: %w", err)
	}
	log.Debug().Msg("PostgreSQL master connection successful")

	postgresSlaveCtx, cancelPostgresSlaveCtx := context.WithTimeout(ctx, 2*time.Second)
	defer cancelPostgresSlaveCtx()

	err = postgres.Ping(postgresSlaveCtx, postgres.SlavePool)
	if err != nil {
		if postgres.IsUnavailable(err) {
			log.
				Warn().
				Err(err).
				Str("component", "postgres").
				Str("role", "slave").
				Str("operation", "ping").
				Msg("PostgreSQL slave unavailable")
		} else {
			return fmt.Errorf("ping slave pool: %w", err)
		}
	} else {
		log.Debug().Msg("PostgreSQL slave connection successful")
	}

	log.Info().Msg("Application started")

	return nil
}
