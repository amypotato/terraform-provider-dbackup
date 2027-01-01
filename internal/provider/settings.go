package provider

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// Public fields required by DBackup 5.1.0. Credentials can supply login
// fields, and previously saved secrets are unavailable during import.
var requiredSettings = map[string][]string{
	"azure-sql": {"host"}, "cloudflare-d1": {"accountId"}, "firebird": {"host"},
	"s3-aws": {"bucket", "region"}, "s3-generic": {"bucket", "endpoint"},
	"s3-r2": {"bucket", "accountId"}, "s3-hetzner": {"bucket", "pathPrefix"},
	"sftp": {"host"}, "ftp": {"host"}, "rsync": {"host"}, "webdav": {"url"}, "smb": {"address"},
	"google-drive": {"clientId"}, "dropbox": {"clientId"}, "onedrive": {"clientId"},
	"gotify": {"serverUrl"}, "ntfy": {"topic"}, "telegram": {"chatId"},
	"twilio-sms": {"from", "to"}, "email": {"from", "to"},
}

var d1Account = regexp.MustCompile("^[0-9a-fA-F]{32}$")

func validateSettings(s *adapterState, opts body) error {
	adapter := s.Adapter.ValueString()
	fields := s.Config.Elements()
	for _, key := range requiredSettings[adapter] {
		if key == "to" && adapter == "email" {
			if s.ConfigLists.IsUnknown() || s.ConfigLists.Elements()[key] != nil {
				continue
			}
		}
		if v := fields[key]; v != nil && v.IsUnknown() {
			continue
		}
		if value, _ := opts[key].(string); strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s requires config.%s", adapter, key)
		}
	}
	for _, key := range []string{"port", "sshPort"} {
		if n, ok := opts[key].(int); ok && (n < 1 || n > 65535) {
			return fmt.Errorf("%s must be between 1 and 65535", key)
		}
	}
	choice := func(key string, allowed ...string) error {
		if value, ok := opts[key].(string); ok && !slices.Contains(allowed, value) {
			return fmt.Errorf("%s %s must be one of %s", adapter, key, strings.Join(allowed, ", "))
		}
		return nil
	}
	within := func(key string, low, high int) error {
		if value, ok := opts[key].(int); ok && (value < low || value > high) {
			return fmt.Errorf("%s %s must be between %d and %d", adapter, key, low, high)
		}
		return nil
	}
	for _, key := range []string{"serverUrl", "url", "endpoint", "avatarUrl"} {
		if value, ok := opts[key].(string); ok {
			u, err := url.Parse(value)
			if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
				return fmt.Errorf("%s must be an HTTP or HTTPS URL without embedded credentials", key)
			}
		}
	}
	if err := choice("connectionMode", "direct", "ssh"); err != nil {
		return err
	}
	if err := choice("sshAuthType", "password", "privateKey", "agent"); err != nil {
		return err
	}
	switch adapter {
	case "cloudflare-d1":
		if id, ok := opts["accountId"].(string); ok && !d1Account.MatchString(id) {
			return fmt.Errorf("cloudflare-d1 accountId requires 32 hexadecimal characters")
		}
	case "redis", "valkey":
		if err := within("database", 0, 15); err != nil {
			return err
		}
		return choice("mode", "standalone", "sentinel")
	case "mssql":
		return choice("fileTransferMode", "local", "ssh")
	case "sqlite", "rsync", "sftp":
		return choice("authType", "password", "privateKey", "agent")
	case "smb":
		return choice("maxProtocol", "SMB3", "SMB2", "NT1")
	case "s3-aws":
		return choice("storageClass", "STANDARD", "STANDARD_IA", "GLACIER", "DEEP_ARCHIVE")
	case "s3-r2":
		return choice("jurisdiction", "default", "eu", "fedramp")
	case "s3-hetzner":
		return choice("region", "fsn1", "nbg1", "hel1", "ash")
	case "generic-webhook":
		return choice("method", "POST", "PUT", "PATCH", "GET", "HEAD")
	case "telegram":
		return choice("parseMode", "HTML", "Markdown")
	case "email":
		return choice("secure", "none", "ssl", "starttls")
	case "gotify":
		return within("priority", 0, 10)
	case "ntfy":
		return within("priority", 1, 5)
	case "pushover":
		if err := choice("priority", "lowest", "low", "normal", "high"); err != nil {
			return err
		}
		if err := choice("failurePriority", "normal", "high", "emergency"); err != nil {
			return err
		}
		if err := within("retry", 30, 10800); err != nil {
			return err
		}
		return within("expire", 30, 10800)
	}
	return nil
}
