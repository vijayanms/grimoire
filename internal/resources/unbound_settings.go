package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_unbound_settings",
		Filename: "unbound_settings.tf",
		Fetch:    fetchUnboundSettings,
	})
}

func fetchUnboundSettings(ctx context.Context, f Fetcher, _ LabelTracker) ([]Entry, error) {
	res, err := f.Client().Unbound().SettingsGet(ctx)
	if err != nil {
		return nil, fmt.Errorf("unbound_settings: %w", err)
	}
	d := res.Unbound
	hcl := fmt.Sprintf(`resource "opnsense_unbound_settings" %s {
  general = {
    enabled                       = %s
    port                          = %s
    enable_dnssec                 = %s
    enable_dns64                  = %s
    dns64_prefix                  = %s
    no_a_records                  = %s
    register_dhcp_leases          = %s
    dhcp_domain_override          = %s
    register_dhcp_static_mappings = %s
    register_ipv6_link_local      = %s
    register_systems_records      = %s
    enable_txt_support            = %s
    enable_reload_cache_flush     = %s
    local_zone_type               = %s
    enable_wpad                   = %s
    listen_interfaces             = %s
    outgoing_interfaces           = %s
  }
  advanced = {
    hide_identity          = %s
    hide_version           = %s
    enable_prefetch_key    = %s
    dnssec_stripped        = %s
    aggressive_nsec        = %s
    qname_min_strict       = %s
    outgoing_num_tcp       = %s
    incoming_num_tcp       = %s
    num_queries_per_thread = %s
    outgoing_range         = %s
    jostle_timeout         = %s
    discard_timeout        = %s
    private_domains        = %s
    private_addresses      = %s
    insecure_domains       = %s
    serve_expired = {
      enabled                 = %s
      record_reply_ttl        = %s
      ttl                     = %s
      reset_ttl               = %s
      client_response_timeout = %s
    }
    logging = {
      extended_statistics = %s
      log_queries         = %s
      log_replies         = %s
      tag_query_reply     = %s
      log_servfail        = %s
      log_local_actions   = %s
      verbosity_level     = %s
      validation_level    = %s
    }
    cache = {
      enable_prefetch          = %s
      unwanted_reply_threshold = %s
      msg_cache_size           = %s
      rrset_cache_size         = %s
      max_ttl                  = %s
      max_negative_ttl         = %s
      min_ttl                  = %s
      host_ttl                 = %s
      keep_probing_hosts       = %s
      num_hosts                = %s
    }
  }
  acls = {
    default_action = %s
  }
  dnsbl = {
    enabled             = %s
    force_safe_search   = %s
    destination_address = %s
    return_nxdomain     = %s
    type                = %s
    blocklists          = %s
    whitelist_domains   = %s
    blocklist_domains   = %s
    wildcard_domains    = %s
  }
  forwarding = {
    enabled = %s
  }
}
`, hclString("settings"),
		hclBool(stringToBool(d.General.Enabled)),
		hclIntOrNull(d.General.Port),
		hclBool(stringToBool(d.General.DNSSEC)),
		hclBool(stringToBool(d.General.DNS64)),
		hclString(d.General.DNS64Prefix),
		hclBool(stringToBool(d.General.NoARecords)),
		hclBool(stringToBool(d.General.RegDHCP)),
		hclString(d.General.RegDHCPDomain),
		hclBool(stringToBool(d.General.RegDHCPStatic)),
		hclBool(!stringToBool(d.General.NoRegLLAddr6)),
		hclBool(!stringToBool(d.General.NoRegRecords)),
		hclBool(stringToBool(d.General.TXTSupport)),
		hclBool(stringToBool(d.General.CacheFlush)),
		hclString(d.General.LocalZoneType.String()),
		hclBool(stringToBool(d.General.EnableWPAD)),
		hclSet([]string(d.General.ActiveInterface)),
		hclSet([]string(d.General.OutgoingInterface)),
		hclBool(stringToBool(d.Advanced.HideIdentity)),
		hclBool(stringToBool(d.Advanced.HideVersion)),
		hclBool(stringToBool(d.Advanced.PrefetchKey)),
		hclBool(stringToBool(d.Advanced.DNSSECStripped)),
		hclBool(stringToBool(d.Advanced.AggressiveNSEC)),
		hclBool(stringToBool(d.Advanced.QnameMinStrict)),
		hclInt(stringToInt64Default(d.Advanced.OutgoingNumTCP, -1)),
		hclInt(stringToInt64Default(d.Advanced.IncomingNumTCP, -1)),
		hclInt(stringToInt64Default(d.Advanced.NumQueriesPerThread, -1)),
		hclInt(stringToInt64Default(d.Advanced.OutgoingRange, -1)),
		hclInt(stringToInt64Default(d.Advanced.JostleTimeout, -1)),
		hclInt(stringToInt64Default(d.Advanced.DiscardTimeout, -1)),
		hclSet([]string(d.Advanced.PrivateDomain)),
		hclSet([]string(d.Advanced.PrivateAddress)),
		hclSet([]string(d.Advanced.InsecureDomain)),
		hclBool(stringToBool(d.Advanced.ServeExpired)),
		hclString(d.Advanced.ServeExpiredReplyTTL),
		hclString(d.Advanced.ServeExpiredTTL),
		hclBool(stringToBool(d.Advanced.ServeExpiredTTLReset)),
		hclString(d.Advanced.ServeExpiredClientTimeout),
		hclBool(stringToBool(d.Advanced.ExtendedStatistics)),
		hclBool(stringToBool(d.Advanced.LogQueries)),
		hclBool(stringToBool(d.Advanced.LogReplies)),
		hclBool(stringToBool(d.Advanced.LogTagQueryReply)),
		hclBool(stringToBool(d.Advanced.LogServFail)),
		hclBool(stringToBool(d.Advanced.LogLocalActions)),
		hclInt(stringToInt64Default(d.Advanced.LogVerbosity.String(), -1)),
		hclInt(stringToInt64Default(d.Advanced.ValLogLevel.String(), -1)),
		hclBool(stringToBool(d.Advanced.Prefetch)),
		hclInt(stringToInt64Default(d.Advanced.UnwantedReplyThreshold, -1)),
		hclString(d.Advanced.MsgCacheSize),
		hclString(d.Advanced.RRSetCacheSize),
		hclInt(stringToInt64Default(d.Advanced.CacheMaxTTL, -1)),
		hclInt(stringToInt64Default(d.Advanced.CacheMaxNegativeTTL, -1)),
		hclInt(stringToInt64Default(d.Advanced.CacheMinTTL, -1)),
		hclInt(stringToInt64Default(d.Advanced.InfraHostTTL, -1)),
		hclBool(stringToBool(d.Advanced.InfraKeepProbing)),
		hclInt(stringToInt64Default(d.Advanced.InfraCacheNumHosts, -1)),
		hclString(d.ACLs.DefaultAction.String()),
		hclBool(stringToBool(d.DNSBL.Enabled)),
		hclBool(stringToBool(d.DNSBL.SafeSearch)),
		hclString(d.DNSBL.Address),
		hclBool(stringToBool(d.DNSBL.NXDomain)),
		hclSet([]string(d.DNSBL.Type)),
		hclSet([]string(d.DNSBL.Lists)),
		hclSet([]string(d.DNSBL.Whitelists)),
		hclSet([]string(d.DNSBL.Blocklists)),
		hclSet([]string(d.DNSBL.Wildcards)),
		hclBool(stringToBool(d.Forwarding.Enabled)))
	return []Entry{{UUID: "unbound_settings", Label: "settings", HCL: hcl}}, nil
}
