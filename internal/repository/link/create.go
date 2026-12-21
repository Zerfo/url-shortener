package link

import (
	"context"
	"errors"
	"fmt"
	"url-shortener/internal/model"

	"github.com/jackc/pgx/v5/pgconn"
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
	if err == nil {
		return result, nil
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		if pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "links_long_url_key":
				return nil, ErrLongURLAlreadyExists
			case "links_short_code_key":
				return nil, ErrShortCodeAlreadyExists
			}
		}
	}

	return nil, fmt.Errorf("cannot create link: %w", err)
}
