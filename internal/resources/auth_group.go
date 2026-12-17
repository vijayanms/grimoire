package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_auth_group",
		Filename: "auth_group.tf",
		Fetch:    fetchAuthGroup,
	})
}

func fetchAuthGroup(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	raw, err := f.ListRows(ctx, "/auth/group/search")
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Auth().GetGroup(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("auth_group %s: %w", uuid, err)
		}
		label := tracker.Derive(d.Name, "", uuid)
		hcl := fmt.Sprintf(`resource "opnsense_auth_group" %s {
  name            = %s
  description     = %s
  privileges      = %s
  members         = %s
  source_networks = %s
}
`, hclString(label),
			hclString(d.Name),
			hclString(d.Description),
			hclSet([]string(d.Privilege)),
			hclSet([]string(d.Member)),
			hclSet([]string(d.SourceNetworks)))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}
