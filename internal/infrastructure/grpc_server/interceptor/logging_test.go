package interceptor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestLogLevel(t *testing.T) {
	tests := []struct {
		name     string
		err      codes.Code
		wantCode zerolog.Level
	}{
		{"ok", codes.OK, zerolog.InfoLevel},
		{"canceled", codes.Canceled, zerolog.InfoLevel},

		{"invalid_argument", codes.InvalidArgument, zerolog.WarnLevel},
		{"not_found", codes.NotFound, zerolog.WarnLevel},
		{"already_exists", codes.AlreadyExists, zerolog.WarnLevel},
		{"deadline_exceeded", codes.DeadlineExceeded, zerolog.WarnLevel},
		{"unauthenticated", codes.Unauthenticated, zerolog.WarnLevel},
		{"permission_denied", codes.PermissionDenied, zerolog.WarnLevel},
		{"resource_exhausted", codes.ResourceExhausted, zerolog.WarnLevel},
		{"failed_precondition", codes.FailedPrecondition, zerolog.WarnLevel},
		{"out_of_range", codes.OutOfRange, zerolog.WarnLevel},
		{"aborted", codes.Aborted, zerolog.WarnLevel},

		{"internal", codes.Internal, zerolog.ErrorLevel},
		{"unavailable", codes.Unavailable, zerolog.ErrorLevel},
		{"unknown", codes.Unknown, zerolog.ErrorLevel},
		{"data_loss", codes.DataLoss, zerolog.ErrorLevel},
		{"unimplemented", codes.Unimplemented, zerolog.ErrorLevel},

		{"unexpected_code", codes.Code(999), zerolog.ErrorLevel},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := logLevel(test.err)

			if result != test.wantCode {
				t.Errorf("logLevel(%q) = %v, want %v", test.err, result, test.wantCode)
			}
		})
	}
}

func TestLogging(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		wantCode  string
		wantLevel string
	}{
		{"success", nil, "OK", "info"},
		{"invalid_argument", status.Error(codes.InvalidArgument, "invalid URL"), "InvalidArgument", "warn"},
		{"not_found", status.Error(codes.NotFound, "link not found"), "NotFound", "warn"},
		{"internal", status.Error(codes.Internal, "internal error"), "Internal", "error"},
		{"plain_error", errors.New("unexpected failure"), "Unknown", "error"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var buf bytes.Buffer
			intercept := Logging(zerolog.New(&buf))
			ctx := t.Context()
			req := &struct{ URL string }{"https://example.com"}
			info := &grpc.UnaryServerInfo{FullMethod: "/url_shortener.v1.URLShortener/Create"}
			var wantResp any
			if test.err == nil {
				wantResp = &struct{ Code string }{"Ab3xY7k"}
			}

			calls := 0
			handler := func(gotCtx context.Context, gotReq any) (any, error) {
				calls++
				if gotCtx != ctx || gotReq != req {
					t.Error("handler did not receive the original context and request")
				}
				return wantResp, test.err
			}

			resp, err := intercept(ctx, req, info, handler)
			if calls != 1 {
				t.Errorf("handler called %d times, want 1", calls)
			}
			if resp != wantResp || err != test.err {
				t.Errorf("interceptor changed handler result: got (%v, %v), want (%v, %v)", resp, err, wantResp, test.err)
			}

			var entry struct {
				Level      string   `json:"level"`
				Method     string   `json:"method"`
				Code       string   `json:"code"`
				DurationMS *float64 `json:"duration_ms"`
				Message    string   `json:"message"`
			}
			if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
				t.Fatalf("expected one JSON log entry, got %q: %v", buf.String(), err)
			}
			if entry.Level != test.wantLevel || entry.Code != test.wantCode {
				t.Errorf("got level=%q code=%q, want level=%q code=%q", entry.Level, entry.Code, test.wantLevel, test.wantCode)
			}
			if entry.Method != info.FullMethod || entry.Message != "gRPC request completed" {
				t.Errorf("unexpected method or message in %s", buf.String())
			}
			if entry.DurationMS == nil || *entry.DurationMS < 0 {
				t.Errorf("missing or invalid duration_ms in %s", buf.String())
			}
		})
	}
}
