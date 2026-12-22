package network

import (
	"errors"

	"golang.org/x/sys/unix"
)

func isConnectionSyscallError(err error) bool {
	return errors.Is(err, unix.ECONNREFUSED) ||
		errors.Is(err, unix.ECONNRESET) ||
		errors.Is(err, unix.ECONNABORTED)
}
