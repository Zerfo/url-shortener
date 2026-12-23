package http_server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
	"url-shortener/internal/config"

	"github.com/rs/zerolog"
)

func New(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func Start(server *http.Server, log zerolog.Logger) (chan error, error) {
	errCh := make(chan error, 1)

	port, err := strconv.Atoi(os.Getenv(config.EnvListenerHTTPPort))
	if err != nil {
		return nil, fmt.Errorf("parse http port: %w", err)
	}

	host := fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", host)
	if err != nil {
		return nil, fmt.Errorf("listen http: %w", err)
	}

	log.Info().Msgf("HTTP server listening on %s", host)

	go func() {
		err := server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()

	return errCh, nil
}

func Stop(ctx context.Context, server *http.Server) error {
	errShutdown := server.Shutdown(ctx)
	if errShutdown != nil {
		errClose := server.Close()

		return errors.Join(errShutdown, errClose)
	}

	return nil
}
