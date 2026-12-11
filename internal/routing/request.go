//go:build freebsd

package routing

/*
#include <net/if.h>
*/
import "C"

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/zombocoder/go-freebsd-ifc/internal/constants"
)

// Request is one routing-socket request expressed in netip terms. It is
// the single writer behind the public route Entry API.
//
//   - Type is RTM_ADD, RTM_DELETE or RTM_GET.
//   - Dst is the destination prefix; it is sent masked, with RTF_HOST when
//     it is full length.
//   - Gateway, when valid, is sent as an AF_INET/AF_INET6 gateway with
//     RTF_GATEWAY. When it is the zero Addr and IfIndex is set (ADD or
//     DELETE), the gateway slot carries a sockaddr_dl naming the interface:
//     an interface route, as route(8) -iface writes it.
//   - IfIndex with a valid Gateway is sent as RTA_IFP, binding the egress
//     interface.
//
// RTM_GET sends only RTA_DST and RTA_NETMASK, so the kernel looks up the
// exact prefix rather than the longest match.
type Request struct {
	Type    int
	Dst     netip.Prefix
	Gateway netip.Addr
	IfIndex int
}

var reqSeq atomic.Int32

// rtmAlign is sizeof(long): every sockaddr in a routing message is padded
// to it (SA_SIZE in <net/route.h>).
const rtmAlign = int(unsafe.Sizeof(C.long(0)))

// Build returns the wire form of r with the given sequence number.
func (r Request) Build(seq int32) ([]byte, error) {
	if !r.Dst.IsValid() {
		return nil, errors.New("routing: invalid destination prefix")
	}
	dst := r.Dst.Masked()
	family := int32(constants.AF_INET)
	if dst.Addr().Is6() {
		family = constants.AF_INET6
	}

	flags := int32(constants.RTF_UP | constants.RTF_STATIC)
	if dst.Bits() == dst.Addr().BitLen() {
		flags |= constants.RTF_HOST
	}
	addrs := int32(constants.RTA_DST | constants.RTA_NETMASK)

	var body []byte
	body = appendSockaddrIP(body, dst.Addr())
	switch {
	case r.Type == constants.RTM_GET:
		// lookup by destination and mask only
	case r.Gateway.IsValid():
		addrs |= constants.RTA_GATEWAY
		flags |= constants.RTF_GATEWAY
		body = appendSockaddrIP(body, r.Gateway)
	case r.IfIndex > 0:
		addrs |= constants.RTA_GATEWAY
		body = appendSockaddrDL(body, r.IfIndex)
	case r.Type == constants.RTM_ADD:
		return nil, errors.New("routing: a route with no gateway needs an interface index")
	}
	body = appendSockaddrMask(body, family, dst.Bits())
	if r.Type != constants.RTM_GET && r.Gateway.IsValid() && r.IfIndex > 0 {
		addrs |= constants.RTA_IFP
		body = appendSockaddrDL(body, r.IfIndex)
	}

	hdr := rtMsghdr{
		msglen:  uint16(sizeofRtMsghdr + len(body)),
		version: uint8(constants.RTM_VERSION),
		msgtype: uint8(r.Type),
		index:   uint16(r.IfIndex),
		flags:   flags,
		addrs:   addrs,
		seq:     seq,
	}
	msg := make([]byte, 0, int(hdr.msglen))
	msg = append(msg, hdr.bytes()...)
	return append(msg, body...), nil
}

// openRoutingSocket opens a close-on-exec AF_ROUTE raw socket so a forking
// caller does not leak it into children.
func openRoutingSocket() (int, error) {
	return syscall.Socket(syscall.AF_ROUTE, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, syscall.AF_UNSPEC)
}

