package network

import (
	"net"
	"os"
	"testing"
)

func newTCPError(t *testing.T, op string, syscallName string, err error) *net.OpError {
	t.Helper()

	return &net.OpError{
		Op:  op,
		Net: "tcp",
		Err: &os.SyscallError{
			Syscall: syscallName,
			Err:     err,
		},
	}
}
