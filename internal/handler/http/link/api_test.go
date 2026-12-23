package link

import (
	"context"
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
	"url-shortener/internal/model"
)

const (
	testCode = "aB3dE7x"
	testURL  = "https://example.org/docs?q=Go+HTTP&lang=ru#intro"
)

type requestKey struct{}

func expectLinkCall(t *testing.T, want string, serviceErr error) func(context.Context, string) (*model.Link, error) {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("service calls = %d, want 1", calls)
		}
	})
	return func(ctx context.Context, got string) (*model.Link, error) {
		calls++
		if ctx.Value(requestKey{}) != t.Name() {
			t.Error("service lost request context")
		}
		if got != want {
			t.Errorf("service argument = %q, want %q", got, want)
		}
		if serviceErr != nil {
			return nil, serviceErr
		}
		return &model.Link{
			ID:        42,
			ShortCode: testCode,
			LongURL:   testURL,
			CreatedAt: time.Date(2026, 12, 23, 12, 30, 0, 0, time.UTC),
		}, nil
	}
}

func checkAPI(t *testing.T, handler http.HandlerFunc, req *http.Request, status int, message string) {
	t.Helper()
	rec := httptest.NewRecorder()
	ctx := context.WithValue(req.Context(), requestKey{}, t.Name())
	handler(rec, req.WithContext(ctx))
	res := rec.Result()
	defer res.Body.Close()
	if res.StatusCode != status {
		t.Errorf("status = %d, want %d", res.StatusCode, status)
	}
	if location := res.Header.Get("Location"); location != "" {
		t.Errorf("unexpected redirect to %q", location)
	}
	kind, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if err != nil || kind != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", res.Header.Get("Content-Type"))
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("expected JSON object, got %q: %v", rec.Body.String(), err)
	}
	if status != http.StatusOK {
		msg, ok := got["error"].(string)
		if !ok || msg == "" || len(got) != 1 || (message != "" && msg != message) {
			t.Errorf("unexpected error response %s (expected error message %q)", rec.Body.String(), message)
		}
		return
	}
	want := map[string]any{
		"id":         float64(42),
		"short_code": testCode,
		"long_url":   testURL,
		"created_at": "2026-12-23T12:30:00Z",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("response = %v, want %v", got, want)
	}
}
