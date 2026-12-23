package link

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"url-shortener/internal/model"
	linkrepo "url-shortener/internal/repository/link"
	linkservice "url-shortener/internal/service/link"
)

func TestGetByShortCode(t *testing.T) {
	service := &mockService{}
	handler := New(service)

	tests := []struct {
		name    string
		input   string
		err     error
		status  int
		message string
	}{
		{"success", testCode, nil, http.StatusOK, ""},
		{"invalid", "abc", linkservice.ErrInvalidShortCode, http.StatusBadRequest, "invalid short code"},
		{"missing link", testCode, fmt.Errorf("lookup: %w", linkrepo.ErrLinkNotFound), http.StatusNotFound, "link not found"},
		{"deadline", testCode, fmt.Errorf("lookup: %w", context.DeadlineExceeded), http.StatusServiceUnavailable, ""},
		{"internal", testCode, errors.New("private database details"), http.StatusInternalServerError, "internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service.getByShortCodeFunc = expectLinkCall(t, tt.input, tt.err)
			path := "/get-by-short-code?short_code=" + url.QueryEscape(tt.input)
			req := httptest.NewRequest(http.MethodGet, path, nil)
			checkAPI(t, handler.GetByShortCode, req, tt.status, tt.message)
		})
	}

	t.Run("missing parameter", func(t *testing.T) {
		service.getByShortCodeFunc = func(context.Context, string) (*model.Link, error) {
			t.Fatal("missing query parameter reached service")
			return nil, nil
		}
		req := httptest.NewRequest(http.MethodGet, "/get-by-short-code", nil)
		checkAPI(t, handler.GetByShortCode, req, http.StatusBadRequest, "")
	})
}
