package app

import (
	"context"
	"sync"
	"time"
	"url-shortener/internal/infrastructure/grpc_server"
	"url-shortener/internal/infrastructure/http_server"
	postgres "url-shortener/internal/infrastructure/postgres"

	"github.com/rs/zerolog"
)

func Stop(ctx context.Context, log zerolog.Logger) {
	log.Debug().Msg("Stopping application")

	var wg sync.WaitGroup

	ctxStopGRPC, ctxStopGRPCCancel := context.WithTimeout(ctx, 10*time.Second)
	defer ctxStopGRPCCancel()
	ctxStopHTTP, ctxStopHTTPCancel := context.WithTimeout(ctx, 10*time.Second)
	defer ctxStopHTTPCancel()

	wg.Go(func() {
		errStopGRPC := grpc_server.Stop(ctxStopGRPC, serverGRPC)
		if errStopGRPC != nil {
			log.Warn().Err(errStopGRPC).Msg("GRPC server was stopped with error")
		} else {
			log.Info().Msg("GRPC server was stopped")
		}
	})

	wg.Go(func() {
		errStopHTTP := http_server.Stop(ctxStopHTTP, serverHTTP)
		if errStopHTTP != nil {
			log.Warn().Err(errStopHTTP).Msg("HTTP server was stopped with error")
		} else {
			log.Info().Msg("HTTP server was stopped")
		}
	})

	wg.Wait()

	log.Debug().Msg("Stopping MasterPool")
	postgres.MasterPool.Close()

	log.Debug().Msg("Stopping SlavePool")
	postgres.SlavePool.Close()

	log.Info().Msg("Application stopped")
}
