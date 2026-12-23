package link

import (
	"context"
	"url-shortener/internal/model"
)

type mockService struct {
	createFunc         func(context.Context, string) (*model.Link, error)
	getByShortCodeFunc func(context.Context, string) (*model.Link, error)
	getByLongURLFunc   func(context.Context, string) (*model.Link, error)
}

var _ Service = (*mockService)(nil)

func (m *mockService) Create(ctx context.Context, longURL string) (*model.Link, error) {
	if m.createFunc == nil {
		panic("unexpected call to Create")
	}
	return m.createFunc(ctx, longURL)
}

func (m *mockService) GetByLongURL(ctx context.Context, longURL string) (*model.Link, error) {
	if m.getByLongURLFunc == nil {
		panic("unexpected call to GetByLongURL")
	}
	return m.getByLongURLFunc(ctx, longURL)
}

func (m *mockService) GetByShortCode(ctx context.Context, code string) (*model.Link, error) {
	if m.getByShortCodeFunc == nil {
		panic("unexpected call to GetByShortCode")
	}
	return m.getByShortCodeFunc(ctx, code)
}
