package model

import (
	"math/bits"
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

// forwardCIDR returns the canonical IPv4 CIDR prefix described by a device
// address and netmask. Host bits are masked off. It reports false for malformed
// addresses or non-contiguous netmasks.
func forwardCIDR(devAddr, devMask string) (string, bool) {
	a, err := netip.ParseAddr(devAddr)
	if err != nil || !a.Is4() {
		return "", false
	}
	m, err := netip.ParseAddr(devMask)
	if err != nil || !m.Is4() {
		return "", false
	}
	ab := a.As4()
	mb := m.As4()
	if !contiguousIPv4Mask(mb) {
		return "", false
	}
	ones := 0
	var network [4]byte
	for i := 0; i < 4; i++ {
		network[i] = ab[i] & mb[i]
		ones += bits.OnesCount8(mb[i])
	}
	return netip.PrefixFrom(netip.AddrFrom4(network), ones).String(), true
}

// maskOfBits returns the dotted-quad netmask for a prefix length.
func maskOfBits(ones int) netip.Addr {
	var mask [4]byte
	for i := 0; i < ones; i++ {
		mask[i/8] |= 1 << uint(7-i%8)
	}
	return netip.AddrFrom4(mask)
}

// ForwardCIDRs is the read side of the route device-range storage abstraction.
// It returns the canonical CIDR form of DevAddr/DevMask followed by the extra
// ranges in DevCIDRs. A nil result means the stored columns are not a valid
// prefix, so callers fall back to the legacy comparison or reject the row.
func (r Route) ForwardCIDRs() []string {
	cidrs := make([]string, 0, 1+len(r.DevCIDRs))
	if cidr, ok := forwardCIDR(r.DevAddr, r.DevMask); ok {
		cidrs = append(cidrs, cidr)
	}
	return append(cidrs, r.DevCIDRs...)
}

// SetForwardCIDRs is the write side of the route device-range storage
// abstraction. The first range goes into DevAddr/DevMask (the original
// representation, so single-range rows and older binaries keep working) and
// any further ranges go into DevCIDRs. The input must already be normalized to
// canonical IPv4 prefixes; it reports false when the first entry cannot be
// stored that way.
func (r *Route) SetForwardCIDRs(cidrs []string) bool {
	r.DevCIDRs = nil
	if len(cidrs) == 0 {
		r.DevAddr = ""
		r.DevMask = ""
		return false
	}
	first, err := netip.ParsePrefix(cidrs[0])
	if err != nil || !first.Addr().Is4() {
		r.DevAddr = ""
		r.DevMask = ""
		return false
	}
	first = first.Masked()
	addr := first.Addr().As4()
	r.DevAddr = netip.AddrFrom4(addr).String()
	r.DevMask = maskOfBits(first.Bits()).String()
	if len(cidrs) > 1 {
		r.DevCIDRs = append([]string(nil), cidrs[1:]...)
	}
	return true
}
