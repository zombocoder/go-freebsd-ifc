//go:build freebsd

package route

import (
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The VNET tests run only inside a VNET jail (IFCLIB_VNET=1, root, E2E).
// They prove the Entry API acts on the calling process's VNET: a route
// written in the jail is in the jail's table and not in prison0's, and a
// route written in prison0 is not visible in the jail. The prison0 side is
// checked from prison0 by whoever runs the jail: after TestVNETIsolation,
// 198.51.100.10/32 must be absent from prison0's table.

func skipIfNotVNETJail(t *testing.T) {
	t.Helper()
	if os.Getenv("IFCLIB_VNET") != "1" {
		t.Skip("VNET tests disabled. Set IFCLIB_VNET=1 inside a VNET jail")
	}
	for _, oid := range []string{"security.jail.jailed", "security.jail.vnet"} {
		out, err := exec.Command("/sbin/sysctl", "-n", oid).Output()
		if err != nil || strings.TrimSpace(string(out)) != "1" {
			t.Skipf("not in a VNET jail (%s = %q, %v)", oid, strings.TrimSpace(string(out)), err)
		}
	}
}

// TestVNETIsolation adds 198.51.100.10/32 via the jail's lo0 and leaves it
// for the driver to check prison0 and then remove the jail.
func TestVNETIsolation(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	skipIfNotVNETJail(t)
	if out, err := exec.Command("/sbin/ifconfig", "lo0", "up").CombinedOutput(); err != nil {
		t.Fatalf("ifconfig lo0 up: %v: %s", err, out)
	}
	e := Entry{Dst: netip.MustParsePrefix("198.51.100.10/32"), Interface: "lo0"}
	if err := Add(e); err != nil {
		t.Fatalf("Add in jail: %v", err)
	}
	if got, ok, err := Get(e.Dst); err != nil || !ok || got != e {
		t.Fatalf("Get in jail = %v, %v, %v", got, ok, err)
	}
	es, err := Entries(FamilyIPv4)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range es {
		found = found || x == e
	}
	if !found {
		t.Fatal("Entries in jail lacks the route")
	}
	t.Logf("jail table has %v", e)
}

// TestVNETAbsent checks that the prefix in IFCLIB_VNET_ABSENT, which the
// driver added in prison0, is not in the jail's table.
func TestVNETAbsent(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	skipIfNotVNETJail(t)
	p, err := netip.ParsePrefix(os.Getenv("IFCLIB_VNET_ABSENT"))
	if err != nil {
		t.Skipf("IFCLIB_VNET_ABSENT not set: %v", err)
	}
	if e, ok, err := Get(p); err != nil || ok {
		t.Fatalf("Get(%v) in jail = %v, %v, %v; want absent", p, e, ok, err)
	}
	t.Logf("jail table lacks %v", p)
}
