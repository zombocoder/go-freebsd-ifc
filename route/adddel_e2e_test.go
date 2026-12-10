//go:build freebsd

package route

import (
	"errors"
	"net/netip"
	"testing"

	"github.com/zombocoder/go-freebsd-ifc/tap"
)

func mustGet(t *testing.T, dst netip.Prefix) (Entry, bool) {
	t.Helper()
	e, ok, err := Get(dst)
	if err != nil {
		t.Fatalf("Get(%v): %v", dst, err)
	}
	return e, ok
}

func cleanupDel(t *testing.T, e Entry) {
	t.Cleanup(func() { _ = Del(Entry{Dst: e.Dst}) })
}

func addDelCycle(t *testing.T, e Entry) {
	t.Helper()
	cleanupDel(t, e)
	if err := Add(e); err != nil {
		t.Fatalf("Add(%v): %v", e, err)
	}
	if got, ok := mustGet(t, e.Dst); !ok || got != e {
		t.Fatalf("after Add, Get = %v, %v; want %v", got, ok, e)
	}
	if err := Add(e); err != nil {
		t.Fatalf("second Add(%v) = %v, want nil (idempotent)", e, err)
	}
	if err := Del(e); err != nil {
		t.Fatalf("Del(%v): %v", e, err)
	}
	if _, ok := mustGet(t, e.Dst); ok {
		t.Fatalf("after Del, %v still present", e.Dst)
	}
	if err := Del(e); err != nil {
		t.Fatalf("second Del(%v) = %v, want nil (idempotent)", e, err)
	}
}

func TestAddDelInterfaceRoute4(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	addDelCycle(t, Entry{Dst: netip.MustParsePrefix("198.51.100.9/32"), Interface: newTap(t)})
}

func TestAddDelInterfaceRoute6(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	addDelCycle(t, Entry{Dst: netip.MustParsePrefix("2001:db8::9/128"), Interface: newTap(t)})
}

func TestAddDelGatewayRoute4(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	tp := newTap(t)
	addrOn(t, tp, "198.51.100.254/24")
	addDelCycle(t, Entry{Dst: netip.MustParsePrefix("203.0.113.0/24"), Gateway: netip.MustParseAddr("198.51.100.1"), Interface: tp})
}

func TestAddNormalisesUnmaskedDst(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	tp := newTap(t)
	e := Entry{Dst: netip.MustParsePrefix("198.51.100.77/26"), Interface: tp}
	cleanupDel(t, normalise(e))
	if err := Add(e); err != nil {
		t.Fatal(err)
	}
	if got, ok := mustGet(t, netip.MustParsePrefix("198.51.100.64/26")); !ok || got.Interface != tp {
		t.Fatalf("Get(198.51.100.64/26) = %v, %v", got, ok)
	}
	if err := Del(e); err != nil {
		t.Fatal(err)
	}
}

func TestAddConflictLeavesExisting(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	a, b := newTap(t), newTap(t)
	orig := Entry{Dst: netip.MustParsePrefix("198.51.100.10/32"), Interface: a}
	cleanupDel(t, orig)
	if err := Add(orig); err != nil {
		t.Fatal(err)
	}
	err := Add(Entry{Dst: orig.Dst, Interface: b})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("Add via %s = %v, want ErrConflict", b, err)
	}
	if got, _ := mustGet(t, orig.Dst); got != orig {
		t.Fatalf("existing route changed to %v", got)
	}
}

func TestDelConflict(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	a, b := newTap(t), newTap(t)
	addrOn(t, a, "198.51.100.254/24")
	orig := Entry{Dst: netip.MustParsePrefix("198.51.100.11/32"), Interface: a}
	cleanupDel(t, orig)
	if err := Add(orig); err != nil {
		t.Fatal(err)
	}
	for _, wrong := range []Entry{
		{Dst: orig.Dst, Interface: b},
		{Dst: orig.Dst, Gateway: netip.MustParseAddr("198.51.100.1")},
	} {
		if err := Del(wrong); !errors.Is(err, ErrConflict) {
			t.Errorf("Del(%v) = %v, want ErrConflict", wrong, err)
		}
		if got, ok := mustGet(t, orig.Dst); !ok || got != orig {
			t.Fatalf("route changed to %v, %v after a refused Del", got, ok)
		}
	}
	gw := Entry{Dst: netip.MustParsePrefix("203.0.113.0/24"), Gateway: netip.MustParseAddr("198.51.100.1"), Interface: a}
	cleanupDel(t, gw)
	if err := Add(gw); err != nil {
		t.Fatal(err)
	}
	if err := Del(Entry{Dst: gw.Dst, Gateway: gw.Gateway, Interface: b}); !errors.Is(err, ErrConflict) {
		t.Errorf("Del naming the wrong interface for a gateway route = %v, want ErrConflict", err)
	}
	if _, ok := mustGet(t, gw.Dst); !ok {
		t.Fatal("gateway route deleted by a Del naming the wrong interface")
	}
}

func TestDelAfterInterfaceGone(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	name, err := tap.Create()
	if err != nil {
		t.Fatal(err)
	}
	_ = tap.Up(name, true)
	e := Entry{Dst: netip.MustParsePrefix("198.51.100.12/32"), Interface: name}
	if err := Add(e); err != nil {
		_ = tap.Destroy(name)
		t.Fatal(err)
	}
	if err := tap.Destroy(name); err != nil {
		t.Fatal(err)
	}
	if err := Del(e); err != nil {
		t.Fatalf("Del(%v) after interface destroyed = %v, want nil", e, err)
	}
	if err := Del(Entry{Dst: e.Dst}); err != nil {
		t.Fatalf("Del(dst only) after interface destroyed = %v, want nil", err)
	}
	if _, ok := mustGet(t, e.Dst); ok {
		t.Fatal("route survived its interface")
	}
}

func TestAddUnknownInterface(t *testing.T) {
	skipIfNotRoot(t)
	skipIfNotE2E(t)
	dst := netip.MustParsePrefix("198.51.100.13/32")
	if err := Add(Entry{Dst: dst, Interface: "nosuchif0"}); err == nil {
		t.Fatal("Add via a missing interface succeeded")
	}
	if _, ok := mustGet(t, dst); ok {
		t.Fatal("route present after failed Add")
	}
}
