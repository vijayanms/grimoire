package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_monit_service",
		Filename: "monit_service.tf",
		Fetch:    fetchMonitService,
	})
}

func fetchMonitService(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	raw, err := f.ListRows(ctx, "/monit/settings/searchService")
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Monit().GetService(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("monit_service %s: %w", uuid, err)
		}
		label := tracker.Derive(d.Name, d.Description, uuid)
		hcl := fmt.Sprintf(`resource "opnsense_monit_service" %s {
  enabled       = %s
  name          = %s
  description   = %s
  type          = %s
  pidfile       = %s
  match         = %s
  path          = %s
  timeout       = %s
  start_timeout = %s
  address       = %s
  interface     = %s
  start         = %s
  stop          = %s
  tests         = %s
  depends       = %s
  poll_time     = %s
}
`, hclString(label),
			hclBool(stringToBool(d.Enabled)),
			hclString(d.Name),
			hclString(d.Description),
			hclString(d.Type.String()),
			hclString(d.Pidfile),
			hclString(d.Match),
			hclString(d.Path),
			hclInt(stringToInt64Default(d.Timeout, -1)),
			hclInt(stringToInt64Default(d.Starttimeout, -1)),
			hclString(d.Address),
			hclString(d.Interface.String()),
			hclString(d.Start),
			hclString(d.Stop),
			hclSet([]string(d.Tests)),
			hclSet([]string(d.Depends)),
			hclString(d.Polltime))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}
