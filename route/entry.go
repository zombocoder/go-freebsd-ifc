//go:build freebsd

package route

import (
	"errors"
	"fmt"
	"net/netip"
	"syscall"

	ifc "github.com/zombocoder/go-freebsd-ifc/if"
	"github.com/zombocoder/go-freebsd-ifc/internal/constants"
	"github.com/zombocoder/go-freebsd-ifc/internal/routing"
)

// Entry is one route reduced to what identifies it: destination prefix,
// next hop and egress interface. Every field is comparable, so two entries
// compare with == and an Entry can be a map key; a reconciler diffs sets of
// them.
//
//   - Dst is the destination prefix, always masked (198.51.100.5/24 is
//     treated as 198.51.100.0/24). A host route is /32 or /128.
//   - Gateway is the next hop. The zero Addr means an interface (link)
//     route, the shape route(8) -iface writes.
//   - Interface is the egress interface name. It is required when Gateway
//     is zero; with a gateway it binds the egress interface (RTA_IFP).
//
// IPv4-mapped IPv6 addresses are refused in both Dst and Gateway: pass the
// unmapped IPv4 form.
type Entry struct {
	Dst       netip.Prefix
	Gateway   netip.Addr
	Interface string
}

// ErrConflict reports that the destination exists in the kernel table but
// is routed differently from the Entry given. Test for it with errors.Is.
var ErrConflict = errors.New("route: destination is routed differently")

// String renders the entry the way an operator would write it, omitting
// absent parts: "198.51.100.0/24 via 192.0.2.1 dev tap0".
func (e Entry) String() string {
	s := e.Dst.String()
	if e.Gateway.IsValid() {
		s += " via " + e.Gateway.String()
	}
	if e.Interface != "" {
		s += " dev " + e.Interface
	}
	return s
}

func normalise(e Entry) Entry {
	if e.Dst.IsValid() {
		e.Dst = e.Dst.Masked()
	}
	return e
}

// validate checks e and resolves its interface. needIf requires an
// interface when there is no gateway (Add); Del may name only the
// destination. It returns the interface index, 0 when none was named.
func validate(e Entry, needIf bool) (int, error) {
	if !e.Dst.IsValid() {
		return 0, errors.New("invalid destination prefix")
	}
	if e.Dst.Addr().Is4In6() {
		return 0, fmt.Errorf("destination %v is IPv4-mapped IPv6; pass the IPv4 form", e.Dst)
	}
	if e.Dst.Addr().Zone() != "" {
		return 0, fmt.Errorf("destination %v carries a zone; scoped destinations are not supported", e.Dst)
	}
	if e.Gateway.IsValid() {
		if e.Gateway.Is4In6() {
			return 0, fmt.Errorf("gateway %v is IPv4-mapped IPv6; pass the IPv4 form", e.Gateway)
		}
		if e.Gateway.Is4() != e.Dst.Addr().Is4() {
			return 0, fmt.Errorf("gateway %v and destination %v are different families", e.Gateway, e.Dst)
		}
	} else if needIf && e.Interface == "" {
		return 0, errors.New("a route with no gateway needs an interface")
	}
	if e.Interface == "" {
		return 0, nil
	}
	i, err := ifc.Get(e.Interface)
	if err != nil {
		return 0, fmt.Errorf("interface %q: %w", e.Interface, err)
	}
	return i.Index, nil
}

// entryFromRoute converts a kernel route into an Entry. ok is false for a
// route the Entry form cannot express (unknown family).
func entryFromRoute(r routing.Route) (Entry, bool) {
	var a netip.Addr
	switch r.Family {
	case constants.AF_INET:
		v4 := r.Dst.IP.To4()
		if v4 == nil {
			return Entry{}, false
		}
		a = netip.AddrFrom4([4]byte(v4))
	case constants.AF_INET6:
		v6 := r.Dst.IP.To16()
		if v6 == nil {
			return Entry{}, false
		}
		a = netip.AddrFrom16([16]byte(v6))
	default:
		return Entry{}, false
	}
	ones, bits := r.Dst.Mask.Size()
	if bits == 0 { // non-contiguous mask
		return Entry{}, false
	}
	e := Entry{Dst: netip.PrefixFrom(a, ones).Masked(), Interface: r.Iface}
	if r.Gateway != nil {
		if r.Family == constants.AF_INET {
			if v4 := r.Gateway.To4(); v4 != nil {
				e.Gateway = netip.AddrFrom4([4]byte(v4))
			}
		} else if v6 := r.Gateway.To16(); v6 != nil {
			e.Gateway = netip.AddrFrom16([16]byte(v6))
		}
	}
	return e, true
}

// Get returns the route for exactly dst in the calling process's VNET.
// A route that only covers dst (a shorter prefix, the default route) is
// not dst's route: Get reports found == false for it.
func Get(dst netip.Prefix) (Entry, bool, error) {
	if _, err := validate(Entry{Dst: dst}, false); err != nil {
		return Entry{}, false, fmt.Errorf("route: get %v: %w", dst, err)
	}
	dst = dst.Masked()
	r, err := routing.Exchange(routing.Request{Type: constants.RTM_GET, Dst: dst})
	if errors.Is(err, syscall.ESRCH) {
		return Entry{}, false, nil
	}
	if err != nil {
		return Entry{}, false, fmt.Errorf("route: get %v: %w", dst, err)
	}
	e, ok := entryFromRoute(r)
	if !ok || e.Dst != dst {
		return Entry{}, false, nil
	}
	return e, true, nil
}

