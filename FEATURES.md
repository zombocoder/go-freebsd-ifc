# go-freebsd-ifc Features

Complete list of features implemented in the FreeBSD Network Interface Control Library.

## Public API Packages

### 1. **if** - Interface Management
Core interface management functionality.

**Functions:**
- `List()` - List all network interfaces
- `Get(name)` - Get specific interface by name
- `SetUp(name, up)` - Bring interface up/down
- `SetMTU(name, mtu)` - Set interface MTU
- `Rename(oldName, newName)` - Rename interface
- `SetDescription(name, descr)` - Set (or clear with `""`) the interface description (`ifconfig <if> descr`)
- `Description(name)` - Read the interface description
- `SetPromisc(name, enable)` - Enable/disable promiscuous mode
- `IsPromisc(name)` - Check if interface is in promiscuous mode
- `GetStats(name)` - Get interface statistics (packets, bytes, errors)
- `MoveToVNET(name, jid)` - Move interface into a vnet jail (`ifconfig <if> vnet <jail>`)
- `ReclaimFromVNET(name, jid)` - Move interface back out of a vnet jail

**Types:**
- `Interface` - Interface information (name, index, MTU, flags, addresses)
- `InterfaceFlags` - Interface flags with helper methods (IsUp, IsRunning, IsLoopback)
- `Stats` - Interface statistics (RX/TX packets, bytes, errors, drops, collisions)

**Example:**
```go
iface, _ := ifc.Get("em0")
fmt.Printf("MTU: %d, Up: %v\n", iface.MTU, iface.Flags.IsUp())
```

### 2. **bridge** - Bridge Management
Create and manage network bridges.

**Functions:**
- `Create()` - Create bridge interface
- `Destroy(name)` - Destroy bridge
- `Up(name, up)` - Bring bridge up/down
- `AddMember(bridge, member)` - Add interface to bridge
- `DelMember(bridge, member)` - Remove interface from bridge
- `Members(bridge)` - Get list of member interfaces
- `Get(bridge)` - Get bridge info (members, MTU, state)
- `MemberFlags(bridge, member)` - Read member flags (`MemberFlag`: `FlagLearning`, `FlagDiscover`, `FlagSTP`, `FlagSticky`, `FlagPrivate`, ...)
- `SetMemberFlag(bridge, member, flag, set)` - Set/clear member flag(s), preserving the others
- `SetMemberPrivate(bridge, member, private)` - Mark a member private (`ifconfig <br> private <if>`)
- `MemberPrivate(bridge, member)` - Check whether a member is private

**Example:**
```go
br, _ := bridge.Create()
bridge.AddMember(br, "em0")
bridge.Up(br, true)
```

### 3. **epair** - Epair Management
Create virtual Ethernet cable pairs.

**Functions:**
- `Create()` - Create epair (returns both ends)
- `Destroy(anySide)` - Destroy epair (either end)

**Types:**
- `Pair` - Epair with A and B sides

**Example:**
```go
pair, _ := epair.Create()  // pair.A, pair.B
defer epair.Destroy(pair.A)
```

### 4. **vlan** - VLAN Management
802.1Q VLAN interface management.

**Functions:**
- `Create()` - Create VLAN interface
- `Destroy(name)` - Destroy VLAN
- `Configure(name, tag, parent)` - Set VLAN tag and parent
- `Get(name)` - Get VLAN configuration
- `Up(name, up)` - Bring VLAN up/down

**Types:**
- `Config` - VLAN configuration (tag 1-4094, parent, MTU, state)

**Example:**
```go
vl, _ := vlan.Create()
vlan.Configure(vl, 100, "em0")
vlan.Up(vl, true)
```

### 5. **lagg** - Link Aggregation
Link aggregation (bonding) management.

**Functions:**
- `Create()` - Create LAGG interface
- `Destroy(name)` - Destroy LAGG
- `SetProto(name, proto)` - Set aggregation protocol
- `AddPort(lagg, port)` - Add port to LAGG
- `DelPort(lagg, port)` - Remove port from LAGG
- `Get(name)` - Get LAGG configuration
- `Up(name, up)` - Bring LAGG up/down

**Protocols:**
- `ProtoFailover` - Active/backup failover
- `ProtoLoadBalance` - Hash-based load balancing
- `ProtoLACP` - IEEE 802.3ad LACP
- `ProtoRoundRobin` - Round-robin distribution
- `ProtoBroadcast` - Broadcast to all ports

