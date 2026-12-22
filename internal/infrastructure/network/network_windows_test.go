package network

import "golang.org/x/sys/windows"

const (
	connectionRefusedErr = windows.WSAECONNREFUSED
	connectionResetErr   = windows.WSAECONNRESET
	connectionAbortedErr = windows.WSAECONNABORTED
)