// Entries returns the calling VNET's routing table for one family as
// comparable entries. Routes the Entry form cannot express are skipped.
func Entries(family Family) ([]Entry, error) {
	if family != FamilyIPv4 && family != FamilyIPv6 {
		return nil, fmt.Errorf("route: entries: unsupported family %v", family)
	}
	rs, err := routing.List(int(family))
	if err != nil {
		return nil, fmt.Errorf("route: entries %v: %w", family, err)
	}
	out := make([]Entry, 0, len(rs))
	for _, r := range rs {
		if e, ok := entryFromRoute(r); ok {
			out = append(out, e)
		}
	}
	return out, nil
}

// matches reports whether an installed route have satisfies want: same
// destination and gateway, and the same interface when want names one.
func matches(have, want Entry) bool {
	return have.Dst == want.Dst && have.Gateway == want.Gateway &&
		(want.Interface == "" || want.Interface == have.Interface)
}

func conflict(want, have Entry) error {
	return fmt.Errorf("%w: %v is %v", ErrConflict, want, have)
}

// Add installs e in the calling process's VNET. It is idempotent: if the
// destination is already routed as e describes, Add returns nil. If it is
// routed differently, Add returns an error wrapping ErrConflict and leaves
// the existing route untouched; it never replaces a route.
func Add(e Entry) error {
	e = normalise(e)
	ifindex, err := validate(e, true)
	if err != nil {
		return fmt.Errorf("route: add %v: %w", e, err)
	}
	if have, ok, err := Get(e.Dst); err != nil {
		return fmt.Errorf("route: add %v: %w", e, err)
	} else if ok {
		if matches(have, e) {
			return nil
		}
		return conflict(e, have)
	}
	_, err = routing.Exchange(routing.Request{Type: constants.RTM_ADD, Dst: e.Dst, Gateway: e.Gateway, IfIndex: ifindex})
	if err == nil {
		return nil
	}
	if !errors.Is(err, syscall.EEXIST) {
		return fmt.Errorf("route: add %v: %w", e, err)
	}
	// Someone added the destination between Get and RTM_ADD.
	have, ok, gerr := Get(e.Dst)
	switch {
	case gerr != nil:
		return fmt.Errorf("route: add %v: kernel reports it exists and re-reading failed: %w", e, gerr)
	case ok && matches(have, e):
		return nil
	case ok:
		return conflict(e, have)
	default:
		return fmt.Errorf("route: add %v: kernel reports it exists but it is not in the table", e)
	}
}

// Del removes the route to e.Dst from the calling process's VNET, provided
// it is routed as e describes. It is idempotent: an absent destination is
// success. A destination routed differently is left in place and reported
// with an error wrapping ErrConflict. If e names an interface that no
// longer exists, the kernel has already removed its routes: Del returns
// nil when the destination is absent and ErrConflict otherwise.
//
// Del does not read, compare and then delete. It sends the gateway (or,
// for an interface route, the interface) it expects in RTM_DELETE and
// lets the kernel refuse a route that does not match, so a route changed
// by someone else between a caller's read and this call is never removed.
// FreeBSD 15.1 refuses such a delete with ESRCH for both interface and IP
// gateways (TestKernelDeleteMatchesGateway). An entry naming only Dst
// deletes whatever route the destination has. For a gateway route that
// also names an Interface, the interface is checked by reading first,
// because the kernel matches the gateway, not the egress interface; that
// one comparison is not atomic with the delete.
func Del(e Entry) error {
	e = normalise(e)
	if _, err := validate(Entry{Dst: e.Dst, Gateway: e.Gateway}, false); err != nil {
		return fmt.Errorf("route: delete %v: %w", e, err)
	}
	ifindex := 0
	if e.Interface != "" {
		i, err := ifc.Get(e.Interface)
		if err != nil {
			// The named interface is gone, and the kernel removes an
			// interface's routes with it. Whatever the destination has
			// now cannot leave through that interface: absent is the
			// requested end state, anything else is a different route.
			have, ok, gerr := Get(e.Dst)
			switch {
			case gerr != nil:
				return fmt.Errorf("route: delete %v: interface %q: %v; re-reading failed: %w", e, e.Interface, err, gerr)
			case !ok:
				return nil
			default:
				return conflict(e, have)
			}
		}
		ifindex = i.Index
	}
	if e.Gateway.IsValid() && e.Interface != "" {
		have, ok, err := Get(e.Dst)
		if err != nil {
			return fmt.Errorf("route: delete %v: %w", e, err)
		}
		if !ok {
			return nil
		}
		if !matches(have, e) {
			return conflict(e, have)
		}
		ifindex = 0 // the gateway alone goes to the kernel
	}
	_, err := routing.Exchange(routing.Request{Type: constants.RTM_DELETE, Dst: e.Dst, Gateway: e.Gateway, IfIndex: ifindex})
	if err == nil {
		return nil
	}
	if !errors.Is(err, syscall.ESRCH) && !errors.Is(err, syscall.ENOENT) {
		return fmt.Errorf("route: delete %v: %w", e, err)
	}
	have, ok, gerr := Get(e.Dst)
	switch {
	case gerr != nil:
		return fmt.Errorf("route: delete %v: kernel refused and re-reading failed: %w", e, gerr)
	case !ok:
		return nil
	default:
		return conflict(e, have)
	}
}
