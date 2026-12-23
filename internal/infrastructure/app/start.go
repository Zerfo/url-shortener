package app

import (
	"context"
	"fmt"
	"time"
	"url-shortener/internal/infrastructure/grpc_server"
	"url-shortener/internal/infrastructure/http_server"
	postgres "url-shortener/internal/infrastructure/postgres"

	"github.com/rs/zerolog"
)

func Start(ctx context.Context, log zerolog.Logger) (errChGRPC chan error, errChHTTP chan error, err error) {
	log.Debug().Msg("Starting application")

	log.Debug().Msg("Checking database connection")
	postgresMasterCtx, cancelPostgresMasterCtx := context.WithTimeout(ctx, 5*time.Second)
	defer cancelPostgresMasterCtx()

	err = postgres.Ping(postgresMasterCtx, postgres.MasterPool)
	if err != nil {
		return nil, nil, fmt.Errorf("ping master pool: %w", err)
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
			return nil, nil, fmt.Errorf("ping slave pool: %w", err)
		}
	} else {
		log.Debug().Msg("PostgreSQL slave connection successful")
	}

	errChGRPC, err = grpc_server.Start(serverGRPC, log)
	if err != nil {
		return nil, nil, fmt.Errorf("start grpc server: %w", err)
	}

	errChHTTP, err = http_server.Start(serverHTTP, log)
	if err != nil {
		return nil, nil, fmt.Errorf("start http server: %w", err)
	}

	log.Info().Msg("Application started")

	return errChGRPC, errChHTTP, nil
}
