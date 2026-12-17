package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_syslog_destination",
		Filename: "syslog_destination.tf",
		Fetch:    fetchSyslogDestination,
	})
}

func fetchSyslogDestination(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	raw, err := f.ListRows(ctx, "/syslog/settings/searchDestinations")
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Syslog().GetDestination(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("syslog_destination %s: %w", uuid, err)
		}
		label := tracker.Derive("", d.Description, uuid)
		hcl := fmt.Sprintf(`resource "opnsense_syslog_destination" %s {
  enabled     = %s
  transport   = %s
  hostname    = %s
  port        = %s
  levels      = %s
  facilities  = %s
  programs    = %s
  certificate = %s
  rfc5424     = %s
  description = %s
}
`, hclString(label),
			hclBool(stringToBool(d.Enabled)),
			hclString(d.Transport.String()),
			hclString(d.Hostname),
			hclInt(stringToInt64Default(d.Port, -1)),
			hclSet([]string(d.Level)),
			hclSet([]string(d.Facility)),
			hclSet([]string(d.Program)),
			hclString(d.Certificate.String()),
			hclBool(stringToBool(d.Rfc5424)),
			hclString(d.Description))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}
