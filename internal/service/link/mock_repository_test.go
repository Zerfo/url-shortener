package link

import (
	"context"
	"url-shortener/internal/model"
)

type mockRepository struct {
	createFunc         func(ctx context.Context, longURL string, shortCode string) (*model.Link, error)
	getByLongURLFunc   func(ctx context.Context, longURL string) (*model.Link, error)
	getByShortCodeFunc func(ctx context.Context, shortCode string) (*model.Link, error)
}

func (m *mockRepository) Create(ctx context.Context, longURL string, shortCode string) (*model.Link, error) {
	if m.createFunc == nil {
		panic("unexpected call to Create")
	}

	return m.createFunc(ctx, longURL, shortCode)
}

func (m *mockRepository) GetByLongURL(ctx context.Context, longURL string) (*model.Link, error) {
	if m.getByLongURLFunc == nil {
		panic("unexpected call to GetByLongURL")
	}

	return m.getByLongURLFunc(ctx, longURL)
}

func (m *mockRepository) GetByShortCode(ctx context.Context, shortCode string) (*model.Link, error) {
	if m.getByShortCodeFunc == nil {
		panic("unexpected call to GetByShortCode")
	}

	return m.getByShortCodeFunc(ctx, shortCode)
}
