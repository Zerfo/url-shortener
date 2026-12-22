package link

import (
	"context"
	"url-shortener/internal/model"
)

type Repository interface {
	Create(ctx context.Context, longURL string, shortCode string) (*model.Link, error)
	GetByLongURL(ctx context.Context, longURL string) (*model.Link, error)
	GetByShortCode(ctx context.Context, shortCode string) (*model.Link, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
