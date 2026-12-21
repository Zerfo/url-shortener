package link

import (
	"context"
	"errors"
	"url-shortener/internal/model"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) getWithFallback(ctx context.Context, query string, searchValue string) (*model.Link, error) {
	slaveResult, slaveErr := get(ctx, r.slave, query, searchValue)
	if slaveErr == nil {
		return slaveResult, nil
	}

	if errors.Is(slaveErr, pgx.ErrNoRows) {
		return get(ctx, r.master, query, searchValue)
	}

	return nil, slaveErr
}
