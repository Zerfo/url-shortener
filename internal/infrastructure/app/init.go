package app

import (
	"context"
	"fmt"
	"url-shortener/internal/infrastructure/grpc_server"
	postgres "url-shortener/internal/infrastructure/postgres"
	linkrepo "url-shortener/internal/repository/link"
	linkservice "url-shortener/internal/service/link"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
)

var serverGRPC *grpc.Server

func Initialize(ctx context.Context, log zerolog.Logger) (err error) {
	log.Debug().Msg("Initializing application")

	log.Debug().Msg("Initializing postgres")
	err = postgres.Initialize(ctx)
	if err != nil {
		return fmt.Errorf("initialize postgres: %w", err)
	}

	log.Debug().Msg("Initializing gRPC server")
	serverGRPC = grpc_server.New(log)

	repo := linkrepo.New(postgres.MasterPool, postgres.SlavePool)
	service := linkservice.New(repo)

	log.Debug().Msg("Registering gRPC handlers")
	registerGRPCHandlers(serverGRPC, service)

	log.Debug().Msg("Application initialized")

	return nil
}
