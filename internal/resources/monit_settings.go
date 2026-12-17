package resources

import (
	"context"
	"fmt"
)

func init() {
	Registry = append(Registry, ResourceDef{
		TFType:   "opnsense_monit_settings",
		Filename: "monit_settings.tf",
		Fetch:    fetchMonitSettings,
	})
}

func fetchMonitSettings(ctx context.Context, f Fetcher, _ LabelTracker) ([]Entry, error) {
	res, err := f.Client().Monit().SettingsGet(ctx)
	if err != nil {
		return nil, fmt.Errorf("monit_settings: %w", err)
	}
	d := res.Monit.General
	hcl := fmt.Sprintf(`resource "opnsense_monit_settings" %s {
  enabled                     = %s
  interval                    = %s
  start_delay                 = %s
  mail_servers                = %s
  mail_port                   = %s
  mail_username               = %s
  mail_ssl                    = %s
  mail_ssl_version            = %s
  mail_ssl_verify             = %s
  log_file                    = %s
  state_file                  = %s
  event_queue_path            = %s
  event_queue_slots           = %s
  httpd_enabled               = %s
  httpd_username              = %s
  httpd_port                  = %s
  httpd_allow                 = %s
  mmonit_url                  = %s
  mmonit_timeout              = %s
  mmonit_register_credentials = %s
}
`, hclString("settings"),
		hclBool(stringToBool(d.Enabled)),
		hclIntOrNull(d.Interval),
		hclIntOrNull(d.Startdelay),
		hclSet([]string(d.Mailserver)),
		hclIntOrNull(d.Port),
		hclString(d.Username),
		hclBool(stringToBool(d.Ssl)),
		hclString(d.SslVersion.String()),
		hclBool(stringToBool(d.SslVerify)),
		hclString(d.Logfile),
		hclString(d.Statefile),
		hclString(d.EventqueuePath),
		hclIntOrNull(d.EventqueueSlots),
		hclBool(stringToBool(d.HttpdEnabled)),
		hclString(d.HttpdUsername),
		hclIntOrNull(d.HttpdPort),
		hclSet([]string(d.HttpdAllow)),
		hclString(d.MmonitUrl),
		hclIntOrNull(d.MmonitTimeout),
		hclBool(stringToBool(d.MmonitRegisterCredentials)))
	return []Entry{{UUID: "monit_settings", Label: "settings", HCL: hcl}}, nil
}
