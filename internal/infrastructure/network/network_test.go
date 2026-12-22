package network

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
)

func TestIsConnectionSyscallError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil_error", nil, false},

		{"connection_refused", connectionRefusedErr, true},
		{"wrapped_connection_refused", fmt.Errorf("%w", connectionRefusedErr), true},
		{"connection_reset", connectionResetErr, true},
		{"wrapped_connection_reset", fmt.Errorf("%w", connectionResetErr), true},
		{"connection_aborted", connectionAbortedErr, true},
		{"wrapped_connection_aborted", fmt.Errorf("%w", connectionAbortedErr), true},

		{"unknown_error", errors.New("unknown error"), false},
		{"context_canceled", context.Canceled, false},
		{"deadline_exceeded", context.DeadlineExceeded, false},
		{"eof", io.EOF, false},

		{"tcp_connection_refused", newTCPError(t, "dial", "connect", connectionRefusedErr), true},
		{"wrapped_tcp_connection_refused", fmt.Errorf("%w", newTCPError(t, "dial", "connect", connectionRefusedErr)), true},
		{"tcp_connection_reset", newTCPError(t, "read", "read", connectionResetErr), true},
		{"wrapped_tcp_connection_reset", fmt.Errorf("%w", newTCPError(t, "read", "read", connectionResetErr)), true},
		{"tcp_connection_aborted", newTCPError(t, "write", "write", connectionAbortedErr), true},
		{"wrapped_tcp_connection_aborted", fmt.Errorf("%w", newTCPError(t, "write", "write", connectionAbortedErr)), true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := isConnectionSyscallError(test.err)

			if result != test.want {
				t.Errorf("isConnectionSyscallError(%v) = %v, want %v", test.err, result, test.want)
			}
		})
	}
}
