package link

import (
	"context"
	"url-shortener/internal/model"
)

const getByLongURLQuery = `
	SELECT id, long_url, short_code, created_at from links WHERE long_url = $1
`

func (r *Repository) GetByLongURL(ctx context.Context, longURL string) (*model.Link, error) {
	return r.getWithFallback(ctx, getByLongURLQuery, longURL)
}
