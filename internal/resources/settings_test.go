package resources

import (
	"context"
	"strings"
	"testing"
)

// Each fetcher renders one block of its own type and never writes a password.
func TestFetchSingletonSettings(t *testing.T) {
	const secret = "s3cr3t-value"
	cases := []struct {
		tfType, path, body, want string
		fetch                    func(context.Context, Fetcher, LabelTracker) ([]Entry, error)
	}{
		{"opnsense_unbound_settings", "/api/unbound/settings/get", `{"unbound":{"general":{"enabled":"1","port":""}}}`, "= null", fetchUnboundSettings},
		{"opnsense_syslog_settings", "/api/syslog/settings/get", `{"syslog":{"general":{"enabled":"1","maxfilesize":""}}}`, "max_file_size = 0", fetchSyslogSettings},
		{"opnsense_mdnsrepeater_settings", "/api/mdnsrepeater/settings/get", `{"mdnsrepeater":{"enabled":"1"}}`, "enabled     = true", fetchMDNSRepeaterSettings},
		{"opnsense_diagnostics_netflow", "/api/diagnostics/netflow/getconfig", `{"netflow":{"collect":{"enable":"1"},"activeTimeout":"1800"}}`, "active_timeout         = 1800", fetchDiagnosticsNetflow},
		{"opnsense_monit_settings", "/api/monit/settings/get", `{"monit":{"general":{"enabled":"0","password":"` + secret + `","httpdPassword":"` + secret + `"}}}`, "= false", fetchMonitSettings},
	}
	for _, c := range cases {
		f := newHTTPTestFetcher(t, map[string]string{c.path: c.body})
		entries, err := c.fetch(context.Background(), f, testTracker{})
		if err != nil {
			t.Fatalf("%s: %v", c.tfType, err)
		}
		hcl := entries[0].HCL
		if !validTFTypes[c.tfType] || !strings.HasPrefix(hcl, `resource "`+c.tfType+`" "settings"`) {
			t.Errorf("%s: wrong type:\n%s", c.tfType, hcl)
		}
		if !strings.Contains(hcl, c.want) || strings.Contains(hcl, secret) {
			t.Errorf("%s: want %q and no password:\n%s", c.tfType, c.want, hcl)
		}
	}
}

func TestNetflowTargetsHidesLocalCollector(t *testing.T) {
	in := []string{"127.0.0.1:2056", "192.0.2.1:2055"}
	if got := netflowTargets("1", in); len(got) != 1 || got[0] != "192.0.2.1:2055" {
		t.Errorf("enabled: got %v", got)
	}
	if got := netflowTargets("0", in); len(got) != 2 {
		t.Errorf("disabled: got %v", got)
	}
}
