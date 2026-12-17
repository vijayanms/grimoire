package resources

import (
	"context"
	"strings"
	"testing"
)

func TestFetchListedResources(t *testing.T) {
	const id = "11111111-2222-3333-4444-555555555555"
	cases := []struct {
		tfType, search, id, get, body, want string
		fetch                               func(context.Context, Fetcher, LabelTracker) ([]Entry, error)
	}{
		{"opnsense_interfaces_assignment", "/api/interfaces/assignment/searchItem", "opt1", "/api/interfaces/assignment/getItem/", `{"interface":{"descr":"iot","mtu":""}}`, "= -1", fetchInterfacesAssignment},
		{"opnsense_auth_user", "/api/auth/user/search", id, "/api/auth/user/get/", `{"user":{"name":"alice","password":"hash-value","disabled":"0"}}`, `"alice"`, fetchAuthUser},
		{"opnsense_auth_group", "/api/auth/group/search", id, "/api/auth/group/get/", `{"group":{"name":"admins"}}`, `"admins"`, fetchAuthGroup},
		{"opnsense_system_tunable", "/api/core/tunables/search_item", id, "/api/core/tunables/get_item/", `{"sysctl":{"tunable":"net.example","value":"0"}}`, `"net.example"`, fetchSystemTunable},
		{"opnsense_unbound_dnsbl", "/api/unbound/settings/search_dnsbl", id, "/api/unbound/settings/get_dnsbl/", `{"blocklist":{"description":"ads","cache_ttl":""}}`, `"ads"`, fetchUnboundDnsbl},
		{"opnsense_monit_alert", "/api/monit/settings/searchAlert", id, "/api/monit/settings/getAlert/", `{"alert":{"recipient":"ops@example.com","reminder":""}}`, "= null", fetchMonitAlert},
		{"opnsense_monit_service", "/api/monit/settings/searchService", id, "/api/monit/settings/getService/", `{"service":{"name":"disk"}}`, `"disk"`, fetchMonitService},
		{"opnsense_monit_test", "/api/monit/settings/searchTest", id, "/api/monit/settings/getTest/", `{"test":{"name":"cpu"}}`, `"cpu"`, fetchMonitTest},
		{"opnsense_syslog_destination", "/api/syslog/settings/searchDestinations", id, "/api/syslog/settings/getDestination/", `{"destination":{"hostname":"log.example.com","port":"514"}}`, "= 514", fetchSyslogDestination},
	}
	for _, c := range cases {
		f := newHTTPTestFetcher(t, map[string]string{c.search: rowsFixture(c.id), c.get + c.id: c.body})
		entries, err := c.fetch(context.Background(), f, testTracker{})
		if err != nil || len(entries) != 1 {
			t.Errorf("%s: %d entries, err %v", c.tfType, len(entries), err)
			continue
		}
		hcl := entries[0].HCL
		if entries[0].UUID != c.id || !validTFTypes[c.tfType] || !strings.HasPrefix(hcl, `resource "`+c.tfType+`" `) {
			t.Errorf("%s: wrong type or id:\n%s", c.tfType, hcl)
		}
		if !strings.Contains(hcl, c.want) || strings.Contains(hcl, "hash-value") {
			t.Errorf("%s: want %q and no password:\n%s", c.tfType, c.want, hcl)
		}
	}
}
