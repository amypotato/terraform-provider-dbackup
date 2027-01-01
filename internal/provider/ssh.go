package provider

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func hostKeyAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{Computed: true, Description: "Saved SSH pin metadata. Null for provided connections and connections without an SSH endpoint. No live verification or trust changes.", Attributes: map[string]schema.Attribute{
		"verification_enabled": schema.BoolAttribute{Computed: true, Description: "DBackup verifies host keys by default."},
		"applies_to_endpoint":  schema.BoolAttribute{Computed: true, Description: "Verification is enabled and a saved pin matches the configured host and port. Compare its fingerprint with a trusted value."},
		"host":                 schema.StringAttribute{Computed: true, Description: "Host when the pin was saved."},
		"port":                 schema.Int64Attribute{Computed: true, Description: "Port when the pin was saved."},
		"algorithm":            schema.StringAttribute{Computed: true, Description: "Saved key type."},
		"fingerprint":          schema.StringAttribute{Computed: true, Description: "Saved key fingerprint, including stale pins."},
		"pinned_at":            schema.StringAttribute{Computed: true, Description: "Time the key was pinned."},
		"pinned_by":            schema.StringAttribute{Computed: true, Description: "Pin origin such as first-connect or accepted."},
		"changed_fingerprint":  schema.StringAttribute{Computed: true, Description: "Last different fingerprint recorded by DBackup. This is historical information."},
	}}
}

func hostKeyType() types.ObjectType { return hostKeyAttribute().GetType().(types.ObjectType) }

// Mirror DBackup 5.1's sshEndpointOf, including SQL Server's legacy file transfer.
func sshEndpoint(adapter string, c map[string]string) (string, int) {
	host, port := c["sshHost"], c["sshPort"]
	switch {
	case adapter == "sftp" || adapter == "rsync" || adapter == "sqlite" && c["mode"] == "ssh":
		host, port = c["host"], c["port"]
	case adapter == "mssql" && (c["connectionMode"] == "ssh" || c["fileTransferMode"] == "ssh"):
		if strings.TrimSpace(host) == "" {
			host = c["host"]
		}
	case c["connectionMode"] != "ssh":
		return "", 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(port))
	if err != nil || n < 1 || n > 65535 {
		n = 22
	}
	return strings.Trim(strings.TrimSpace(host), "[]"), n
}

func hostKey(adapter string, c map[string]string, metadata string) (types.Object, error) {
	null := types.ObjectNull(hostKeyType().AttrTypes)
	host, port := sshEndpoint(adapter, c)
	if host == "" {
		return null, nil
	}
	var m struct {
		SSHHostKeyChanged string
		SSHHostKeys       struct {
			Primary *struct {
				Host, Type, Key, Fingerprint, PinnedAt, PinnedBy string
				Port                                             int
			}
		}
	}
	if metadata != "" && json.Unmarshal([]byte(metadata), &m) != nil {
		return null, errors.New("invalid SSH host key metadata")
	}
	enabled := c["verifyHostKey"] != "false"
	fields := map[string]attr.Value{"verification_enabled": types.BoolValue(enabled), "applies_to_endpoint": types.BoolValue(false), "changed_fingerprint": str(m.SSHHostKeyChanged), "port": types.Int64Null()}
	for _, name := range []string{"host", "algorithm", "fingerprint", "pinned_at", "pinned_by"} {
		fields[name] = types.StringNull()
	}
	if p := m.SSHHostKeys.Primary; p != nil {
		if p.Host == "" || p.Type == "" || p.Key == "" || p.Fingerprint == "" || p.Port < 1 || p.Port > 65535 {
			return null, errors.New("incomplete SSH host key metadata")
		}
		fields["host"], fields["port"] = str(p.Host), types.Int64Value(int64(p.Port))
		fields["algorithm"], fields["fingerprint"] = str(p.Type), str(p.Fingerprint)
		fields["pinned_at"], fields["pinned_by"] = str(p.PinnedAt), str(p.PinnedBy)
		fields["applies_to_endpoint"] = types.BoolValue(enabled && port == p.Port && strings.EqualFold(host, p.Host))
	}
	value, d := types.ObjectValue(hostKeyType().AttrTypes, fields)
	if d.HasError() {
		return null, errors.New("cannot map SSH host key metadata")
	}
	return value, nil
}
