package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_unbound_forward",
		Filename: "unbound_forward.tf",
		Fetch:    fetchUnboundForward,
	})
}

func fetchUnboundForward(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	// Plain forwards and DNS-over-TLS entries are listed by separate endpoints.
	raw := map[string]json.RawMessage{}
	for _, endpoint := range []string{"/unbound/settings/searchForward", "/unbound/settings/searchDot"} {
		rows, err := f.ListRows(ctx, endpoint)
		if err != nil {
			return nil, err
		}
		maps.Copy(raw, rows)
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Unbound().GetForward(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("unbound_forward %s: %w", uuid, err)
		}
		label := tracker.Derive(d.Domain, d.Server, uuid)
		hcl := fmt.Sprintf(`resource "opnsense_unbound_forward" %s {
  enabled     = %s
  type        = %s
  domain      = %s
  server_ip   = %s
  server_port = %s
  verify_cn   = %s
}
`, hclString(label), hclBool(stringToBool(d.Enabled)),
			hclString(forwardType(d.Type.String())),
			hclString(d.Domain), hclString(d.Server),
			hclInt(stringToInt64Default(d.Port, -1)),
			hclString(d.VerifyCN))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}

// forwardType mirrors the provider: the API's "forward" is the schema's "query".
func forwardType(s string) string {
	if s == "dot" {
		return "dot"
	}
	return "query"
}
