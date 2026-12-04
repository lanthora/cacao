package api

import (
	"net/netip"
	"strings"
)

// maxForwardCIDRs bounds how many device address ranges one route may hold.
const maxForwardCIDRs = 64

// parseIPv4Prefix parses one IPv4 CIDR prefix, masking host bits. Malformed,
// IPv6 and bare-address inputs are rejected.
func parseIPv4Prefix(cidr string) (netip.Prefix, bool) {
	prefix, err := netip.ParsePrefix(strings.TrimSpace(cidr))
	if err != nil || !prefix.Addr().Is4() {
		return netip.Prefix{}, false
	}
	return prefix.Masked(), true
}

// normalizeForwardCIDRs validates the requested device address ranges and
// returns them as canonical IPv4 CIDRs, preserving input order and dropping
// duplicates. It reports false for an empty list, an oversized list or any
// malformed entry.
func normalizeForwardCIDRs(input []string) ([]string, bool) {
	if len(input) == 0 || len(input) > maxForwardCIDRs {
		return nil, false
	}
	seen := make(map[string]struct{}, len(input))
	normalized := make([]string, 0, len(input))
	for _, item := range input {
		prefix, ok := parseIPv4Prefix(item)
		if !ok {
			return nil, false
		}
		value := prefix.String()
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	return normalized, true
}

// subnetOf reports whether inner lies entirely within outer.
func subnetOf(outer, inner netip.Prefix) bool {
	return inner.Bits() >= outer.Bits() && outer.Contains(inner.Masked().Addr())
}

// validateRouteExcludes returns true when every exclude CIDR is a valid IPv4
// CIDR fully contained in at least one of the device address ranges. An empty
// exclusion list is valid.
func validateRouteExcludes(forward, excludes []string) bool {
	forwardPrefixes := make([]netip.Prefix, 0, len(forward))
	for _, cidr := range forward {
		prefix, ok := parseIPv4Prefix(cidr)
		if !ok {
			return false
		}
		forwardPrefixes = append(forwardPrefixes, prefix)
	}
	for _, cidr := range excludes {
		prefix, ok := parseIPv4Prefix(cidr)
		if !ok {
			return false
		}
		contained := false
		for _, forwardPrefix := range forwardPrefixes {
			if subnetOf(forwardPrefix, prefix) {
				contained = true
				break
			}
		}
		if !contained {
			return false
		}
	}
	return true
}
