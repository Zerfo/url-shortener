package link

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
	"url-shortener/internal/model"
	linkrepo "url-shortener/internal/repository/link"
)

func TestGetByLongURLSuccess(t *testing.T) {
	expectedLink := &model.Link{
		ID:        42,
		LongURL:   "https://example.com",
		ShortCode: "aB3dE12",
		CreatedAt: time.Date(2025, 1, 2, 12, 0, 0, 0, time.UTC),
	}

	mock := &mockRepository{}
	service := New(mock)
	ctx := t.Context()

	mock.getByLongURLFunc = func(_ context.Context, url string) (*model.Link, error) {
		if url != expectedLink.LongURL {
			t.Fatalf("repository received %q, want %q", url, expectedLink.LongURL)
		}
		stored := *expectedLink
		return &stored, nil
	}

	result, err := service.GetByLongURL(ctx, expectedLink.LongURL)

	if err != nil {
		t.Fatalf("GetByLongURL failed: %v", err)
	}

	if result == nil || *result != *expectedLink {
		t.Errorf("GetByLongURL = %+v, want %+v", result, expectedLink)
	}
}

func TestGetByLongURLNotFound(t *testing.T) {
	mock := &mockRepository{}
	mock.getByLongURLFunc = func(context.Context, string) (*model.Link, error) {
		return nil, fmt.Errorf("lookup: %w", linkrepo.ErrLinkNotFound)
	}

	result, err := New(mock).GetByLongURL(t.Context(), "https://example.com")
	if result != nil || !errors.Is(err, linkrepo.ErrLinkNotFound) {
		t.Errorf("GetByLongURL = (%+v, %v), want (nil, %v)", result, err, linkrepo.ErrLinkNotFound)
	}
}

func TestGetByLongURLRepositoryError(t *testing.T) {
	readErr := errors.New("read failed")
	mock := &mockRepository{}
	mock.getByLongURLFunc = func(context.Context, string) (*model.Link, error) {
		return nil, readErr
	}

	result, err := New(mock).GetByLongURL(t.Context(), "https://example.com")
	if result != nil || !errors.Is(err, readErr) {
		t.Errorf("GetByLongURL = (%+v, %v), want (nil, %v)", result, err, readErr)
	}
}

func TestGetByLongURLInvalidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want error
	}{
		{"empty string", "", ErrInvalidURL},
		{"missing scheme", "example.com", ErrInvalidURL},
		{"unsupported scheme", "ftp://example.com", ErrInvalidURL},
		{"missing host", "https://", ErrInvalidURL},
		{"space", "https://example.com/a b", ErrInvalidURL},
		{"invalid port", "https://example.com:99999", ErrInvalidURL},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mock := &mockRepository{}
			mock.getByLongURLFunc = func(context.Context, string) (*model.Link, error) {
				t.Errorf("invalid URL %q reached repository", test.url)
				return nil, linkrepo.ErrLinkNotFound
			}

			result, err := New(mock).GetByLongURL(t.Context(), test.url)
			if result != nil || !errors.Is(err, test.want) {
				t.Errorf("GetByLongURL(%q) = (%+v, %v), want (nil, %v)", test.url, result, err, test.want)
			}
		})
	}
}

func TestGetByLongURLContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	mock := &mockRepository{}
	mock.getByLongURLFunc = func(ctx context.Context, url string) (*model.Link, error) {
		return nil, ctx.Err()
	}

	result, err := New(mock).GetByLongURL(ctx, "https://example.com")
	if result != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("GetByLongURL = (%+v, %v), want (nil, context.Canceled)", result, err)
	}
}

func TestGetByLongURLExactMatch(t *testing.T) {
	links := []model.Link{
		{ID: 1, LongURL: "https://example.com/Product", ShortCode: "abc1234"},
		{ID: 2, LongURL: "https://example.com/product", ShortCode: "def5678"},
		{ID: 3, LongURL: "https://example.com/product?id=1", ShortCode: "ghi9012"},
		{ID: 4, LongURL: "https://example.com/product?id=2", ShortCode: "jkl3456"},
		{ID: 5, LongURL: "https://example.com/product/", ShortCode: "mno7890"},
	}
	byURL := make(map[string]model.Link, len(links))
	for _, link := range links {
		byURL[link.LongURL] = link
	}

	mock := &mockRepository{}
	mock.getByLongURLFunc = func(_ context.Context, url string) (*model.Link, error) {
		link, ok := byURL[url]
		if !ok {
			return nil, linkrepo.ErrLinkNotFound
		}
		return &link, nil
	}

	service := New(mock)
	for _, want := range links {
		got, err := service.GetByLongURL(t.Context(), want.LongURL)
		if err != nil || got == nil || *got != want {
			t.Errorf("GetByLongURL(%q) = (%+v, %v), want (%+v, nil)", want.LongURL, got, err, want)
		}
	}
}
