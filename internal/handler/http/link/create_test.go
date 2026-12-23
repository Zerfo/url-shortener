package link

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"url-shortener/internal/model"
	linkservice "url-shortener/internal/service/link"
)

func TestCreate(t *testing.T) {
	service := &mockService{}
	handler := New(service)

	tests := []struct {
		name    string
		input   string
		err     error
		status  int
		message string
	}{
		{"success", testURL, nil, http.StatusOK, ""},
		{"invalid", "bad-url", linkservice.ErrInvalidURL, http.StatusBadRequest, "invalid URL"},
		{"attempts exhausted", testURL, linkservice.ErrMaxAttemptsExceeded, http.StatusInternalServerError, "internal server error"},
		{"deadline", testURL, fmt.Errorf("lookup: %w", context.DeadlineExceeded), http.StatusServiceUnavailable, ""},
		{"internal", testURL, errors.New("private database details"), http.StatusInternalServerError, "internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service.createFunc = expectLinkCall(t, tt.input, tt.err)
			body := fmt.Sprintf(`{"long_url":%q}`, tt.input)
			req := httptest.NewRequest(http.MethodPost, "/create", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json; charset=utf-8")
			checkAPI(t, handler.Create, req, tt.status, tt.message)
		})
	}

	invalid := []struct {
		name        string
		contentType string
		body        string
		status      int
	}{
		{"empty body", "application/json", "", http.StatusBadRequest},
		{"broken JSON", "application/json", `{"long_url":`, http.StatusBadRequest},
		{"missing URL", "application/json", "{}", http.StatusBadRequest},
		{"wrong type", "application/json", `{"long_url":42}`, http.StatusBadRequest},
		{"trailing JSON", "application/json", `{"long_url":"https://example.org"} {}`, http.StatusBadRequest},
		{"unsupported media", "text/plain", `{"long_url":"https://example.org"}`, http.StatusUnsupportedMediaType},
		{"oversized", "application/json", `{"long_url":"https://example.org/` + strings.Repeat("x", 1<<20) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			service.createFunc = func(context.Context, string) (*model.Link, error) {
				t.Fatal("invalid request reached Create")
				return nil, nil
			}
			req := httptest.NewRequest(http.MethodPost, "/create", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			checkAPI(t, handler.Create, req, tt.status, "")
		})
	}
}
