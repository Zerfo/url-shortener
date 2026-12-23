package link

import (
	"context"
	"url-shortener/internal/model"
)

type Service interface {
	Create(ctx context.Context, longURL string) (*model.Link, error)
	GetByShortCode(ctx context.Context, shortCode string) (*model.Link, error)
	GetByLongURL(ctx context.Context, longURL string) (*model.Link, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{
		service: service,
	}
}
