package link

import (
	"context"
	"url-shortener/internal/model"
	"url-shortener/internal/urlvalidator"
)

func (s *Service) GetByLongURL(ctx context.Context, longURL string) (*model.Link, error) {
	if !urlvalidator.IsValid(longURL) {
		return nil, ErrInvalidURL
	}

	return s.repo.GetByLongURL(ctx, longURL)
}
