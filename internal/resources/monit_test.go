package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_monit_test",
		Filename: "monit_test.tf",
		Fetch:    fetchMonitTest,
	})
}

func fetchMonitTest(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	raw, err := f.ListRows(ctx, "/monit/settings/searchTest")
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Monit().GetTest(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("monit_test %s: %w", uuid, err)
		}
		label := tracker.Derive(d.Name, "", uuid)
		hcl := fmt.Sprintf(`resource "opnsense_monit_test" %s {
  name      = %s
  type      = %s
  condition = %s
  action    = %s
  path      = %s
}
`, hclString(label),
			hclString(d.Name),
			hclString(d.Type.String()),
			hclString(d.Condition),
			hclString(d.Action.String()),
			hclString(d.Path))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}
