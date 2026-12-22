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

type mockNetError struct {
	timeout bool
}

func (m *mockNetError) Error() string {
	return "mock net error"
}
func (m *mockNetError) Timeout() bool {
	return m.timeout
}
func (m *mockNetError) Temporary() bool {
	return false
}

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

		{"network_timeout", &mockNetError{timeout: true}, true},
		{"network_without_timeout", &mockNetError{timeout: false}, false},
		{"wrapped_network_timeout", fmt.Errorf("%w", &mockNetError{timeout: true}), true},
		{"wrapped_context_canceled", fmt.Errorf("%w", context.Canceled), false},

		{"connection_refused", connectionRefusedErr, true},
		{"wrapped_connection_refused", fmt.Errorf("%w", connectionRefusedErr), true},

		{"tcp_connection_refused", newTCPError(t, "dial", "connect", connectionRefusedErr), true},
		{"wrapped_tcp_connection_refused", fmt.Errorf("%w", newTCPError(t, "dial", "connect", connectionRefusedErr)), true},
		{"tcp_connection_reset", newTCPError(t, "read", "read", connectionResetErr), true},
		{"wrapped_tcp_connection_reset", fmt.Errorf("%w", newTCPError(t, "read", "read", connectionResetErr)), true},
		{"tcp_connection_aborted", newTCPError(t, "write", "write", connectionAbortedErr), true},
		{"wrapped_tcp_connection_aborted", fmt.Errorf("%w", newTCPError(t, "write", "write", connectionAbortedErr)), true},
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
