package app

import (
	"context"
	"time"
	"url-shortener/internal/infrastructure/grpc_server"
	postgres "url-shortener/internal/infrastructure/postgres"

	"github.com/rs/zerolog"
)

func Stop(ctx context.Context, log zerolog.Logger) {
	log.Debug().Msg("Stopping application")

	ctxStop, ctxStopCancel := context.WithTimeout(ctx, 10*time.Second)
	defer ctxStopCancel()

	err := grpc_server.Stop(ctxStop, serverGRPC)
	if err != nil {
		log.Warn().Err(err).Msg("GRPC server was stopped with error")
	} else {
		log.Info().Msg("GRPC server was stopped")
	}

	log.Debug().Msg("Stopping MasterPool")
	postgres.MasterPool.Close()

	log.Debug().Msg("Stopping SlavePool")
	postgres.SlavePool.Close()

	log.Info().Msg("Application stopped")
}
