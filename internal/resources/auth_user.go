package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_auth_user",
		Filename: "auth_user.tf",
		Fetch:    fetchAuthUser,
	})
}

func fetchAuthUser(ctx context.Context, f Fetcher, tracker LabelTracker) ([]Entry, error) {
	raw, err := f.ListRows(ctx, "/auth/user/search")
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for uuid := range raw {
		d, err := f.Client().Auth().GetUser(ctx, uuid)
		if err != nil {
			return nil, fmt.Errorf("auth_user %s: %w", uuid, err)
		}
		label := tracker.Derive(d.Name, "", uuid)
		hcl := fmt.Sprintf(`resource "opnsense_auth_user" %s {
  name              = %s
  enabled           = %s
  full_name         = %s
  email             = %s
  comment           = %s
  expires           = %s
  authorized_keys   = %s
  shell             = %s
  landing_page      = %s
  language          = %s
  privileges        = %s
  group_memberships = %s
}
`, hclString(label),
			hclString(d.Name),
			hclBool(!stringToBool(d.Disabled)),
			hclString(d.Fullname),
			hclString(d.Email),
			hclString(d.Comment),
			hclString(d.Expires),
			hclString(d.AuthorizedKeys),
			hclString(d.Shell.String()),
			hclString(d.LandingPage),
			hclString(d.Language.String()),
			hclSet([]string(d.Privilege)),
			hclSet([]string(d.GroupMemberships)))
		entries = append(entries, Entry{UUID: uuid, Label: label, HCL: hcl})
	}
	return entries, nil
}
