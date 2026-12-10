//go:build freebsd

package routing

import (
	"encoding/binary"
	"net/netip"
	"testing"
	"unsafe"

	"github.com/zombocoder/go-freebsd-ifc/internal/constants"
)

func header(t *testing.T, msg []byte) *rtMsghdr {
	t.Helper()
	if len(msg) < sizeofRtMsghdr {
		t.Fatalf("message shorter than rt_msghdr: %d", len(msg))
	}
	h := (*rtMsghdr)(unsafe.Pointer(&msg[0]))
	if int(h.msglen) != len(msg) {
		t.Fatalf("rtm_msglen %d != len %d", h.msglen, len(msg))
	}
	return h
}

func TestBuildInterfaceRoute(t *testing.T) {
	msg, err := Request{Type: constants.RTM_ADD, Dst: netip.MustParsePrefix("198.51.100.7/32"), IfIndex: 5}.Build(9)
	if err != nil {
		t.Fatal(err)
	}
	h := header(t, msg)
	if sizeofRtMsghdr != 152 {
		t.Fatalf("sizeof rt_msghdr = %d, want 152", sizeofRtMsghdr)
	}
	wantFlags := int32(constants.RTF_UP | constants.RTF_STATIC | constants.RTF_HOST)
	if h.flags != wantFlags {
		t.Errorf("flags %#x, want %#x", h.flags, wantFlags)
	}
	if h.addrs != int32(constants.RTA_DST|constants.RTA_GATEWAY|constants.RTA_NETMASK) {
		t.Errorf("addrs %#x", h.addrs)
	}
	seg := splitSockaddrs(h.addrs, msg[sizeofRtMsghdr:])
	gw := seg[1]
	if len(gw) < 4 || int(gw[1]) != constants.AF_LINK || binary.NativeEndian.Uint16(gw[2:]) != 5 {
		t.Errorf("gateway sockaddr %v, want AF_LINK index 5", gw)
	}
	if h.seq != 9 || h.msgtype != constants.RTM_ADD {
		t.Errorf("seq %d type %d", h.seq, h.msgtype)
	}
}

func TestBuildNetworkInterfaceRouteHasNoHostFlag(t *testing.T) {
	msg, err := Request{Type: constants.RTM_ADD, Dst: netip.MustParsePrefix("198.51.100.0/24"), IfIndex: 5}.Build(1)
	if err != nil {
		t.Fatal(err)
	}
	h := header(t, msg)
	if h.flags&int32(constants.RTF_HOST) != 0 || h.flags&int32(constants.RTF_GATEWAY) != 0 {
		t.Errorf("flags %#x: want neither RTF_HOST nor RTF_GATEWAY", h.flags)
	}
	seg := splitSockaddrs(h.addrs, msg[sizeofRtMsghdr:])
	if m := seg[2]; len(m) < 8 || m[4] != 255 || m[5] != 255 || m[6] != 255 || m[7] != 0 {
		t.Errorf("netmask sockaddr %v, want 255.255.255.0", m)
	}
}

func TestBuildGatewayRouteWithIFP(t *testing.T) {
	msg, err := Request{Type: constants.RTM_ADD, Dst: netip.MustParsePrefix("203.0.113.0/24"),
		Gateway: netip.MustParseAddr("198.51.100.1"), IfIndex: 7}.Build(1)
	if err != nil {
		t.Fatal(err)
	}
	h := header(t, msg)
	if h.flags&int32(constants.RTF_GATEWAY) == 0 {
		t.Errorf("flags %#x: want RTF_GATEWAY", h.flags)
	}
	if h.addrs != int32(constants.RTA_DST|constants.RTA_GATEWAY|constants.RTA_NETMASK|constants.RTA_IFP) {
		t.Errorf("addrs %#x", h.addrs)
	}
	seg := splitSockaddrs(h.addrs, msg[sizeofRtMsghdr:])
	if g := seg[1]; len(g) < 8 || int(g[1]) != constants.AF_INET || g[4] != 198 || g[7] != 1 {
		t.Errorf("gateway sockaddr %v", g)
	}
	if ifp := seg[4]; len(ifp) < 4 || int(ifp[1]) != constants.AF_LINK || binary.NativeEndian.Uint16(ifp[2:]) != 7 {
		t.Errorf("ifp sockaddr %v", ifp)
	}
}

func TestBuildGetSendsOnlyDstAndMask(t *testing.T) {
	msg, err := Request{Type: constants.RTM_GET, Dst: netip.MustParsePrefix("2001:db8::7/128"), IfIndex: 3}.Build(1)
	if err != nil {
		t.Fatal(err)
	}
	h := header(t, msg)
	if h.addrs != int32(constants.RTA_DST|constants.RTA_NETMASK) {
		t.Errorf("addrs %#x, want DST|NETMASK", h.addrs)
	}
	seg := splitSockaddrs(h.addrs, msg[sizeofRtMsghdr:])
	if d := seg[0]; len(d) != 28 || int(d[1]) != constants.AF_INET6 || d[8] != 0x20 || d[9] != 0x01 {
		t.Errorf("dst sockaddr_in6 %v", d)
	}
}

func TestBuildAddWithoutGatewayOrInterfaceFails(t *testing.T) {
	if _, err := (Request{Type: constants.RTM_ADD, Dst: netip.MustParsePrefix("198.51.100.0/24")}).Build(1); err == nil {
		t.Fatal("want error")
	}
}
