package link

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"url-shortener/internal/model"
	linkrepo "url-shortener/internal/repository/link"
	linkservice "url-shortener/internal/service/link"
)

func TestRedirect(t *testing.T) {
	const target = "https://example.org/docs?q=Go&lang=ru#intro"
	tests := []struct {
		name   string
		code   string
		err    error
		status int
	}{
		{"found", "aB3dE7x", nil, http.StatusFound},
		{"invalid code", "abc", linkservice.ErrInvalidShortCode, http.StatusBadRequest},
		{"missing link", "abcdefg", fmt.Errorf("lookup: %w", linkrepo.ErrLinkNotFound), http.StatusNotFound},
		{"timeout", "abcdefg", context.DeadlineExceeded, http.StatusServiceUnavailable},
		{"internal error", "abcdefg", errors.New("private database details"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/"+tt.code, nil)
			rec := httptest.NewRecorder()
			calls := 0
			service := &mockService{
				getByShortCodeFunc: func(ctx context.Context, code string) (*model.Link, error) {
					calls++
					if ctx != req.Context() {
						t.Error("service did not receive request context")
					}
					if code != tt.code {
						t.Errorf("code = %q, want %q", code, tt.code)
					}
					if tt.err != nil {
						return nil, tt.err
					}
					return &model.Link{LongURL: target}, nil
				},
			}
			mux := http.NewServeMux()
			mux.HandleFunc("GET /{code}", New(service).Redirect)
			mux.ServeHTTP(rec, req)

			if calls != 1 {
				t.Errorf("GetByShortCode calls = %d, want 1", calls)
			}
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			location := rec.Result().Header.Get("Location")
			if tt.err == nil {
				if location != target {
					t.Errorf("Location = %q, want %q", location, target)
				}
				return
			}
			if location != "" {
				t.Errorf("unexpected redirect to %q", location)
			}
			if want := http.StatusText(tt.status) + "\n"; rec.Body.String() != want {
				t.Errorf("body = %q, want %q", rec.Body.String(), want)
			}
		})
	}
}
