package link

import (
	"context"
	"errors"
	"fmt"
	"url-shortener/internal/model"
	linkrepo "url-shortener/internal/repository/link"
	"url-shortener/internal/shortcode"
	"url-shortener/internal/urlvalidator"
)

const maxCreateAttempts = 5

func (s *Service) Create(ctx context.Context, longURL string) (*model.Link, error) {
	if !urlvalidator.IsValid(longURL) {
		return nil, ErrInvalidURL
	}

	for range maxCreateAttempts {
		code, err := shortcode.Generate()
		if err != nil {
			return nil, fmt.Errorf("code generation error: %w", err)
		}

		createdLink, err := s.repo.Create(ctx, longURL, code)
		if err == nil {
			return createdLink, nil
		}

		if errors.Is(err, linkrepo.ErrShortCodeAlreadyExists) {
			continue
		}

		if errors.Is(err, linkrepo.ErrLongURLAlreadyExists) {
			return s.repo.GetByLongURL(ctx, longURL)
		}

		return nil, err
	}

	return nil, ErrMaxAttemptsExceeded
}
