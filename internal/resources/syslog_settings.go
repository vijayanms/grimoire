package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_syslog_settings",
		Filename: "syslog_settings.tf",
		Fetch:    fetchSyslogSettings,
	})
}

func fetchSyslogSettings(ctx context.Context, f Fetcher, _ LabelTracker) ([]Entry, error) {
	res, err := f.Client().Syslog().GeneralGet(ctx)
	if err != nil {
		return nil, fmt.Errorf("syslog_settings: %w", err)
	}
	d := res.Syslog.General
	hcl := fmt.Sprintf(`resource "opnsense_syslog_settings" %s {
  enabled       = %s
  log_local     = %s
  max_preserve  = %s
  max_file_size = %s
}
`, hclString("settings"),
		hclBool(stringToBool(d.Enabled)),
		hclBool(stringToBool(d.LogLocal)),
		hclInt(stringToInt64Default(d.MaxPreserve, -1)),
		hclInt(stringToInt64Default(d.MaxFileSize, 0)))
	return []Entry{{UUID: "syslog_settings", Label: "settings", HCL: hcl}}, nil
}
