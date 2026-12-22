package link

import (
	"errors"

	"golang.org/x/sys/unix"
)

func isConnectionFailure(err error) bool {
	return errors.Is(err, unix.ECONNREFUSED)
}
