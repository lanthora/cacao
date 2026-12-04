package api

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lanthora/cacao/model"
)

func routeInsertBody(network uint, cidrs, excludes string) string {
	return fmt.Sprintf(`{"netid":%d,"cidrs":%s,"dstaddr":"10.0.0.0","dstmask":"255.0.0.0","nexthop":"192.168.202.1","priority":1,"excludes":%s}`, network, cidrs, excludes)
}

func TestRouteInsertAndShowExcludes(t *testing.T) {
	user, network, err := model.RegisterUser(model.User{Name: "route-api-exclude"}, model.Net{Name: "@", DHCP: "192.168.202.0/24"}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { model.DeleteUserTree(user.ID, nil) })

	response := databaseRequest(t, RouteInsert, routeInsertBody(network.ID, `["192.168.202.0/24"]`, `["192.168.202.8/29"]`), &user, nil)
	if got := responseStatus(t, response); got != Success {
		t.Fatalf("insert status=%d: %s", got, response.Body.String())
	}

	response = databaseRequest(t, RouteShow, `{}`, &user, nil)
	if got := responseStatus(t, response); got != Success {
		t.Fatalf("show status=%d: %s", got, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "192.168.202.8/29") {
		t.Fatalf("show missing excludes: %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"cidrs":["192.168.202.0/24"]`) {
		t.Fatalf("show missing cidrs: %s", response.Body.String())
	}

	routes, err := model.GetRoutesByUserID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 {
		t.Fatalf("routes=%d want 1", len(routes))
	}
	if routes[0].DevAddr != "192.168.202.0" || routes[0].DevMask != "255.255.255.0" {
		t.Fatalf("single range=%s/%s", routes[0].DevAddr, routes[0].DevMask)
	}
	if routes[0].DevCIDRs != nil {
		t.Fatalf("single range stored extra ranges: %v", routes[0].DevCIDRs)
	}
}

func TestRouteInsertMultipleDeviceCIDRs(t *testing.T) {
	user, network, err := model.RegisterUser(model.User{Name: "route-api-multi"}, model.Net{Name: "@", DHCP: "192.168.202.0/24"}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { model.DeleteUserTree(user.ID, nil) })

	body := routeInsertBody(network.ID, `["192.168.202.0/28","192.168.203.0/24"]`, `["192.168.203.128/25"]`)
	response := databaseRequest(t, RouteInsert, body, &user, nil)
	if got := responseStatus(t, response); got != Success {
		t.Fatalf("insert status=%d: %s", got, response.Body.String())
	}

	response = databaseRequest(t, RouteShow, `{}`, &user, nil)
	if got := responseStatus(t, response); got != Success {
		t.Fatalf("show status=%d: %s", got, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"cidrs":["192.168.202.0/28","192.168.203.0/24"]`) {
		t.Fatalf("show missing multiple cidrs: %s", response.Body.String())
	}

	routes, err := model.GetRoutesByUserID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 {
		t.Fatalf("routes=%d want 1", len(routes))
	}
	if routes[0].DevAddr != "192.168.202.0" || routes[0].DevMask != "255.255.255.240" {
		t.Fatalf("first range=%s/%s", routes[0].DevAddr, routes[0].DevMask)
	}
	if len(routes[0].DevCIDRs) != 1 || routes[0].DevCIDRs[0] != "192.168.203.0/24" {
		t.Fatalf("extra ranges=%v", routes[0].DevCIDRs)
	}
}

func TestRouteInsertNormalizesDeviceCIDRs(t *testing.T) {
	user, network, err := model.RegisterUser(model.User{Name: "route-api-normalize"}, model.Net{Name: "@", DHCP: "192.168.202.0/24"}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { model.DeleteUserTree(user.ID, nil) })

	body := routeInsertBody(network.ID, `["192.168.202.99/28","192.168.202.99/28"]`, `[]`)
	response := databaseRequest(t, RouteInsert, body, &user, nil)
	if got := responseStatus(t, response); got != Success {
		t.Fatalf("insert status=%d: %s", got, response.Body.String())
	}

	routes, err := model.GetRoutesByUserID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 {
		t.Fatalf("routes=%d want 1", len(routes))
	}
	if routes[0].DevAddr != "192.168.202.96" || routes[0].DevMask != "255.255.255.240" {
		t.Fatalf("normalized range=%s/%s", routes[0].DevAddr, routes[0].DevMask)
	}
	if routes[0].DevCIDRs != nil {
		t.Fatalf("duplicate range stored as extra: %v", routes[0].DevCIDRs)
	}
}

func TestRouteInsertRejectsExcludeOutsideForward(t *testing.T) {
	user, network, err := model.RegisterUser(model.User{Name: "route-api-outside"}, model.Net{Name: "@", DHCP: "192.168.202.0/24"}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { model.DeleteUserTree(user.ID, nil) })

	cases := []struct {
		cidrs    string
		excludes string
	}{
		{`["192.168.202.0/24"]`, `["192.168.203.0/24"]`},
		{`["192.168.202.0/24"]`, `["192.168.202.0/16"]`},
		{`["192.168.202.0/24"]`, `["not-a-cidr"]`},
		{`["192.168.202.0/24"]`, `["192.168.202.8"]`},
		{`["192.168.202.0/28","192.168.203.0/24"]`, `["192.168.204.0/24"]`},
	}
	for _, tc := range cases {
		response := databaseRequest(t, RouteInsert, routeInsertBody(network.ID, tc.cidrs, tc.excludes), &user, nil)
		if got := responseStatus(t, response); got != RouteExcludeOutOfRange {
			t.Fatalf("cidrs=%s excludes=%s status=%d want %d: %s", tc.cidrs, tc.excludes, got, RouteExcludeOutOfRange, response.Body.String())
		}
	}

	routes, err := model.GetRoutesByUserID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 0 {
		t.Fatalf("invalid exclude persisted %d routes", len(routes))
	}
}

func TestRouteInsertRejectsInvalidDeviceCIDRs(t *testing.T) {
	user, network, err := model.RegisterUser(model.User{Name: "route-api-cidrs"}, model.Net{Name: "@", DHCP: "192.168.202.0/24"}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { model.DeleteUserTree(user.ID, nil) })

	for _, cidrs := range []string{`[]`, `["not-a-cidr"]`, `["192.168.202.0"]`, `["2001:db8::/32"]`, `["192.168.202.0/24","192.168.203.0/24","bad"]`} {
		response := databaseRequest(t, RouteInsert, routeInsertBody(network.ID, cidrs, `[]`), &user, nil)
		if got := responseStatus(t, response); got != InvalidIPAddress {
			t.Fatalf("cidrs=%s status=%d want %d: %s", cidrs, got, InvalidIPAddress, response.Body.String())
		}
	}

	response := databaseRequest(t, RouteInsert, fmt.Sprintf(`{"netid":%d,"dstaddr":"10.0.0.0","dstmask":"255.0.0.0","nexthop":"192.168.202.1"}`, network.ID), &user, nil)
	if got := responseStatus(t, response); got != InvalidIPAddress {
		t.Fatalf("missing cidrs status=%d want %d: %s", got, InvalidIPAddress, response.Body.String())
	}

	routes, err := model.GetRoutesByUserID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 0 {
		t.Fatalf("invalid cidrs persisted %d routes", len(routes))
	}
}
