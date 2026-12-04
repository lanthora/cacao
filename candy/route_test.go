package candy

import (
	"bytes"
	"testing"

	"github.com/lanthora/cacao/model"
	"github.com/lunixbochs/struc"
)

func TestCIDRContains(t *testing.T) {
	cases := []struct {
		cidr string
		ip   uint32
		want bool
	}{
		{"192.168.202.0/29", strIpToUint32("192.168.202.1"), true},
		{"192.168.202.0/29", strIpToUint32("192.168.202.8"), false},
		{"192.168.202.0/24", strIpToUint32("192.168.202.255"), true},
		{"192.168.202.0/24", strIpToUint32("192.168.203.1"), false},
		{"not-a-cidr", strIpToUint32("192.168.202.1"), false},
		{"2001:db8::/32", strIpToUint32("192.168.202.1"), false},
		{"192.168.202.8", strIpToUint32("192.168.202.8"), false},
	}
	for _, tc := range cases {
		if got := cidrContains(tc.ip, tc.cidr); got != tc.want {
			t.Errorf("cidrContains(%s, %08x)=%v want %v", tc.cidr, tc.ip, got, tc.want)
		}
	}
}

func TestUpdateSystemRouteMatchesMultipleForwardCIDRs(t *testing.T) {
	user, network := runtimeAccount(t, "routemulti")
	route := model.Route{
		NetID:    network.ID,
		DstAddr:  "10.0.0.0",
		DstMask:  "255.0.0.0",
		NextHop:  "192.168.202.1",
		Priority: 1,
	}
	if !route.SetForwardCIDRs([]string{"192.168.202.0/28", "192.168.202.128/25"}) {
		t.Fatal("SetForwardCIDRs rejected valid ranges")
	}
	if err := route.Create(); err != nil {
		t.Fatal(err)
	}

	connect := deviceServer(t, user, network)

	for _, device := range []struct {
		vmac string
		ip   string
	}{
		{"0000000000000041", "192.168.202.1"},
		{"0000000000000042", "192.168.202.129"},
	} {
		client := connect(device.vmac)
		if got := client.dhcp(device.ip + "/24"); got != device.ip+"/24" {
			t.Fatalf("dhcp %s: %s", device.ip, got)
		}
		client.auth(device.ip)
		waitDevice(t, network.ID, func(d model.Device) bool { return d.IP == device.ip && d.Online })
		data, err := client.read()
		if err != nil {
			t.Fatalf("device %s read: %v", device.ip, err)
		}
		var header RouteMessage
		if err := struc.Unpack(bytes.NewReader(data[:4]), &header); err != nil {
			t.Fatal(err)
		}
		if header.Type != ROUTE || header.Size != 1 {
			t.Fatalf("device %s route header=%+v", device.ip, header)
		}
	}

	outside := connect("0000000000000043")
	if got := outside.dhcp("192.168.202.64/24"); got != "192.168.202.64/24" {
		t.Fatalf("outside dhcp: %s", got)
	}
	outside.auth("192.168.202.64")
	waitDevice(t, network.ID, func(d model.Device) bool { return d.IP == "192.168.202.64" && d.Online })
	if _, err := outside.read(); err == nil {
		t.Fatal("device outside all device ranges received a route message")
	}
}

func TestUpdateSystemRouteSkipsExcludedDevices(t *testing.T) {
	user, network := runtimeAccount(t, "routeexclude")
	route := model.Route{
		NetID:    network.ID,
		DevAddr:  "192.168.202.0",
		DevMask:  "255.255.255.0",
		DstAddr:  "10.0.0.0",
		DstMask:  "255.0.0.0",
		NextHop:  "192.168.202.1",
		Priority: 1,
		Excludes: []string{"192.168.202.0/29"},
	}
	if err := route.Create(); err != nil {
		t.Fatal(err)
	}

	connect := deviceServer(t, user, network)

	excluded := connect("0000000000000031")
	if got := excluded.dhcp("192.168.202.1/24"); got != "192.168.202.1/24" {
		t.Fatalf("excluded dhcp: %s", got)
	}
	excluded.auth("192.168.202.1")
	waitDevice(t, network.ID, func(d model.Device) bool { return d.IP == "192.168.202.1" && d.Online })
	if _, err := excluded.read(); err == nil {
		t.Fatal("excluded device received a route message")
	}

	included := connect("0000000000000032")
	if got := included.dhcp("192.168.202.8/24"); got != "192.168.202.8/24" {
		t.Fatalf("included dhcp: %s", got)
	}
	included.auth("192.168.202.8")
	waitDevice(t, network.ID, func(d model.Device) bool { return d.IP == "192.168.202.8" && d.Online })
	data, err := included.read()
	if err != nil {
		t.Fatalf("included device read: %v", err)
	}
	var header RouteMessage
	if err := struc.Unpack(bytes.NewReader(data[:4]), &header); err != nil {
		t.Fatal(err)
	}
	if header.Type != ROUTE || header.Size != 1 {
		t.Fatalf("route header=%+v", header)
	}
	var entry RouteMessageEntry
	if err := struc.Unpack(bytes.NewReader(data[4:]), &entry); err != nil {
		t.Fatal(err)
	}
	if entry.Dest != strIpToUint32("10.0.0.0") || entry.Mask != strIpToUint32("255.0.0.0") || entry.NextHop != strIpToUint32("192.168.202.1") {
		t.Fatalf("route entry=%+v", entry)
	}
}
