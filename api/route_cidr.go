package api

import (
	"math/bits"
	"net"
	"net/netip"
)

// contiguousIPv4Mask reports whether a dotted-quad netmask has a single run of
// leading one bits. Non-contiguous masks do not define a CIDR prefix.
func contiguousIPv4Mask(m [4]byte) bool {
	zero := false
	for _, octet := range m {
		for bit := 7; bit >= 0; bit-- {
			if octet&(1<<uint(bit)) != 0 {
				if zero {
					return false
				}
			} else {
				zero = true
			}
		}
	}
	return true
}

// forwardPrefix returns the IPv4 prefix described by a route's device address
// and netmask. The address is masked with the netmask so host bits are ignored.
func forwardPrefix(devAddr, devMask string) (netip.Prefix, bool) {
	a, err := netip.ParseAddr(devAddr)
	if err != nil || !a.Is4() {
		return netip.Prefix{}, false
	}
	m, err := netip.ParseAddr(devMask)
	if err != nil || !m.Is4() {
		return netip.Prefix{}, false
	}
	ab := a.As4()
	mb := m.As4()
	if !contiguousIPv4Mask(mb) {
		return netip.Prefix{}, false
	}
	ones := 0
	var network [4]byte
	for i := 0; i < 4; i++ {
		network[i] = ab[i] & mb[i]
		ones += bits.OnesCount8(mb[i])
	}
	return netip.PrefixFrom(netip.AddrFrom4(network), ones), true
}

// parseExcludeCIDR parses one exclude entry as an IPv4 CIDR prefix.
func parseExcludeCIDR(cidr string) (netip.Prefix, bool) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil || ip.To4() == nil || len(ipNet.Mask) != net.IPv4len {
		return netip.Prefix{}, false
	}
	ones, _ := ipNet.Mask.Size()
	return netip.PrefixFrom(netip.AddrFrom4([4]byte(ipNet.IP.To4())), ones), true
}

// subnetOf reports whether inner lies entirely within outer.
func subnetOf(outer, inner netip.Prefix) bool {
	return inner.Bits() >= outer.Bits() && outer.Contains(inner.Masked().Addr())
}

// validateRouteExcludes returns true when every exclude CIDR is a valid IPv4
// CIDR fully contained within the device address range. An empty list is valid.
func validateRouteExcludes(devAddr, devMask string, excludes []string) bool {
	if len(excludes) == 0 {
		return true
	}
	forward, ok := forwardPrefix(devAddr, devMask)
	if !ok {
		return false
	}
	for _, cidr := range excludes {
		prefix, ok := parseExcludeCIDR(cidr)
		if !ok || !subnetOf(forward, prefix) {
			return false
		}
	}
	return true
}
