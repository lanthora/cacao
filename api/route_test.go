package api

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lanthora/cacao/model"
)

func routeInsertBody(network uint, excludes string) string {
	return fmt.Sprintf(`{"netid":%d,"devaddr":"192.168.202.0","devmask":"255.255.255.0","dstaddr":"10.0.0.0","dstmask":"255.0.0.0","nexthop":"192.168.202.1","priority":1,"excludes":%s}`, network, excludes)
}

func TestRouteInsertAndShowExcludes(t *testing.T) {
	user, network, err := model.RegisterUser(model.User{Name: "route-api-exclude"}, model.Net{Name: "@", DHCP: "192.168.202.0/24"}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { model.DeleteUserTree(user.ID, nil) })

	response := databaseRequest(t, RouteInsert, routeInsertBody(network.ID, `["192.168.202.8/29"]`), &user, nil)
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
}

func TestRouteInsertRejectsExcludeOutsideForward(t *testing.T) {
	user, network, err := model.RegisterUser(model.User{Name: "route-api-outside"}, model.Net{Name: "@", DHCP: "192.168.202.0/24"}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { model.DeleteUserTree(user.ID, nil) })

	for _, excludes := range []string{`["192.168.203.0/24"]`, `["192.168.202.0/16"]`, `["not-a-cidr"]`, `["192.168.202.8"]`} {
		response := databaseRequest(t, RouteInsert, routeInsertBody(network.ID, excludes), &user, nil)
		if got := responseStatus(t, response); got != RouteExcludeOutOfRange {
			t.Fatalf("excludes=%s status=%d want %d: %s", excludes, got, RouteExcludeOutOfRange, response.Body.String())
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
