package link

import (
	"context"
	"url-shortener/internal/model"
	"url-shortener/internal/shortcode"
)

func (s *Service) GetByShortCode(ctx context.Context, shortCode string) (*model.Link, error) {
	if !shortcode.IsValid(shortCode) {
		return nil, ErrInvalidShortCode
	}

	return s.repo.GetByShortCode(ctx, shortCode)
}
