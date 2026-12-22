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

func TestGetByShortCodeSuccess(t *testing.T) {
	expectedLink := &model.Link{
		ID:        42,
		LongURL:   "https://example.com",
		ShortCode: "aB3dE12",
		CreatedAt: time.Date(2025, 1, 2, 12, 0, 0, 0, time.UTC),
	}

	mock := &mockRepository{}
	service := New(mock)
	ctx := t.Context()

	mock.getByShortCodeFunc = func(_ context.Context, code string) (*model.Link, error) {
		if code != expectedLink.ShortCode {
			t.Fatalf("repository received %q, want %q", code, expectedLink.ShortCode)
		}
		stored := *expectedLink
		return &stored, nil
	}

	result, err := service.GetByShortCode(ctx, expectedLink.ShortCode)

	if err != nil {
		t.Fatalf("GetByShortCode failed: %v", err)
	}

	if result == nil || *result != *expectedLink {
		t.Errorf("GetByShortCode = %+v, want %+v", result, expectedLink)
	}
}

func TestGetByShortCodeNotFound(t *testing.T) {
	mock := &mockRepository{}
	mock.getByShortCodeFunc = func(context.Context, string) (*model.Link, error) {
		return nil, fmt.Errorf("lookup: %w", linkrepo.ErrLinkNotFound)
	}

	result, err := New(mock).GetByShortCode(t.Context(), "Abc1234")
	if result != nil || !errors.Is(err, linkrepo.ErrLinkNotFound) {
		t.Errorf("GetByShortCode = (%+v, %v), want (nil, %v)", result, err, linkrepo.ErrLinkNotFound)
	}
}

func TestGetByShortCodeRepositoryError(t *testing.T) {
	readErr := errors.New("read failed")
	mock := &mockRepository{}
	mock.getByShortCodeFunc = func(context.Context, string) (*model.Link, error) {
		return nil, readErr
	}

	result, err := New(mock).GetByShortCode(t.Context(), "Abc1234")
	if result != nil || !errors.Is(err, readErr) {
		t.Errorf("GetByShortCode = (%+v, %v), want (nil, %v)", result, err, readErr)
	}
}

func TestGetByShortCodeInvalidCode(t *testing.T) {
	for _, code := range []string{"", "abc123", "abc12345", "abc_123", "abc 123", "я12345", " abc1234 "} {
		t.Run(fmt.Sprintf("%q", code), func(t *testing.T) {
			mock := &mockRepository{}
			mock.getByShortCodeFunc = func(context.Context, string) (*model.Link, error) {
				t.Error("invalid code reached repository")
				return nil, linkrepo.ErrLinkNotFound
			}

			result, err := New(mock).GetByShortCode(t.Context(), code)
			if result != nil || !errors.Is(err, ErrInvalidShortCode) {
				t.Errorf("GetByShortCode(%q) = (%+v, %v), want (nil, %v)", code, result, err, ErrInvalidShortCode)
			}
		})
	}
}

func TestGetByShortCodeContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	mock := &mockRepository{}
	mock.getByShortCodeFunc = func(ctx context.Context, code string) (*model.Link, error) {
		return nil, ctx.Err()
	}

	result, err := New(mock).GetByShortCode(ctx, "Abc1234")
	if result != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("GetByShortCode = (%+v, %v), want (nil, context.Canceled)", result, err)
	}
}

func TestGetByShortCodeCaseSensitive(t *testing.T) {
	links := []model.Link{
		{ID: 1, ShortCode: "Abc1234", LongURL: "https://example.com/one"},
		{ID: 2, ShortCode: "abc1234", LongURL: "https://example.com/two"},
	}
	mock := &mockRepository{}
	mock.getByShortCodeFunc = func(_ context.Context, code string) (*model.Link, error) {
		for _, link := range links {
			if link.ShortCode == code {
				return &link, nil
			}
		}
		return nil, linkrepo.ErrLinkNotFound
	}

	service := New(mock)
	for _, want := range links {
		got, err := service.GetByShortCode(t.Context(), want.ShortCode)
		if err != nil || got == nil || *got != want {
			t.Errorf("GetByShortCode(%q) = (%+v, %v), want (%+v, nil)", want.ShortCode, got, err, want)
		}
	}
}
