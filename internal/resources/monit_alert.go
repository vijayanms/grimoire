package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_monit_alert",
		Filename: "monit_alert.tf",
		Fetch:    fetchMonitAlert,
	})
}

func fetchMonitAlert(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	raw, err := f.ListRows(ctx, "/monit/settings/searchAlert")
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Monit().GetAlert(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("monit_alert %s: %w", uuid, err)
		}
		label := tracker.Derive("", d.Description, uuid)
		hcl := fmt.Sprintf(`resource "opnsense_monit_alert" %s {
  enabled     = %s
  recipient   = %s
  not_on      = %s
  events      = %s
  format      = %s
  reminder    = %s
  description = %s
}
`, hclString(label),
			hclBool(stringToBool(d.Enabled)),
			hclString(d.Recipient),
			hclBool(stringToBool(d.Noton)),
			hclSet([]string(d.Events)),
			hclString(d.Format),
			hclIntOrNull(d.Reminder),
			hclString(d.Description))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}
