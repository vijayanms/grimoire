package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_interfaces_assignment",
		Filename: "interfaces_assignment.tf",
		Fetch:    fetchInterfacesAssignment,
	})
}

func fetchInterfacesAssignment(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	raw, err := f.ListIdentifiers(ctx, "/interfaces/assignment/searchItem")
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Interfaces().GetAssignment(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("interfaces_assignment %s: %w", uuid, err)
		}
		label := tracker.Derive(uuid, d.Description, uuid)
		hcl := fmt.Sprintf(`resource "opnsense_interfaces_assignment" %s {
  device            = %s
  description       = %s
  enabled           = %s
  lock              = %s
  block_private     = %s
  block_bogons      = %s
  spoof_mac         = %s
  promiscuous       = %s
  mtu               = %s
  mss               = %s
  gateway_interface = %s
  ipv4_type         = %s
  ipv4_address      = %s
  ipv4_gateway      = %s
  ipv6_type         = %s
  ipv6_address      = %s
  ipv6_gateway      = %s
  dhcp_hostname     = %s
  track6_interface  = %s
  track6_prefix_id  = %s
}
`, hclString(label),
			hclString(d.Device.String()),
			hclStringOrNull(d.Description),
			hclBool(stringToBool(d.Enable)),
			hclBool(stringToBool(d.Lock)),
			hclBool(stringToBool(d.BlockPrivate)),
			hclBool(stringToBool(d.BlockBogons)),
			hclStringOrNull(d.SpoofMac),
			hclBool(stringToBool(d.Promiscuous)),
			hclInt(stringToInt64Default(d.MTU, -1)),
			hclInt(stringToInt64Default(d.MSS, -1)),
			hclBool(stringToBool(d.GatewayInterface)),
			hclStringOrNull(d.IPv4Type.String()),
			hclStringOrNull(d.IPv4Address),
			hclStringOrNull(d.Gateway.String()),
			hclStringOrNull(d.IPv6Type.String()),
			hclStringOrNull(d.IPv6Address),
			hclStringOrNull(d.GatewayV6.String()),
			hclStringOrNull(d.DhcpHostname),
			hclStringOrNull(d.Track6Interface.String()),
			hclStringOrNull(d.Track6PrefixId))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}
