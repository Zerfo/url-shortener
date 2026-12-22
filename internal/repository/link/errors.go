package link

import (
	"context"
	"errors"
	"url-shortener/internal/infrastructure/postgres"

	"github.com/jackc/pgx/v5"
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

	return errors.Is(err, pgx.ErrNoRows) || postgres.IsUnavailable(err)
}
