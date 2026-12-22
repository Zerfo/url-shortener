package link

import (
	"errors"

	"golang.org/x/sys/unix"
)

func isConnectionFailure(err error) bool {
	return errors.Is(err, unix.ECONNREFUSED) ||
		errors.Is(err, unix.ECONNRESET) ||
		errors.Is(err, unix.ECONNABORTED)
}
