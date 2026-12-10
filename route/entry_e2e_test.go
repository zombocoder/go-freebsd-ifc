//go:build freebsd

package route

import (
	"net/netip"
	"os/exec"
	"testing"

	"github.com/zombocoder/go-freebsd-ifc/tap"
)

// newTap creates a tap interface for the test and destroys it on cleanup.
// Tests that change routing tables use only documentation prefixes on
// interfaces they created themselves.
func newTap(t *testing.T) string {
	t.Helper()
	name, err := tap.Create()
	if err != nil {
		t.Fatalf("create tap: %v", err)
	}
	t.Cleanup(func() { _ = tap.Destroy(name) })
	if err := tap.Up(name, true); err != nil {
		t.Fatalf("up %s: %v", name, err)
	}
	return name
}

// routeCmd runs route(8) to seed or remove state independently of the code
// under test, and registers the matching delete on cleanup for adds.
func routeCmd(t *testing.T, args ...string) {
	t.Helper()
	out, err := exec.Command("/sbin/route", append([]string{"-n", "-q"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("route %v: %v: %s", args, err, out)
	}
}

func seedIface(t *testing.T, family, dst, ifname string) {
	t.Helper()
	routeCmd(t, "add", family, dst, "-iface", ifname)
	t.Cleanup(func() { _ = exec.Command("/sbin/route", "-n", "-q", "delete", family, dst).Run() })
}

func TestGetExactPrefix(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	tp := newTap(t)
	seedIface(t, "-inet", "198.51.100.7/32", tp)

	e, ok, err := Get(netip.MustParsePrefix("198.51.100.7/32"))
	if err != nil || !ok {
		t.Fatalf("Get = %v, %v, %v; want found", e, ok, err)
	}
	want := Entry{Dst: netip.MustParsePrefix("198.51.100.7/32"), Interface: tp}
	if e != want {
		t.Fatalf("Get = %v, want %v", e, want)
	}
}

func TestGetIgnoresCoveringRoute(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	tp := newTap(t)
	seedIface(t, "-inet", "198.51.100.0/24", tp)

	for _, p := range []string{"198.51.100.7/32", "203.0.113.9/32", "198.51.100.0/25"} {
		e, ok, err := Get(netip.MustParsePrefix(p))
		if err != nil || ok {
			t.Errorf("Get(%s) = %v, %v, %v; want not found", p, e, ok, err)
		}
	}
	if _, ok, err := Get(netip.MustParsePrefix("198.51.100.0/24")); err != nil || !ok {
		t.Errorf("Get(198.51.100.0/24) = %v, %v; want found", ok, err)
	}
}

func TestEntriesContainsSeeded(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	tp := newTap(t)
	seedIface(t, "-inet", "198.51.100.7/32", tp)
	seedIface(t, "-inet6", "2001:db8::7/128", tp)

	v4 := Entry{Dst: netip.MustParsePrefix("198.51.100.7/32"), Interface: tp}
	v6 := Entry{Dst: netip.MustParsePrefix("2001:db8::7/128"), Interface: tp}
	has := func(es []Entry, e Entry) bool {
		for _, x := range es {
			if x == e {
				return true
			}
		}
		return false
	}
	e4, err := Entries(FamilyIPv4)
	if err != nil {
		t.Fatal(err)
	}
	e6, err := Entries(FamilyIPv6)
	if err != nil {
		t.Fatal(err)
	}
	if !has(e4, v4) || has(e4, v6) {
		t.Errorf("Entries(IPv4) membership wrong: has v4=%v has v6=%v", has(e4, v4), has(e4, v6))
	}
	if !has(e6, v6) || has(e6, v4) {
		t.Errorf("Entries(IPv6) membership wrong: has v6=%v has v4=%v", has(e6, v6), has(e6, v4))
	}
}

// addrOn assigns an IPv4 or IPv6 address to an interface the test created,
// so gateways on that subnet are on-link. The address goes with the
// interface when it is destroyed.
func addrOn(t *testing.T, ifname, cidr string) {
	t.Helper()
	fam := "inet"
	if netip.MustParsePrefix(cidr).Addr().Is6() {
		fam = "inet6"
	}
	out, err := exec.Command("/sbin/ifconfig", ifname, fam, cidr, "alias").CombinedOutput()
	if err != nil {
		t.Fatalf("ifconfig %s %s %s: %v: %s", ifname, fam, cidr, err, out)
	}
}
