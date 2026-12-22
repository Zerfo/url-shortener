package network

import (
	"context"
	"errors"
	"io"
	"net"
)

// IsConnectionFailure reports transport failures. Callers handle context deadlines.
func IsConnectionFailure(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
		return true
	}

	return errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		isConnectionSyscallError(err)
}
