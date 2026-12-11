//go:build freebsd

package syscall

import (
	"syscall"
	"testing"
)

func assertCloexec(t *testing.T, fd int) {
	t.Helper()
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
	if errno != 0 {
		t.Fatalf("fcntl(F_GETFD): %v", errno)
	}
	if flags&syscall.FD_CLOEXEC == 0 {
		t.Fatalf("fd %d is not close-on-exec (flags=%#x)", fd, flags)
	}
}

func TestSocketsAreCloseOnExec(t *testing.T) {
	cases := []struct {
		name string
		open func() (Socket, error)
	}{
		{"inet", CreateInetSocket},
		{"inet6", CreateInet6Socket},
		{"route", CreateRouteSocket},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, err := c.open()
			if err != nil {
				t.Skipf("cannot create socket here: %v", err)
			}
			defer s.Close()
			assertCloexec(t, int(s))
		})
	}
}
