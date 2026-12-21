package link

import (
	"context"
	"fmt"
	"url-shortener/internal/model"
)

const createQuery = `
    INSERT INTO links (long_url, short_code)
    VALUES ($1, $2)
    RETURNING id, long_url, short_code, created_at
`

func (r *Repository) Create(ctx context.Context, longURL string, shortCode string) (*model.Link, error) {
	result := &model.Link{}

	err := r.master.
		QueryRow(ctx, createQuery, longURL, shortCode).
		Scan(&result.ID, &result.LongURL, &result.ShortCode, &result.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("cannot create link: %w", err)
	}

	return result, nil
}
