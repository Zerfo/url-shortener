package network

import (
	"golang.org/x/sys/unix"
)

const (
	connectionRefusedErr = unix.ECONNREFUSED
	connectionResetErr   = unix.ECONNRESET
	connectionAbortedErr = unix.ECONNABORTED
)
