package link

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestShouldFallback(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil_error", nil, false},
		{"no_rows", pgx.ErrNoRows, true},
		{"wrapped_no_rows", fmt.Errorf("%w", pgx.ErrNoRows), true},
		{"context_canceled", context.Canceled, false},
		{"deadline_exceeded", context.DeadlineExceeded, true},
		{"connection_closed", pgconn.ErrConnClosed, true},
		{"unknown_error", errors.New("some error"), false},
		{"postgres_syntax_error", &pgconn.PgError{Code: "42601"}, false},
		{"postgres_permission_denied", &pgconn.PgError{Code: "42501"}, false},
		{"wrapped_deadline", fmt.Errorf("%w", context.DeadlineExceeded), true},

		{"eof", io.EOF, true},
		{"unexpected_eof", io.ErrUnexpectedEOF, true},
		{"wrapped_eof", fmt.Errorf("%w", io.EOF), true},
		{"wrapped_unexpected_eof", fmt.Errorf("%w", io.ErrUnexpectedEOF), true},

		{"wrapped_context_canceled", fmt.Errorf("%w", context.Canceled), false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := shouldFallback(test.err)

			if result != test.want {
				t.Errorf("shouldFallback(%v) = %v, want %v", test.err, result, test.want)
			}
		})
	}
}
