/*
Package route provides FreeBSD routing table management.

This package allows adding and removing IPv4 and IPv6 routes, including default routes.

# Basic Usage

IPv4 default route:

	// Add default route via gateway
	gw := net.ParseIP("192.168.1.1")
	if err := route.AddDefault4("em0", gw); err != nil {
		log.Fatal(err)
	}

	// Remove default route
	if err := route.DelDefault4("em0", gw); err != nil {
		log.Fatal(err)
	}

IPv6 default route:

	// Add IPv6 default route
	gw := net.ParseIP("fe80::1")
	if err := route.AddDefault6("em0", gw); err != nil {
		log.Fatal(err)
	}

	// Remove IPv6 default route
	if err := route.DelDefault6("em0", gw); err != nil {
		log.Fatal(err)
	}

Specific IPv4 routes:

	// Add route to 10.0.0.0/24
	_, dst, _ := net.ParseCIDR("10.0.0.0/24")
	gw := net.ParseIP("192.168.1.254")
	if err := route.AddRoute4(dst, gw, "em0"); err != nil {
		log.Fatal(err)
	}

	// Remove route
	if err := route.DelRoute4(dst, gw, "em0"); err != nil {
		log.Fatal(err)
	}

Specific IPv6 routes:

	// Add route to 2001:db8::/32
	_, dst, _ := net.ParseCIDR("2001:db8::/32")
	gw := net.ParseIP("fe80::1")
	if err := route.AddRoute6(dst, gw, "em0"); err != nil {
		log.Fatal(err)
	}

	// Remove route
	if err := route.DelRoute6(dst, gw, "em0"); err != nil {
		log.Fatal(err)
	}

# Entry API

The Entry API is the comparable, idempotent form a reconciler uses. An
Entry is a destination prefix, an optional gateway and an egress
interface; the zero Gateway means an interface route (route(8) -iface).
All four operations act on the routing table of the calling process's
VNET, so a process inside a VNET jail changes that jail's table only.

	tap := "tap0"
	e := route.Entry{Dst: netip.MustParsePrefix("198.51.100.7/32"), Interface: tap}
	if err := route.Add(e); err != nil { // nil if already routed exactly so
		log.Fatal(err)
	}
	got, found, err := route.Get(e.Dst) // exact prefix; a covering route is not found
	if err := route.Del(e); err != nil { // nil if absent
		log.Fatal(err)
	}
	v4, err := route.Entries(route.FamilyIPv4)

Equality: an installed route matches an Entry when the destination and
gateway are equal and, when the Entry names one, the interface is equal.
Add and Del never replace or remove a route that does not match; they
return an error wrapping ErrConflict (test with errors.Is). Destinations
are always masked. IPv4-mapped IPv6 addresses are refused.

Del sends the expected gateway (or interface) in RTM_DELETE so the kernel
itself refuses a route that changed since it was read; FreeBSD 15.1 does
so with ESRCH for interface and IP gateways. For a gateway route that also
names an interface, the interface is compared by reading first.

# Permissions

All operations that change the table require root privileges. List,
List4, List6, Entries and Get do not.

# Idempotency

Operations are idempotent:
  - Add: Returns nil if route already exists
  - Del: Returns nil if route doesn't exist

# Safety Warning

Modifying routes can break network connectivity. Test in isolated environments
(jails, VMs) before using in production.
*/
package route
