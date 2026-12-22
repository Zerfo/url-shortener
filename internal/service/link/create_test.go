package link

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"url-shortener/internal/model"
	linkrepo "url-shortener/internal/repository/link"
)

func TestCreateInvalidURL(t *testing.T) {
	mock := &mockRepository{}

	service := New(mock)
	invalidURL := "https://example.com/path with spaces"
	ctx := t.Context()

	result, err := service.Create(ctx, invalidURL)
	if result != nil {
		t.Errorf("Create returned %+v, want nil", result)
	}
	if !errors.Is(err, ErrInvalidURL) {
		t.Errorf("Create error = %v, want %v", err, ErrInvalidURL)
	}
}

func TestCreateSuccess(t *testing.T) {
	mock := &mockRepository{}

	service := New(mock)
	longURL := "https://google.com"
	ctx := t.Context()
	createCalls := 0

	var receivedCode string
	mock.createFunc = func(_ context.Context, receivedURL, code string) (*model.Link, error) {
		createCalls++
		if receivedURL != longURL {
			t.Errorf("repository received %q, want %q", receivedURL, longURL)
		}
		receivedCode = code
		return &model.Link{ID: 1, LongURL: receivedURL, ShortCode: code}, nil
	}

	result, err := service.Create(ctx, longURL)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if result == nil || result.ID != 1 || result.LongURL != longURL {
		t.Fatalf("Create returned %+v, want ID 1 and URL %q", result, longURL)
	}
	if receivedCode == "" || result.ShortCode != receivedCode {
		t.Errorf("returned code %q, want non-empty repository code %q", result.ShortCode, receivedCode)
	}
	if createCalls != 1 {
		t.Errorf("Create calls = %d, want 1", createCalls)
	}
}

func TestCreateExistingURL(t *testing.T) {
	existing := &model.Link{ID: 42, LongURL: "https://example.com", ShortCode: "abc1234"}
	createCalls, readCalls := 0, 0
	mock := &mockRepository{}
	mock.createFunc = func(_ context.Context, _, _ string) (*model.Link, error) {
		createCalls++
		return nil, fmt.Errorf("insert: %w", linkrepo.ErrLongURLAlreadyExists)
	}
	mock.getByLongURLFunc = func(_ context.Context, url string) (*model.Link, error) {
		readCalls++
		if createCalls != 1 || url != existing.LongURL {
			t.Fatalf("unexpected lookup of %q after %d inserts", url, createCalls)
		}
		return existing, nil
	}

	result, err := New(mock).Create(t.Context(), existing.LongURL)
	if err != nil || result == nil || *result != *existing {
		t.Errorf("Create = (%+v, %v), want (%+v, nil)", result, err, existing)
	}
	if createCalls != 1 || readCalls != 1 {
		t.Errorf("inserts = %d, reads = %d, want 1 each", createCalls, readCalls)
	}
}

func TestCreateShortCodeCollision(t *testing.T) {
	calls := 0
	mock := &mockRepository{}
	mock.createFunc = func(_ context.Context, url, code string) (*model.Link, error) {
		calls++
		if calls == 1 {
			return nil, fmt.Errorf("insert: %w", linkrepo.ErrShortCodeAlreadyExists)
		}
		return &model.Link{ID: 2, LongURL: url, ShortCode: code}, nil
	}

	result, err := New(mock).Create(t.Context(), "https://example.com")
	if err != nil || result == nil || result.ID != 2 || calls != 2 {
		t.Errorf("Create = (%+v, %v) after %d calls, want ID 2 after 2 calls", result, err, calls)
	}
}

func TestCreateMaxAttemptsExceeded(t *testing.T) {
	calls := 0
	mock := &mockRepository{}
	mock.createFunc = func(context.Context, string, string) (*model.Link, error) {
		calls++
		if calls > maxCreateAttempts {
			t.Fatalf("more than %d attempts", maxCreateAttempts)
		}
		return nil, linkrepo.ErrShortCodeAlreadyExists
	}

	result, err := New(mock).Create(t.Context(), "https://example.com")
	if result != nil || !errors.Is(err, ErrMaxAttemptsExceeded) {
		t.Errorf("Create = (%+v, %v), want (nil, %v)", result, err, ErrMaxAttemptsExceeded)
	}
	if calls != maxCreateAttempts {
		t.Errorf("Create calls = %d, want %d", calls, maxCreateAttempts)
	}
}

func TestCreateRepositoryError(t *testing.T) {
	writeErr := errors.New("write failed")
	calls := 0
	mock := &mockRepository{}
	mock.createFunc = func(context.Context, string, string) (*model.Link, error) {
		calls++
		return nil, writeErr
	}

	result, err := New(mock).Create(t.Context(), "https://example.com")
	if result != nil || !errors.Is(err, writeErr) || calls != 1 {
		t.Errorf("Create = (%+v, %v) after %d calls, want (nil, %v) after one call", result, err, calls, writeErr)
	}
}

func TestCreateGetByLongURLError(t *testing.T) {
	readErr := errors.New("read failed")
	mock := &mockRepository{}
	mock.createFunc = func(context.Context, string, string) (*model.Link, error) {
		return nil, linkrepo.ErrLongURLAlreadyExists
	}
	mock.getByLongURLFunc = func(context.Context, string) (*model.Link, error) {
		return nil, readErr
	}

	result, err := New(mock).Create(t.Context(), "https://example.com")
	if result != nil || !errors.Is(err, readErr) {
		t.Errorf("Create = (%+v, %v), want (nil, %v)", result, err, readErr)
	}
}
