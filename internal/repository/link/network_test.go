package link

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
)

func TestIsConnectionRefused(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil_error", nil, false},
		{"connection_refused", connectionRefusedErr, true},
		{"wrapped_connection_refused", fmt.Errorf("%w", connectionRefusedErr), true},
		{"unknown_error", errors.New("unknown error"), false},
		{"context_canceled", context.Canceled, false},
		{"deadline_exceeded", context.DeadlineExceeded, false},
		{"eof", io.EOF, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := isConnectionRefused(test.err)

			if result != test.want {
				t.Errorf("isConnectionRefused(%v) = %v, want %v", test.err, result, test.want)
			}
		})
	}
}
