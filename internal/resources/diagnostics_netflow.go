package resources

import (
	"context"
	"fmt"
	"slices"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_diagnostics_netflow",
		Filename: "diagnostics_netflow.tf",
		Fetch:    fetchDiagnosticsNetflow,
	})
}

func fetchDiagnosticsNetflow(ctx context.Context, f Fetcher, _ LabelTracker) ([]Entry, error) {
	res, err := f.Client().Diagnostics().NetflowGetConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("diagnostics_netflow: %w", err)
	}
	d := res.Netflow
	hcl := fmt.Sprintf(`resource "opnsense_diagnostics_netflow" %s {
  enabled                = %s
  version                = %s
  active_timeout         = %s
  inactive_timeout       = %s
  interfaces             = %s
  egress_only_interfaces = %s
  targets                = %s
}
`, hclString("settings"),
		hclBool(stringToBool(d.Collect.Enable)),
		hclString(d.Capture.Version.String()),
		hclInt(stringToInt64Default(d.ActiveTimeout, -1)),
		hclInt(stringToInt64Default(d.InactiveTimeout, -1)),
		hclSet([]string(d.Capture.Interfaces)),
		hclSet([]string(d.Capture.EgressOnly)),
		hclSet(netflowTargets(d.Collect.Enable, d.Capture.Targets)))
	return []Entry{{UUID: "netflow_settings", Label: "settings", HCL: hcl}}, nil
}

// netflowTargets mirrors the provider: with local collection on, OPNsense adds
// its own collector target, which the provider hides.
func netflowTargets(enabled string, targets []string) []string {
	if !stringToBool(enabled) {
		return targets
	}
	return slices.DeleteFunc(slices.Clone(targets), func(t string) bool { return t == "127.0.0.1:2056" })
}
