package app

import (
	"context"
	"fmt"
	"url-shortener/internal/infrastructure/grpc_server"
	postgres "url-shortener/internal/infrastructure/postgres"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
)

var server *grpc.Server

func Initialize(ctx context.Context, log zerolog.Logger) (err error) {
	log.Debug().Msg("Initializing application")

	log.Debug().Msg("Initializing postgres")
	err = postgres.Initialize(ctx)
	if err != nil {
		return fmt.Errorf("initialize postgres: %w", err)
	}

	log.Debug().Msg("Initializing gRPC server")
	server = grpc_server.New(log)

	log.Debug().Msg("Registering gRPC handlers")
	registerGRPCHandlers(server)

	log.Debug().Msg("Application initialized")

	return nil
}
