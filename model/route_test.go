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

func TestInitializeAddsMissingRouteExcludesColumn(t *testing.T) {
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
	if db.Migrator().HasColumn(&Route{}, "excludes") {
		t.Fatal("excludes column already present")
	}
	if err := InitializeSchema(db); err != nil {
		t.Fatal(err)
	}
	if !db.Migrator().HasColumn(&Route{}, "excludes") {
		t.Fatal("excludes column was not added")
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
