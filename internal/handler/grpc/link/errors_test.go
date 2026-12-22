package link

import (
	"context"
	"errors"
	"fmt"
	"testing"
	linkrepo "url-shortener/internal/repository/link"
	linkservice "url-shortener/internal/service/link"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestToGRPCError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantCode    codes.Code
		wantMessage string
	}{
		{"nil", nil, codes.OK, ""},

		{"invalid_url", linkservice.ErrInvalidURL, codes.InvalidArgument, "invalid URL"},
		{"invalid_short_code", linkservice.ErrInvalidShortCode, codes.InvalidArgument, "invalid short code"},
		{"link_not_found", linkrepo.ErrLinkNotFound, codes.NotFound, "link not found"},
		{"max_attempts_exceeded", linkservice.ErrMaxAttemptsExceeded, codes.Internal, "failed to generate short code"},
		{"context_canceled", context.Canceled, codes.Canceled, "request canceled"},
		{"deadline_exceeded", context.DeadlineExceeded, codes.DeadlineExceeded, "deadline exceeded"},

		{"unknown_error", errors.New("unknown error"), codes.Internal, "internal server error"},

		{"wrapped_invalid_url", fmt.Errorf("%w", linkservice.ErrInvalidURL), codes.InvalidArgument, "invalid URL"},
		{"wrapped_invalid_short_code", fmt.Errorf("%w", linkservice.ErrInvalidShortCode), codes.InvalidArgument, "invalid short code"},
		{"wrapped_link_not_found", fmt.Errorf("%w", linkrepo.ErrLinkNotFound), codes.NotFound, "link not found"},
		{"wrapped_max_attempts", fmt.Errorf("%w", linkservice.ErrMaxAttemptsExceeded), codes.Internal, "failed to generate short code"},
		{"wrapped_canceled", fmt.Errorf("%w", context.Canceled), codes.Canceled, "request canceled"},
		{"wrapped_deadline", fmt.Errorf("%w", context.DeadlineExceeded), codes.DeadlineExceeded, "deadline exceeded"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := toGRPCError(test.err)
			st := status.Convert(err)

			if st.Code() != test.wantCode {
				t.Errorf("toGRPCError(%v) = %v; want %v", test.err, st.Code(), test.wantCode)
			}
			if st.Message() != test.wantMessage {
				t.Errorf("toGRPCError(%v) = %v; want %v", test.err, st.Message(), test.wantMessage)
			}
		})
	}
}
