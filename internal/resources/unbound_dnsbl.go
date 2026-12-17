package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_unbound_dnsbl",
		Filename: "unbound_dnsbl.tf",
		Fetch:    fetchUnboundDnsbl,
	})
}

func fetchUnboundDnsbl(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	raw, err := f.ListRows(ctx, "/unbound/settings/search_dnsbl")
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Unbound().GetBlocklist(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("unbound_dnsbl %s: %w", uuid, err)
		}
		label := tracker.Derive("", d.Description, uuid)
		hcl := fmt.Sprintf(`resource "opnsense_unbound_dnsbl" %s {
  enabled     = %s
  type        = %s
  lists       = %s
  allowlists  = %s
  blocklists  = %s
  wildcards   = %s
  source_nets = %s
  address     = %s
  nxdomain    = %s
  cache_ttl   = %s
  description = %s
}
`, hclString(label),
			hclBool(stringToBool(d.Enabled)),
			hclSet([]string(d.Type)),
			hclSet([]string(d.Lists)),
			hclSet([]string(d.Allowlists)),
			hclSet([]string(d.Blocklists)),
			hclSet([]string(d.Wildcards)),
			hclSet([]string(d.SourceNets)),
			hclString(d.Address),
			hclBool(stringToBool(d.NXDomain)),
			hclInt(stringToInt64Default(d.CacheTTL, -1)),
			hclString(d.Description))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}
