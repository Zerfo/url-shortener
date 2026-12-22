package link

import (
	"context"
	pb "url-shortener/gen/urlshortener/v1"
	"url-shortener/internal/model"
)

type Service interface {
	Create(ctx context.Context, longURL string) (*model.Link, error)
	GetByShortCode(ctx context.Context, shortCode string) (*model.Link, error)
	GetByLongURL(ctx context.Context, longURL string) (*model.Link, error)
}

type Handler struct {
	pb.UnimplementedURLShortenerServer
	service Service
}

func New(service Service) *Handler {
	return &Handler{
		service: service,
	}
}