**Example:**
```go
lagg0, _ := lagg.Create()
lagg.SetProto(lagg0, lagg.ProtoLACP)
lagg.AddPort(lagg0, "em0")
lagg.AddPort(lagg0, "em1")
```

### 6. **tap** - TAP Interface Management
Layer 2 (Ethernet) virtual interfaces.

**Functions:**
- `Create()` - Create TAP interface
- `Destroy(name)` - Destroy TAP
- `Up(name, up)` - Bring TAP up/down

**Use cases:**
- VPN tunnels (OpenVPN, WireGuard)
- Virtual machine networking
- Container/jail networking

**Example:**
```go
tap0, _ := tap.Create()
tap.Up(tap0, true)
```

### 6b. **clone** - Generic Cloned Interface Management
Create and destroy any cloned interface by exact name.

**Functions:**
- `Create(name)` - Create `wg0` (or bare `wg` for kernel-assigned unit), loading `if_<driver>` if needed
- `Destroy(name)` - Destroy the interface

### 7. **tun** - TUN Interface Management
Layer 3 (IP) virtual interfaces.

**Functions:**
- `Create()` - Create TUN interface
- `Destroy(name)` - Destroy TUN
- `Up(name, up)` - Bring TUN up/down

**Use cases:**
- VPN tunnels
- IP tunneling (GRE, IPsec)
- Point-to-point links

**Example:**
```go
tun0, _ := tun.Create()
tun.Up(tun0, true)
```

### 8. **ip** - IP Address Management
IPv4 and IPv6 address configuration.

**Functions:**
- `Add4(iface, ip, mask)` - Add IPv4 address
- `Del4(iface, ip, mask)` - Delete IPv4 address
- `Add6(iface, ip, prefixLen)` - Add IPv6 address
- `Del6(iface, ip, prefixLen)` - Delete IPv6 address

**Example:**
```go
ip := net.ParseIP("192.168.1.100")
mask := net.IPv4Mask(255, 255, 255, 0)
ip.Add4("em0", ip, mask)
```

### 9. **route** - Routing Management
IPv4 and IPv6 routing table management.

**IPv4 Functions:**
- `AddDefault4(iface, gw)` - Add IPv4 default route
- `DelDefault4(iface, gw)` - Delete IPv4 default route
- `AddRoute4(dst, gw, iface)` - Add IPv4 route
- `DelRoute4(dst, gw, iface)` - Delete IPv4 route

**IPv6 Functions:**
- `AddDefault6(iface, gw)` - Add IPv6 default route
- `DelDefault6(iface, gw)` - Delete IPv6 default route
- `AddRoute6(dst, gw, iface)` - Add IPv6 route
- `DelRoute6(dst, gw, iface)` - Delete IPv6 route

**Listing Functions (no root required):**
- `List()` - Read the whole routing table
- `List4()` - Read the IPv4 routing table
- `List6()` - Read the IPv6 routing table

