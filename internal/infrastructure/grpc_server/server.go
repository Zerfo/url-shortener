package grpc_server

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"url-shortener/internal/config"
	"url-shortener/internal/infrastructure/grpc_server/interceptor"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func New(log zerolog.Logger) *grpc.Server {
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Logging(log),
			interceptor.Recovery(log),
		),
	)
	reflection.Register(server)

	return server
}

func Start(server *grpc.Server, log zerolog.Logger) (chan error, error) {
	errCh := make(chan error, 1)

	port, err := strconv.Atoi(os.Getenv(config.EnvListenerGRPCPort))
	if err != nil {
		return nil, fmt.Errorf("parse grpc port: %w", err)
	}

	host := fmt.Sprintf(":%d", port)

	listener, err := net.Listen("tcp", host)
	if err != nil {
		return nil, fmt.Errorf("listen grpc: %w", err)
	}

	log.Info().Msgf("GRPC server listening on %s", host)

	go func() {
		err := server.Serve(listener)
		errCh <- err
	}()

	return errCh, nil
}

func Stop(ctx context.Context, server *grpc.Server) error {
	done := make(chan struct{})

	go func() {
		server.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		server.Stop()
		return ctx.Err()
	}
}
