package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_mdnsrepeater_settings",
		Filename: "mdnsrepeater_settings.tf",
		Fetch:    fetchMDNSRepeaterSettings,
	})
}

func fetchMDNSRepeaterSettings(ctx context.Context, f Fetcher, _ LabelTracker) ([]Entry, error) {
	res, err := f.Client().Mdnsrepeater().SettingsGet(ctx)
	if err != nil {
		return nil, fmt.Errorf("mdnsrepeater_settings: %w", err)
	}
	d := res.MDNSRepeater
	hcl := fmt.Sprintf(`resource "opnsense_mdnsrepeater_settings" %s {
  enabled     = %s
  enable_carp = %s
  interfaces  = %s
  blocklist   = %s
}
`, hclString("settings"),
		hclBool(stringToBool(d.Enabled)),
		hclBool(stringToBool(d.EnableCarp)),
		hclSet([]string(d.Interfaces)),
		hclSet([]string(d.Blocklist)))
	return []Entry{{UUID: "mdnsrepeater_settings", Label: "settings", HCL: hcl}}, nil
}
