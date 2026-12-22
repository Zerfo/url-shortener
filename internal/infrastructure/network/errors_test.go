package network

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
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

func TestIsConnectionFailure(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil_error", nil, false},
		{"context_canceled", context.Canceled, false},
		{"deadline_exceeded", context.DeadlineExceeded, false},
		{"unknown_error", errors.New("some error"), false},
		{"wrapped_deadline", fmt.Errorf("%w", context.DeadlineExceeded), false},

		{"eof", io.EOF, true},
		{"unexpected_eof", io.ErrUnexpectedEOF, true},
		{"wrapped_eof", fmt.Errorf("%w", io.EOF), true},
		{"wrapped_unexpected_eof", fmt.Errorf("%w", io.ErrUnexpectedEOF), true},

		{"network_timeout", &mockNetError{timeout: true}, true},
		{"network_without_timeout", &mockNetError{timeout: false}, false},
		{"wrapped_network_timeout", fmt.Errorf("%w", &mockNetError{timeout: true}), true},
		{"wrapped_context_canceled", fmt.Errorf("%w", context.Canceled), false},

		{"tcp_connection_refused", newTCPError(t, "dial", "connect", connectionRefusedErr), true},
		{"tcp_connection_reset", newTCPError(t, "read", "read", connectionResetErr), true},
		{"tcp_connection_aborted", newTCPError(t, "write", "write", connectionAbortedErr), true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := IsConnectionFailure(test.err)

			if result != test.want {
				t.Errorf("IsConnectionFailure(%v) = %v, want %v", test.err, result, test.want)
			}
		})
	}
}
