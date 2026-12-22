package network

import (
	"errors"

	"golang.org/x/sys/windows"
)

func isConnectionSyscallError(err error) bool {
	return errors.Is(err, windows.WSAECONNREFUSED) ||
		errors.Is(err, windows.WSAECONNRESET) ||
		errors.Is(err, windows.WSAECONNABORTED)
}