// Exchange sends r on a fresh routing socket of the calling process's VNET.
// For RTM_GET it waits for the kernel's reply to this request (matched by
// pid and sequence number) and returns the route it describes. Kernel
// refusals are returned as the raw syscall.Errno so callers can test for
// EEXIST and ESRCH.
func Exchange(r Request) (Route, error) {
	seq := reqSeq.Add(1)
	msg, err := r.Build(seq)
	if err != nil {
		return Route{}, err
	}
	// AF_UNSPEC, not the AF_INET the shared helper uses: the protocol of a
	// routing socket filters which replies it receives, and an AF_INET
	// socket never sees the reply to an IPv6 RTM_GET.
	fd, err := openRoutingSocket()
	if err != nil {
		return Route{}, fmt.Errorf("routing: open routing socket: %w", err)
	}
	defer syscall.Close(fd)
	if r.Type == constants.RTM_GET {
		tv := syscall.Timeval{Sec: 5}
		if err := syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv); err != nil {
			return Route{}, fmt.Errorf("routing: set receive timeout: %w", err)
		}
	}
	n, err := syscall.Write(fd, msg)
	if err != nil {
		return Route{}, err
	}
	if n != len(msg) {
		return Route{}, fmt.Errorf("routing: incomplete write: %d of %d bytes", n, len(msg))
	}
	if r.Type != constants.RTM_GET {
		return Route{}, nil
	}

	pid := int32(os.Getpid())
	buf := make([]byte, 2048)
	for {
		n, err := syscall.Read(fd, buf)
		if err != nil {
			return Route{}, fmt.Errorf("routing: read reply: %w", err)
		}
		if n < sizeofRtMsghdr {
			continue
		}
		hdr := (*rtMsghdr)(unsafe.Pointer(&buf[0]))
		if hdr.version != uint8(constants.RTM_VERSION) || hdr.msgtype != uint8(constants.RTM_GET) ||
			hdr.pid != pid || hdr.seq != seq {
			continue
		}
		if hdr.errno != 0 {
			return Route{}, syscall.Errno(hdr.errno)
		}
		end := int(hdr.msglen)
		if end > n {
			end = n
		}
		rt, ok := parseRoute(hdr, buf[sizeofRtMsghdr:end])
		if !ok {
			return Route{}, errors.New("routing: unparseable RTM_GET reply")
		}
		return rt, nil
	}
}

func appendSockaddrIP(b []byte, a netip.Addr) []byte {
	if a.Is4() {
		v := a.As4()
		sa := make([]byte, syscall.SizeofSockaddrInet4)
		sa[0] = byte(syscall.SizeofSockaddrInet4)
		sa[1] = constants.AF_INET
		copy(sa[4:8], v[:])
		return appendAligned(b, sa)
	}
	v := a.As16()
	sa := make([]byte, syscall.SizeofSockaddrInet6)
	sa[0] = byte(syscall.SizeofSockaddrInet6)
	sa[1] = constants.AF_INET6
	copy(sa[8:24], v[:])
	return appendAligned(b, sa)
}

func appendSockaddrMask(b []byte, family int32, plen int) []byte {
	if family == constants.AF_INET {
		sa := make([]byte, syscall.SizeofSockaddrInet4)
		sa[0] = byte(syscall.SizeofSockaddrInet4)
		sa[1] = constants.AF_INET
		copy(sa[4:8], net.CIDRMask(plen, 32))
		return appendAligned(b, sa)
	}
	sa := make([]byte, syscall.SizeofSockaddrInet6)
	sa[0] = byte(syscall.SizeofSockaddrInet6)
	sa[1] = constants.AF_INET6
	copy(sa[8:24], net.CIDRMask(plen, 128))
	return appendAligned(b, sa)
}

// appendSockaddrDL appends the minimal sockaddr_dl the kernel accepts as a
// link-layer gateway or RTA_IFP: the header up to sdl_data with sdl_index
// set (rtsock.c rebuilds a gateway sockaddr_dl from sdl_index alone).
func appendSockaddrDL(b []byte, ifindex int) []byte {
	const sdlHdrLen = 8 // offsetof(struct sockaddr_dl, sdl_data)
	sa := make([]byte, sdlHdrLen)
	sa[0] = sdlHdrLen
	sa[1] = constants.AF_LINK
	binary.NativeEndian.PutUint16(sa[2:], uint16(ifindex))
	return appendAligned(b, sa)
}

func appendAligned(b, sa []byte) []byte {
	b = append(b, sa...)
	for len(b)%rtmAlign != 0 {
		b = append(b, 0)
	}
	return b
}