**Entry API (comparable, idempotent; acts on the caller's VNET):**
- `Entry{Dst netip.Prefix, Gateway netip.Addr, Interface string}` - zero Gateway = interface route (`route add -iface`)
- `Add(e)` - Install; nil if already routed exactly so, `ErrConflict` if routed differently (never replaces)
- `Del(e)` - Remove; nil if absent, `ErrConflict` if routed differently (the kernel refuses a changed route)
- `Get(dst)` - Exact-prefix lookup (`RTM_GET` with netmask); a covering route is not a match
- `Entries(family)` - The table for one family as comparable entries

**Types:**
- `Route` - One table entry (Family, Dst, Gateway, Index, Iface, Flags)
- `Family` - `FamilyIPv4` or `FamilyIPv6`, taken from the destination sockaddr
- `Flags` - RTF_* bitmask with `IsUp`/`IsGateway`/`IsHost`/`IsStatic`

The table is read through the `CTL_NET/PF_ROUTE/NET_RT_DUMP` sysctl, the same
interface `netstat(1)` uses. `Route.Family` is carried explicitly from the
kernel rather than inferred from `Dst`, because Go's `net.IP` conflates the two
families for IPv4-mapped addresses: FreeBSD's IPv6 table really does contain a
`::ffff:0.0.0.0/96` route, and `net.IPNet.String()` prints it as `0.0.0.0/0`.

**Example:**
```go
// IPv4
_, dst, _ := net.ParseCIDR("10.0.0.0/24")
gw := net.ParseIP("192.168.1.1")
route.AddRoute4(dst, gw, "em0")

// IPv6
_, dst6, _ := net.ParseCIDR("2001:db8::/32")
gw6 := net.ParseIP("fe80::1")
route.AddRoute6(dst6, gw6, "em0")

// Read the table back, e.g. to reconcile against it
routes, _ := route.List()
for _, r := range routes {
    fmt.Println(r) // 0.0.0.0/0 via 192.168.64.1 dev em0 flags 0x803
}
```

### 10. **vxlan** - VXLAN Overlay Management
VXLAN (RFC 7348) overlay interface management, backed by the vxlan(4) driver.

Requires the driver: `doas kldload if_vxlan`.

**Functions:**
- `Create()` - Create VXLAN interface
- `Destroy(name)` - Destroy VXLAN interface
- `Configure(name, params)` - Apply VNI, endpoints, ports, TTL, learning, table limits
- `Get(name)` - Get the kernel's view of the interface
- `Up(name, up)` - Bring the interface up/down
- `PeerAdd(name, mac, remote, port)` - Add a static forwarding table entry
- `PeerDel(name, mac)` - Remove a static forwarding table entry
- `Peers(name)` - List the forwarding table
- `FlushPeers(name, includeStatic)` - Flush learned (and optionally static) entries
- `Overhead(name)` - Encapsulation overhead the kernel accounts for

**Types:**
- `Params` - Configuration to apply (VNI, Local, Remote, Dev, ports, port range, TTL, Learn, table limits)
- `Config` - Kernel state (VNI, endpoints, multicast, port range, TTL, learning, peer counts, MTU, Up, Running)
- `Peer` - Forwarding table entry (MAC, Remote, Static, Expire)

**Constants:**
- `VNIMax` (1<<24), `DefaultPort` (4789), `LegacyPort` (8472)
- `OverheadIPv4` (50), `OverheadIPv6` (70)

**Example:**
```go
name, _ := vxlan.Create()
defer vxlan.Destroy(name)

vxlan.Configure(name, vxlan.Params{
    VNI:    100,
    Local:  net.ParseIP("192.0.2.1"),
    Remote: net.ParseIP("192.0.2.2"),
})
vxlan.Up(name, true)

mac, _ := net.ParseMAC("02:11:22:33:44:55")
vxlan.PeerAdd(name, mac, net.ParseIP("192.0.2.3"), 0)
```

**Peers.** FreeBSD has no VXLAN peer list. What it has is a per-interface
forwarding table mapping a remote MAC address to the VTEP that owns it, the
same structure MAC learning populates. `PeerAdd`/`PeerDel` issue
`VXLAN_CMD_FTABLE_ENTRY_ADD`/`_REM`; `ifconfig(8)` exposes no command for
either, so these are reachable only through the ioctl. An entry must use the
same address family as the interface's configured remote address.

**Ordering.** The kernel only accepts configuration while the interface is
down (`vxlan_can_change_config()`); every `VXLAN_CMD_SET_*` returns `EBUSY`
once `IFF_DRV_RUNNING` is set. `Up` does not report a rejected configuration
either: `vxlan_init()` is `void`, so `IFF_UP` is set regardless and the
interface simply never becomes `RUNNING`. Check `Get().Running`.

**MTU.** VXLAN adds 50 bytes over IPv4 (14 outer Ethernet + 20 IP + 8 UDP +
8 VXLAN) and 70 over IPv6. That is the kernel's own accounting from
`vxlan_setup_interface_hdrlen()`, which then derives the default MTU as
`ETHERMTU - if_hdrlen`, i.e. 1450 over IPv4. `Overhead()` reads the live
`if_data.ifi_hdrlen` back rather than recomputing it.

## Internal Packages

Implementation details hidden from users:

- **internal/syscall** - Socket and ioctl wrappers
- **internal/constants** - System constants (ioctl numbers, flags)
- **internal/ifops** - Interface operations
- **internal/bridgeops** - Bridge operations
- **internal/cloneops** - Clone interface operations
- **internal/vlanops** - VLAN operations
- **internal/vxlanops** - VXLAN operations
- **internal/laggops** - LAGG operations
- **internal/ipaddr** - IP address operations
- **internal/routing** - Routing operations

## Error Handling

Comprehensive error types:

- `ErrPermission` - Operation not permitted (need root)
- `ErrNotFound` - Resource not found
- `ErrExists` - Resource already exists
- `ErrInvalidArgument` - Invalid argument
- `ErrBusy` - Resource busy
- `ErrAddressNotAvailable` - Address not assigned to the interface (EADDRNOTAVAIL)
- `ValidationError` - Input validation error
- `OperationError` - Operation-specific error

**Helper functions:**
- `IsNotFound(err)` - Check if error is not found
- `IsPermission(err)` - Check if error is permission denied
- `IsValidation(err)` - Check if error is validation error

## Example Programs

13 comprehensive example programs:

1. **list** - List all network interfaces
2. **list-vlans** - List VLAN interfaces
3. **iface-config** - Interface configuration tool (MTU, up/down, promisc, rename)
4. **ifstats** - Interface statistics viewer (show/list/watch with real-time updates)
5. **vlan-demo** - VLAN management CLI
6. **vxlan-demo** - VXLAN overlay and peer management CLI
7. **tap-tun-demo** - TAP/TUN management CLI
8. **lagg-demo** - LAGG management CLI
9. **ipv6-routing** - IPv6 routing CLI
10. **comprehensive-demo** - All features demonstration
11. **net-bridge-up** - Bridge + epair setup
12. **ip-addr** - IP address management
13. **route-default** - IPv4 routing management
14. **route-entry** - Entry API: interface route add/get/delete

## Key Features

### Architecture
- ✅ Clean separation: public APIs vs internal implementation
- ✅ All cgo code isolated in internal packages
- ✅ Consistent error handling across all packages
- ✅ Idempotent operations where appropriate

### Safety
- ✅ Root privilege checking
- ✅ Input validation
- ✅ Descriptive error messages
- ✅ Type-safe error checking with errors.Is/As

### Testing
- ✅ Unit tests for all public APIs
- ✅ Integration tests (E2E) with IFCLIB_E2E=1 gate
- ✅ Test coverage reporting
- ✅ Comprehensive test documentation

### Documentation
- ✅ GoDoc comments on all public APIs
- ✅ Package-level documentation
- ✅ Example code in documentation
- ✅ Comprehensive README files
- ✅ Error handling guide
- ✅ Testing guide

## Supported FreeBSD Versions

Tested in CI on FreeBSD 14.5 and 15.1 (amd64). FreeBSD 13 and older are not
tested and may need adjustments.

Creating a cloned interface loads the matching kernel module (`if_epair`,
`if_bridge`, `if_lagg`, `if_vxlan`, ...) on demand, as `ifconfig` does.

## Performance Considerations

- Efficient: Uses native system calls, no external tools
- Low overhead: Direct ioctl calls, minimal allocations
- Thread-safe: No shared state, safe for concurrent use

## Common Use Cases

1. **Network Virtualization**: Create isolated network environments (bridges, VLANs, tap/tun)
2. **High Availability**: Link aggregation with LACP for redundancy
3. **Container Networking**: Create network namespaces for jails/containers
4. **VPN Servers**: Manage tap/tun interfaces for VPN endpoints
5. **Network Testing**: Create test topologies programmatically
6. **SDN/NFV**: Software-defined networking infrastructure
7. **Traffic Monitoring**: Enable promiscuous mode for packet capture
8. **IPv6 Migration**: Dual-stack configuration and routing

## Limitations

- FreeBSD-specific (uses FreeBSD-specific ioctls and system calls)
- Requires root privileges for most write operations
- Netgraph integration not implemented
- Some advanced bridge features (STP configuration) not implemented

## Future Enhancements

Potential additions for v1.1+:

### Network Virtualization & Advanced Topologies
- **Netgraph Integration** - FreeBSD's powerful kernel-level networking framework
  - Node creation and management
  - Hook connections and message passing
  - Support for netgraph node types (ng_bridge, ng_ether, ng_socket, etc.)
- **ng_one2many** - One-to-many and many-to-one packet multiplexing
  - Load balancing across multiple links
  - Redundancy and failover configurations
  - Packet duplication for monitoring
  - Dynamic link management (add/remove links at runtime)
  - Per-link statistics and monitoring
  - Use cases: WAN failover, multipath routing, packet replication

### Interface Features
- Full interface statistics via sysctl (extended if_data fields)
- Interface description management (set/get descriptions)
- Interface groups management
- Advanced MTU path discovery

### Advanced Bridge Features
- STP (Spanning Tree Protocol) configuration
- RSTP (Rapid Spanning Tree Protocol) support
- Bridge filtering and MAC learning controls
- VLAN filtering on bridge ports

### Additional Interface Types
- VXLAN support (Virtual Extensible LAN)
- GRE tunnel support (Generic Routing Encapsulation)
- GIF tunnel support (Generic Tunnel Interface)
- WireGuard interface integration

### Monitoring & Diagnostics
- Extended interface event monitoring
- Network topology discovery
- Real-time traffic analysis integration
- Performance metrics collection
