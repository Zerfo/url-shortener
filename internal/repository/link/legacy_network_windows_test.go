package link

import (
	"errors"

	"golang.org/x/sys/windows"
)

func isConnectionFailure(err error) bool {
	return errors.Is(err, windows.WSAECONNREFUSED) ||
		errors.Is(err, windows.WSAECONNRESET) ||
		errors.Is(err, windows.WSAECONNABORTED)
}
