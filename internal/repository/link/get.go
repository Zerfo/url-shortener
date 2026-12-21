package link

import (
	"context"
	"fmt"
	"url-shortener/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func get(ctx context.Context, pool *pgxpool.Pool, query string, searchValue string) (*model.Link, error) {
	result := &model.Link{}
	err := pool.
		QueryRow(ctx, query, searchValue).
		Scan(&result.ID, &result.LongURL, &result.ShortCode, &result.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("cannot get link: %w", err)
	}

	return result, nil
}
