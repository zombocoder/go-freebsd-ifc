//go:build freebsd

package routing

import (
	"syscall"
	"testing"
)

func TestOpenRoutingSocketIsCloseOnExec(t *testing.T) {
	fd, err := openRoutingSocket()
	if err != nil {
		t.Skipf("cannot open routing socket here: %v", err)
	}
	defer syscall.Close(fd)
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
	if errno != 0 {
		t.Fatalf("fcntl(F_GETFD): %v", errno)
	}
	if flags&syscall.FD_CLOEXEC == 0 {
		t.Fatalf("routing socket is not close-on-exec (flags=%#x)", flags)
	}
}
