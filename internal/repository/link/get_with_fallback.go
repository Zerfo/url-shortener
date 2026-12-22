package link

import (
	"context"
	"errors"
	"time"
	"url-shortener/internal/model"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) getWithFallback(ctx context.Context, query string, searchValue string) (*model.Link, error) {
	slaveCtx, cancelSlaveCtx := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancelSlaveCtx()

	slaveResult, slaveErr := get(slaveCtx, r.slave, query, searchValue)
	if slaveErr == nil {
		return slaveResult, nil
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	if shouldFallback(slaveErr) {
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
