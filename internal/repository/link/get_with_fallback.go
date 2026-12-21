package link

import (
	"context"
	"url-shortener/internal/model"
)

func (r *Repository) getWithFallback(ctx context.Context, query string, searchValue string) (*model.Link, error) {
	result, err := get(ctx, r.slave, query, searchValue)
	if err != nil {
		return get(ctx, r.master, query, searchValue)
	}

	return result, nil
}
