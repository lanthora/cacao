package model

import (
	"testing"

	"github.com/lanthora/cacao/storage"
	"gorm.io/gorm"
)

type legacyRoute struct {
	gorm.Model
	NetID    uint `gorm:"index"`
	DevAddr  string
	DevMask  string
	DstAddr  string
	DstMask  string
	NextHop  string
	Priority int
}

func (legacyRoute) TableName() string { return "routes" }

func TestInitializeAddsMissingRouteColumns(t *testing.T) {
	db, err := storage.Open(t.TempDir() + "/legacy.db")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&legacyRoute{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacyRoute{NetID: 1, DevAddr: "192.168.202.0", DevMask: "255.255.255.0"}).Error; err != nil {
		t.Fatal(err)
	}
	for _, column := range []string{"excludes", "dev_cidrs"} {
		if db.Migrator().HasColumn(&Route{}, column) {
			t.Fatalf("%s column already present", column)
		}
	}
	if err := InitializeSchema(db); err != nil {
		t.Fatal(err)
	}
	for _, column := range []string{"excludes", "dev_cidrs"} {
		if !db.Migrator().HasColumn(&Route{}, column) {
			t.Fatalf("%s column was not added", column)
		}
	}
	if err := InitializeSchema(db); err != nil {
		t.Fatalf("migration is not idempotent: %v", err)
	}
	var rows []Route
	if err := db.Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows=%d want 1", len(rows))
	}
	if rows[0].Excludes != nil {
		t.Fatalf("existing row excludes=%v want nil", rows[0].Excludes)
	}
	if rows[0].DevCIDRs != nil {
		t.Fatalf("existing row dev cidrs=%v want nil", rows[0].DevCIDRs)
	}
}

func TestForwardCIDR(t *testing.T) {
	cases := []struct {
		name             string
		devAddr, devMask string
		want             string
		ok               bool
	}{
		{"masks host bits", "192.168.202.99", "255.255.255.0", "192.168.202.0/24", true},
		{"slash thirty", "10.0.0.7", "255.255.255.252", "10.0.0.4/30", true},
		{"non-contiguous mask", "192.168.202.0", "255.0.255.0", "", false},
		{"malformed address", "not-an-ip", "255.255.255.0", "", false},
		{"ipv6", "2001:db8::1", "ffff:ffff::", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := forwardCIDR(tc.devAddr, tc.devMask)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("forwardCIDR(%q, %q)=(%q, %v) want (%q, %v)", tc.devAddr, tc.devMask, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func assertForwardCIDRs(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("forward cidrs=%v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("forward cidrs=%v want %v", got, want)
		}
	}
}

func TestRouteForwardCIDRsStorage(t *testing.T) {
	resetData(t)
	user, network, err := RegisterUser(User{Name: "route-forward"}, Net{Name: "@", DHCP: "192.168.202.0/24"}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { DeleteUserTree(user.ID, nil) })

	t.Run("single range keeps legacy columns", func(t *testing.T) {
		route := Route{NetID: network.ID, DstAddr: "10.0.0.0", DstMask: "255.0.0.0", NextHop: "192.168.202.1", Priority: 1}
		if !route.SetForwardCIDRs([]string{"192.168.202.0/24"}) {
			t.Fatal("SetForwardCIDRs rejected a valid range")
		}
		if route.DevAddr != "192.168.202.0" || route.DevMask != "255.255.255.0" {
			t.Fatalf("legacy columns=%s/%s", route.DevAddr, route.DevMask)
		}
		if route.DevCIDRs != nil {
			t.Fatalf("single range stored extra cidrs: %v", route.DevCIDRs)
		}
		if err := route.Create(); err != nil {
			t.Fatal(err)
		}
		got, err := GetRouteByRouteID(route.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.DevCIDRs != nil {
			t.Fatalf("round-trip stored extra cidrs: %v", got.DevCIDRs)
		}
		assertForwardCIDRs(t, got.ForwardCIDRs(), []string{"192.168.202.0/24"})
	})

	t.Run("multiple ranges store extras", func(t *testing.T) {
		want := []string{"192.168.202.0/28", "192.168.203.0/24"}
		route := Route{NetID: network.ID, DstAddr: "10.0.1.0", DstMask: "255.255.255.0", NextHop: "192.168.202.1", Priority: 2}
		if !route.SetForwardCIDRs(want) {
			t.Fatal("SetForwardCIDRs rejected valid ranges")
		}
		if route.DevAddr != "192.168.202.0" || route.DevMask != "255.255.255.240" {
			t.Fatalf("legacy columns=%s/%s", route.DevAddr, route.DevMask)
		}
		if len(route.DevCIDRs) != 1 || route.DevCIDRs[0] != "192.168.203.0/24" {
			t.Fatalf("extra cidrs=%v", route.DevCIDRs)
		}
		if err := route.Create(); err != nil {
			t.Fatal(err)
		}
		got, err := GetRouteByRouteID(route.ID)
		if err != nil {
			t.Fatal(err)
		}
		assertForwardCIDRs(t, got.ForwardCIDRs(), want)
	})

	t.Run("legacy row reads back", func(t *testing.T) {
		route := Route{NetID: network.ID, DevAddr: "192.168.202.99", DevMask: "255.255.255.0", DstAddr: "10.0.2.0", DstMask: "255.255.255.0", NextHop: "192.168.202.1", Priority: 3}
		if err := route.Create(); err != nil {
			t.Fatal(err)
		}
		got, err := GetRouteByRouteID(route.ID)
		if err != nil {
			t.Fatal(err)
		}
		assertForwardCIDRs(t, got.ForwardCIDRs(), []string{"192.168.202.0/24"})
	})
}

func TestRouteExcludesRoundTrip(t *testing.T) {
	resetData(t)
	user, network, err := RegisterUser(User{Name: "route-excludes"}, Net{Name: "@", DHCP: "192.168.202.0/24"}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { DeleteUserTree(user.ID, nil) })

	want := []string{"192.168.202.8/29", "192.168.202.64/26"}
	route := Route{
		NetID:    network.ID,
		DevAddr:  "192.168.202.0",
		DevMask:  "255.255.255.0",
		DstAddr:  "10.0.0.0",
		DstMask:  "255.0.0.0",
		NextHop:  "192.168.202.1",
		Priority: 1,
		Excludes: want,
	}
	if err := route.Create(); err != nil {
		t.Fatal(err)
	}
	if route.ID == 0 {
		t.Fatal("route id was not assigned")
	}
	got, err := GetRouteByRouteID(route.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Excludes) != len(want) || got.Excludes[0] != want[0] || got.Excludes[1] != want[1] {
		t.Fatalf("excludes=%v want %v", got.Excludes, want)
	}
}
