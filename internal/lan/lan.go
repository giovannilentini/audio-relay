// Package lan finds the computer's local network addresses and announces a
// fixed name for them with mDNS, so other devices can open name.local.
package lan

import (
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"

	"github.com/pion/mdns/v2"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

// virtualPrefixes name interfaces other devices can never reach
// (containers, virtual machines).
var virtualPrefixes = []string{"docker", "virbr", "veth", "br-"}

// Reachable reports whether an interface can carry traffic from other devices.
func Reachable(name string) bool {
	for _, p := range virtualPrefixes {
		if strings.HasPrefix(name, p) {
			return false
		}
	}
	return true
}

// IPv4s returns the IPv4 addresses of the interfaces that are up, not
// loopback and not virtual.
func IPv4s() []net.IP {
	var ips []net.IP
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 || !Reachable(ifc.Name) {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
				ips = append(ips, ipn.IP)
			}
		}
	}
	return ips
}

var validName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// Announce answers mDNS questions for name.local with ip until the returned
// closer is closed. name is a single DNS label such as "audio-relay".
func Announce(name string, ip net.IP) (io.Closer, error) {
	if !validName.MatchString(name) {
		return nil, fmt.Errorf("name %q: use lowercase letters, digits and '-' only", name)
	}
	addr4, err := net.ResolveUDPAddr("udp4", mdns.DefaultAddressIPv4)
	if err != nil {
		return nil, err
	}
	l4, err := net.ListenUDP("udp4", addr4)
	if err != nil {
		return nil, fmt.Errorf("mDNS: %w", err)
	}
	// IPv6 is optional: some systems have it disabled.
	var p6 *ipv6.PacketConn
	if addr6, err := net.ResolveUDPAddr("udp6", mdns.DefaultAddressIPv6); err == nil {
		if l6, err := net.ListenUDP("udp6", addr6); err == nil {
			p6 = ipv6.NewPacketConn(l6)
		}
	}
	conn, err := mdns.NewServer(ipv4.NewPacketConn(l4), p6,
		mdns.WithLocalNames(name+".local"),
		mdns.WithLocalAddress(ip),
	)
	if err != nil {
		l4.Close()
		if p6 != nil {
			p6.Close()
		}
		return nil, fmt.Errorf("mDNS: %w", err)
	}
	return conn, nil
}
