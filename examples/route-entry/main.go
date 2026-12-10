//go:build freebsd

// route-entry adds, reads and deletes an interface route with the Entry API.
//
//	route-entry add 198.51.100.7/32 tap0
//	route-entry get 198.51.100.7/32
//	route-entry del 198.51.100.7/32 tap0
package main

import (
	"errors"
	"fmt"
	"net/netip"
	"os"

	"github.com/zombocoder/go-freebsd-ifc/route"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: route-entry add|del <prefix> <iface> | get <prefix>")
		os.Exit(2)
	}
	dst, err := netip.ParsePrefix(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	e := route.Entry{Dst: dst}
	if len(os.Args) > 3 {
		e.Interface = os.Args[3]
	}
	switch os.Args[1] {
	case "add":
		err = route.Add(e)
	case "del":
		err = route.Del(e)
	case "get":
		var found bool
		e, found, err = route.Get(dst)
		if err == nil && !found {
			fmt.Println("not found")
			return
		}
		if err == nil {
			fmt.Println(e)
		}
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if errors.Is(err, route.ErrConflict) {
		fmt.Fprintln(os.Stderr, "conflict:", err)
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
