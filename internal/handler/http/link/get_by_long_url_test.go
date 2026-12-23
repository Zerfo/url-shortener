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

func TestGetByLongURL(t *testing.T) {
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
		{"missing link", testURL, fmt.Errorf("lookup: %w", linkrepo.ErrLinkNotFound), http.StatusNotFound, "link not found"},
		{"deadline", testURL, fmt.Errorf("lookup: %w", context.DeadlineExceeded), http.StatusServiceUnavailable, ""},
		{"internal", testURL, errors.New("private database details"), http.StatusInternalServerError, "internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service.getByLongURLFunc = expectLinkCall(t, tt.input, tt.err)
			path := "/get-by-long-url?long_url=" + url.QueryEscape(tt.input)
			req := httptest.NewRequest(http.MethodGet, path, nil)
			checkAPI(t, handler.GetByLongURL, req, tt.status, tt.message)
		})
	}

	t.Run("missing parameter", func(t *testing.T) {
		service.getByLongURLFunc = func(context.Context, string) (*model.Link, error) {
			t.Fatal("missing query parameter reached service")
			return nil, nil
		}
		req := httptest.NewRequest(http.MethodGet, "/get-by-long-url", nil)
		checkAPI(t, handler.GetByLongURL, req, http.StatusBadRequest, "")
	})
}
