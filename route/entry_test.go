//go:build freebsd

package route

import (
	"net/netip"
	"testing"
)

func TestEntryNormalisesDst(t *testing.T) {
	e := normalise(Entry{Dst: netip.MustParsePrefix("198.51.100.5/24")})
	if want := netip.MustParsePrefix("198.51.100.0/24"); e.Dst != want {
		t.Fatalf("normalise Dst = %v, want %v", e.Dst, want)
	}
}

func TestValidateRejects(t *testing.T) {
	cases := []struct {
		name string
		e    Entry
	}{
		{"invalid prefix", Entry{Interface: "lo0"}},
		{"mapped dst", Entry{Dst: netip.MustParsePrefix("::ffff:198.51.100.1/128"), Interface: "lo0"}},
		{"mapped gateway", Entry{Dst: netip.MustParsePrefix("198.51.100.0/24"), Gateway: netip.MustParseAddr("::ffff:198.51.100.1")}},
		{"family mismatch", Entry{Dst: netip.MustParsePrefix("198.51.100.0/24"), Gateway: netip.MustParseAddr("2001:db8::1")}},
		{"no gateway no interface", Entry{Dst: netip.MustParsePrefix("198.51.100.0/24")}},
		{"unknown interface", Entry{Dst: netip.MustParsePrefix("198.51.100.0/24"), Interface: "nosuchif0"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := validate(c.e, true); err == nil {
				t.Fatalf("validate(%v) = nil error", c.e)
			}
		})
	}
}

func TestValidateDelAllowsNoInterface(t *testing.T) {
	if _, err := validate(Entry{Dst: netip.MustParsePrefix("198.51.100.0/24")}, false); err != nil {
		t.Fatalf("validate without interface for delete: %v", err)
	}
}

func TestEntryString(t *testing.T) {
	cases := map[string]Entry{
		"198.51.100.0/24 via 192.0.2.1 dev tap0": {Dst: netip.MustParsePrefix("198.51.100.0/24"), Gateway: netip.MustParseAddr("192.0.2.1"), Interface: "tap0"},
		"198.51.100.0/24 via 192.0.2.1":          {Dst: netip.MustParsePrefix("198.51.100.0/24"), Gateway: netip.MustParseAddr("192.0.2.1")},
		"198.51.100.7/32 dev tap0":               {Dst: netip.MustParsePrefix("198.51.100.7/32"), Interface: "tap0"},
	}
	for want, e := range cases {
		if got := e.String(); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
}

func TestEntryComparable(t *testing.T) {
	a := Entry{Dst: netip.MustParsePrefix("198.51.100.7/32"), Interface: "tap0"}
	b := Entry{Dst: netip.MustParsePrefix("198.51.100.7/32"), Interface: "tap0"}
	m := map[Entry]bool{a: true}
	if a != b || !m[b] {
		t.Fatal("equal entries are not == or not usable as a map key")
	}
}
