package link

import (
	"context"
	"url-shortener/internal/model"
)

const getByShortCodeQuery = `
	SELECT id, long_url, short_code, created_at from links WHERE short_code = $1
`

func (r *Repository) GetByShortCode(ctx context.Context, shortCode string) (*model.Link, error) {
	return r.getWithFallback(ctx, getByShortCodeQuery, shortCode)
}
