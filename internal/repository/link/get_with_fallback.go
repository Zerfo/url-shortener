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

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	if errors.Is(slaveErr, pgx.ErrNoRows) {
		masterResult, masterErr := get(ctx, r.master, query, searchValue)
		if masterErr == nil {
			return masterResult, nil
		}

		if errors.Is(masterErr, pgx.ErrNoRows) {
			return nil, ErrLinkNotFound
		}

		return nil, masterErr
	}

	return nil, slaveErr
}
