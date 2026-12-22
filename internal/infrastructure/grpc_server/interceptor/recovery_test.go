package interceptor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRecovery(t *testing.T) {
	tests := []struct {
		name string
		resp any
		err  error
	}{
		{"success", &struct{ Code string }{"Ab3xY7k"}, nil},
		{"plain_error", nil, errors.New("unexpected failure")},
		{"not_found", nil, status.Error(codes.NotFound, "link not found")},
		{"invalid_argument", nil, status.Error(codes.InvalidArgument, "invalid URL")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var buf bytes.Buffer
			intercept := Recovery(zerolog.New(&buf))
			ctx := t.Context()
			req := &struct{ URL string }{"https://example.com"}
			info := &grpc.UnaryServerInfo{FullMethod: "/url_shortener.v1.URLShortener/Create"}
			calls := 0
			handler := func(gotCtx context.Context, gotReq any) (any, error) {
				calls++
				if gotCtx != ctx || gotReq != req {
					t.Error("handler did not receive the original context and request")
				}
				return test.resp, test.err
			}

			resp, err := intercept(ctx, req, info, handler)
			if calls != 1 {
				t.Errorf("handler called %d times, want 1", calls)
			}
			if resp != test.resp || err != test.err {
				t.Errorf("got (%v, %v), want (%v, %v)", resp, err, test.resp, test.err)
			}
			if buf.Len() != 0 {
				t.Errorf("unexpected recovery log: %s", buf.String())
			}
		})
	}
}

func TestRecovery_Panic(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{"string", "private panic details"},
		{"integer", 123},
		{"boolean", true},
		{"error", errors.New("private error details")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var buf bytes.Buffer
			intercept := Recovery(zerolog.New(&buf))
			info := &grpc.UnaryServerInfo{FullMethod: "/url_shortener.v1.URLShortener/GetByShortCode"}
			calls := 0
			handler := func(context.Context, any) (any, error) {
				calls++
				panic(test.value)
			}

			resp, err := intercept(t.Context(), nil, info, handler)
			if calls != 1 {
				t.Errorf("handler called %d times, want 1", calls)
			}
			if resp != nil {
				t.Errorf("got response %v, want nil", resp)
			}
			st := status.Convert(err)
			if st.Code() != codes.Internal || st.Message() != "internal server error" {
				t.Errorf("got %v, want Internal with a generic message", err)
			}

			var entry struct {
				Level     string `json:"level"`
				Method    string `json:"method"`
				PanicType string `json:"panic_type"`
				Stack     string `json:"stack"`
				Message   string `json:"message"`
			}
			if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
				t.Fatalf("expected one JSON log entry: %v", err)
			}
			if entry.Level != "error" || entry.Method != info.FullMethod || entry.Message != "gRPC panic recovered" {
				t.Errorf("unexpected recovery log: %s", buf.String())
			}
			if want := fmt.Sprintf("%T", test.value); entry.PanicType != want {
				t.Errorf("panic_type = %q, want %q", entry.PanicType, want)
			}
			if entry.Stack == "" {
				t.Error("missing stack trace")
			}
		})
	}
}
