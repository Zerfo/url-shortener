package link

import (
	"context"
	"errors"

	"url-shortener/internal/infrastructure/network"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrLinkNotFound           = errors.New("link not found")
	ErrShortCodeAlreadyExists = errors.New("short code already exists")
	ErrLongURLAlreadyExists   = errors.New("long URL already exists")
)

func shouldFallback(err error) bool {
	if errors.Is(err, context.Canceled) {
		return false
	}

	return errors.Is(err, pgx.ErrNoRows) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, pgconn.ErrConnClosed) ||
		pgconn.Timeout(err) ||
		network.IsConnectionFailure(err)
}
