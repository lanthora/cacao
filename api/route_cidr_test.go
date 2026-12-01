package api

import "testing"

func TestValidateRouteExcludes(t *testing.T) {
	cases := []struct {
		name             string
		devAddr, devMask string
		excludes         []string
		want             bool
	}{
		{"empty list is valid", "192.168.202.0", "255.255.255.0", nil, true},
		{"single inside", "192.168.202.0", "255.255.255.0", []string{"192.168.202.8/29"}, true},
		{"host bits in forward address", "192.168.202.99", "255.255.255.0", []string{"192.168.202.8/29"}, true},
		{"equal to forward", "192.168.202.0", "255.255.255.0", []string{"192.168.202.0/24"}, true},
		{"nested sub-range", "10.0.0.0", "255.255.0.0", []string{"10.0.128.0/17"}, true},
		{"outside", "192.168.202.0", "255.255.255.0", []string{"192.168.203.8/29"}, false},
		{"broader than forward", "192.168.202.0", "255.255.255.0", []string{"192.168.202.0/16"}, false},
		{"malformed cidr", "192.168.202.0", "255.255.255.0", []string{"not-a-cidr"}, false},
		{"missing prefix length", "192.168.202.0", "255.255.255.0", []string{"192.168.202.8"}, false},
		{"ipv6", "192.168.202.0", "255.255.255.0", []string{"2001:db8::/32"}, false},
		{"non-contiguous mask", "192.168.202.0", "255.0.255.0", []string{"192.168.202.8/29"}, false},
		{"one invalid among valid", "192.168.202.0", "255.255.255.0", []string{"192.168.202.8/29", "192.168.203.0/24"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validateRouteExcludes(tc.devAddr, tc.devMask, tc.excludes); got != tc.want {
				t.Fatalf("validateRouteExcludes(%q, %q, %v)=%v want %v", tc.devAddr, tc.devMask, tc.excludes, got, tc.want)
			}
		})
	}
}
