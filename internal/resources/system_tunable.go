package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_system_tunable",
		Filename: "system_tunable.tf",
		Fetch:    fetchSystemTunable,
	})
}

func fetchSystemTunable(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	raw, err := f.ListRows(ctx, "/core/tunables/search_item")
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Core().GetTunable(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("system_tunable %s: %w", uuid, err)
		}
		label := tracker.Derive(d.Tunable, "", uuid)
		hcl := fmt.Sprintf(`resource "opnsense_system_tunable" %s {
  tunable     = %s
  value       = %s
  description = %s
}
`, hclString(label),
			hclString(d.Tunable),
			hclString(d.Value),
			hclString(d.Description))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}
