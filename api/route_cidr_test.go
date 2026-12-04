package api

import (
	"fmt"
	"testing"
)

func TestNormalizeForwardCIDRs(t *testing.T) {
	many := make([]string, 0, maxForwardCIDRs+1)
	for i := 0; i <= maxForwardCIDRs; i++ {
		many = append(many, fmt.Sprintf("10.0.%d.0/24", i))
	}
	cases := []struct {
		name string
		in   []string
		want []string
		ok   bool
	}{
		{"empty", nil, nil, false},
		{"single", []string{"192.168.202.0/24"}, []string{"192.168.202.0/24"}, true},
		{"host bits masked", []string{"192.168.202.99/24"}, []string{"192.168.202.0/24"}, true},
		{"duplicates dropped in order", []string{"10.0.0.0/8", "192.168.0.0/16", "10.0.0.0/8"}, []string{"10.0.0.0/8", "192.168.0.0/16"}, true},
		{"bare address", []string{"192.168.202.8"}, nil, false},
		{"ipv6", []string{"2001:db8::/32"}, nil, false},
		{"empty entry", []string{""}, nil, false},
		{"one invalid among valid", []string{"192.168.202.0/24", "not-a-cidr"}, nil, false},
		{"too many", many, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := normalizeForwardCIDRs(tc.in)
			if ok != tc.ok {
				t.Fatalf("normalizeForwardCIDRs(%v) ok=%v want %v", tc.in, ok, tc.ok)
			}
			if !ok {
				return
			}
			if len(got) != len(tc.want) {
				t.Fatalf("normalizeForwardCIDRs(%v)=%v want %v", tc.in, got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("normalizeForwardCIDRs(%v)=%v want %v", tc.in, got, tc.want)
				}
			}
		})
	}
}

func TestValidateRouteExcludes(t *testing.T) {
	single := []string{"192.168.202.0/24"}
	multiple := []string{"192.168.202.0/28", "192.168.203.0/24"}
	cases := []struct {
		name     string
		forward  []string
		excludes []string
		want     bool
	}{
		{"empty list is valid", single, nil, true},
		{"single inside", single, []string{"192.168.202.8/29"}, true},
		{"equal to range", single, []string{"192.168.202.0/24"}, true},
		{"nested sub-range", []string{"10.0.0.0/16"}, []string{"10.0.128.0/17"}, true},
		{"inside second range", multiple, []string{"192.168.203.128/25"}, true},
		{"inside each range", multiple, []string{"192.168.202.0/29", "192.168.203.0/25"}, true},
		{"outside all ranges", multiple, []string{"192.168.204.0/24"}, false},
		{"broader than every range", single, []string{"192.168.202.0/16"}, false},
		{"malformed cidr", single, []string{"not-a-cidr"}, false},
		{"missing prefix length", single, []string{"192.168.202.8"}, false},
		{"ipv6", single, []string{"2001:db8::/32"}, false},
		{"one invalid among valid", single, []string{"192.168.202.8/29", "192.168.203.0/24"}, false},
		{"invalid forward", []string{"not-a-cidr"}, []string{"192.168.202.0/24"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validateRouteExcludes(tc.forward, tc.excludes); got != tc.want {
				t.Fatalf("validateRouteExcludes(%v, %v)=%v want %v", tc.forward, tc.excludes, got, tc.want)
			}
		})
	}
}
