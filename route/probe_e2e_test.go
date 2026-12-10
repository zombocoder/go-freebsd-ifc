//go:build freebsd

package route

import (
	"net/netip"
	"testing"

	ifc "github.com/zombocoder/go-freebsd-ifc/if"
	"github.com/zombocoder/go-freebsd-ifc/internal/constants"
	"github.com/zombocoder/go-freebsd-ifc/internal/routing"
)

// TestKernelDeleteMatchesGateway records whether the kernel refuses an
// RTM_DELETE whose gateway does not match the installed route. Del relies
// on this: it sends the gateway it expects and lets the kernel refuse a
// route that changed since it was read, instead of reading, comparing and
// deleting (a race). FreeBSD 15.1-p8: refused with ESRCH, route kept, for
// both an interface gateway and an IP gateway.
func TestKernelDeleteMatchesGateway(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	a, b := newTap(t), newTap(t)
	ia, _ := ifc.Get(a)
	ib, _ := ifc.Get(b)

	dst := netip.MustParsePrefix("198.51.100.8/32")
	seedIface(t, "-inet", dst.String(), a)
	_, err := routing.Exchange(routing.Request{Type: constants.RTM_DELETE, Dst: dst, IfIndex: ib.Index})
	t.Logf("delete iface route naming %s (installed via %s): err=%v", b, a, err)
	if err == nil {
		t.Fatalf("kernel deleted an interface route naming the wrong interface")
	}
	if _, ok, _ := Get(dst); !ok {
		t.Fatalf("route vanished after a refused delete")
	}
	if _, err := routing.Exchange(routing.Request{Type: constants.RTM_DELETE, Dst: dst, IfIndex: ia.Index}); err != nil {
		t.Fatalf("delete naming the right interface: %v", err)
	}

	addrOn(t, a, "198.51.100.254/24")
	gdst := netip.MustParsePrefix("203.0.113.0/24")
	routeCmd(t, "add", "-inet", gdst.String(), "198.51.100.1")
	t.Cleanup(func() { _, _ = routing.Exchange(routing.Request{Type: constants.RTM_DELETE, Dst: gdst}) })
	_, err = routing.Exchange(routing.Request{Type: constants.RTM_DELETE, Dst: gdst, Gateway: netip.MustParseAddr("198.51.100.2")})
	t.Logf("delete gateway route naming the wrong gateway: err=%v", err)
	if err == nil {
		t.Fatalf("kernel deleted a gateway route naming the wrong gateway")
	}
	if _, ok, _ := Get(gdst); !ok {
		t.Fatalf("gateway route vanished after a refused delete")
	}
}
