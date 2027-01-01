package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func connectionAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"ssh_host_key":      hostKeyAttribute(),
		"adapter":           schema.StringAttribute{Computed: true, Description: "DBackup adapter identifier."},
		"provided":          schema.BoolAttribute{Computed: true, Description: "Shared with this tenant by another tenant."},
		"host_local":        schema.BoolAttribute{Computed: true, Description: "Marked host-local by DBackup. Null for provided connections."},
		"credential_id":     schema.StringAttribute{Computed: true, Description: "Visible primary credential reference."},
		"ssh_credential_id": schema.StringAttribute{Computed: true, Description: "Visible SSH credential reference."},
		"config":            schema.MapAttribute{Computed: true, ElementType: types.StringType, Description: "Allowlisted public settings as strings, including SQLite path, local basePath and SFTP host, port, username and pathPrefix. Null for provided connections. Secrets, URLs and unknown fields are omitted."},
	}
}

// Never copy arbitrary saved config into lookup state, even if the server
// currently redacts secrets. New adapter fields default to private.
func publicKeys(adapter string) []string {
	switch adapter {
	case "local-filesystem":
		return []string{"basePath"}
	case "sqlite":
		return strings.Fields("mode path host port username authType verifyHostKey")
	case "sftp", "rsync", "ftp", "smb":
		return strings.Fields("host port username pathPrefix authType verifyHostKey share tls trustServerCertificate")
	case "s3-aws", "s3-generic", "s3-r2", "s3-hetzner":
		return strings.Fields("bucket region pathPrefix forcePathStyle")
	case "docker-volume":
		return strings.Fields("connectionMode sshHost sshPort sshUsername verifyHostKey volumeName")
	case "email":
		return strings.Fields("host port secure")
	}
	if slices.Contains(kinds["database"], adapter) {
		return strings.Fields("host port connectionMode fileTransferMode sshHost sshPort sshUsername verifyHostKey tls")
	}
	return nil
}

func connectionFields(ctx context.Context, r remoteAdapter) (lookupFields, error) {
	provided := len(r.Provided) > 0 && string(r.Provided) != "null" && string(r.Provided) != "false"
	result := lookupFields{"ssh_host_key": types.ObjectNull(hostKeyType().AttrTypes), "adapter": str(r.AdapterID), "provided": types.BoolValue(provided), "host_local": types.BoolNull(), "credential_id": types.StringNull(), "ssh_credential_id": types.StringNull(), "config": types.MapNull(types.StringType)}
	if provided {
		return result, nil
	}
	result["host_local"] = types.BoolValue(r.HostLocal != "")
	result["credential_id"] = str(r.PrimaryCredentialID)
	result["ssh_credential_id"] = str(r.SSHCredentialID)
	var raw map[string]any
	if json.Unmarshal([]byte(r.Config), &raw) != nil || raw == nil {
		return nil, errors.New("unexpected connection configuration")
	}
	public := map[string]string{}
	for _, k := range publicKeys(r.AdapterID) {
		switch v := raw[k].(type) {
		case string:
			if strings.Contains(v, "://") || strings.ContainsAny(v, "\r\n") || ((k == "host" || k == "sshHost") && strings.Contains(v, "@")) {
				continue
			}
			public[k] = v
		case bool, float64:
			public[k] = fmt.Sprint(v)
		}
	}
	cfg, d := types.MapValueFrom(ctx, types.StringType, public)
	if d.HasError() {
		return nil, errors.New("cannot map public connection settings")
	}
	result["config"] = cfg
	key, err := hostKey(r.AdapterID, public, r.Metadata)
	if err != nil {
		return nil, err
	}
	result["ssh_host_key"] = key
	return result, nil
}
