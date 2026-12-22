package link

import (
	"context"
	"errors"
	"io"
	"net"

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

	if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
		return true
	}

	return errors.Is(err, pgx.ErrNoRows) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, pgconn.ErrConnClosed) ||
		pgconn.Timeout(err) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		isConnectionRefused(err)
}
