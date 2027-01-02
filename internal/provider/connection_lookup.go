package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func connectionAttributes(kind string) map[string]schema.Attribute {
	attrs := map[string]schema.Attribute{
		"health_check_interval_minutes": schema.Int64Attribute{Computed: true, Description: "Saved override for checks after a successful connection check (DBackup 5.2.0). Null when inherited or unavailable."},
		"ssh_host_key":                  hostKeyAttribute(),
		"adapter":                       schema.StringAttribute{Computed: true, Description: "DBackup adapter identifier."},
		"provided":                      schema.BoolAttribute{Computed: true, Description: "Shared with this tenant by another tenant."},
		"host_local":                    schema.BoolAttribute{Computed: true, Description: "Marked host-local by DBackup. Null for provided connections."},
		"credential_id":                 schema.StringAttribute{Computed: true, Description: "Visible primary credential reference."},
		"ssh_credential_id":             schema.StringAttribute{Computed: true, Description: "Visible SSH credential reference."},
		"config":                        schema.MapAttribute{Computed: true, ElementType: types.StringType, Description: "Allowlisted public settings as strings, including SQLite path, local basePath and SFTP host, port, username and pathPrefix. Null for provided connections. Secrets, URLs and unknown fields are omitted."},
	}
	if kind == "database" {
		attrs["database_files"] = schema.MapAttribute{Computed: true, ElementType: types.StringType, Description: "Saved SQLite or Firebird file paths by database name. A legacy SQLite path uses its filename as the name. Null for other or provided sources."}
	}
	return attrs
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
	result := lookupFields{
		"health_check_interval_minutes": types.Int64Null(),
		"ssh_host_key":                  types.ObjectNull(hostKeyType().AttrTypes),
		"adapter":                       str(r.AdapterID),
		"provided":                      types.BoolValue(provided),
		"host_local":                    types.BoolNull(),
		"credential_id":                 types.StringNull(),
		"ssh_credential_id":             types.StringNull(),
		"config":                        types.MapNull(types.StringType),
	}
	if r.Type == "database" {
		result["database_files"] = types.MapNull(types.StringType)
	}
	if provided {
		return result, nil
	}
	result["health_check_interval_minutes"] = healthInterval(r.Metadata)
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
	if r.Type == "database" && fileAdapter(r.AdapterID) {
		files, err := readDatabaseFiles(ctx, r.AdapterID, raw)
		if err != nil {
			return nil, err
		}
		if files.IsNull() && r.AdapterID == "sqlite" && public["path"] != "" {
			file := public["path"]
			name := file[strings.LastIndexAny(file, "/\\")+1:]
			if name == "" {
				name = "database.sqlite"
			}
			values, diags := types.MapValueFrom(ctx, types.StringType, map[string]string{name: file})
			if diags.HasError() {
				return nil, errors.New("cannot map SQLite path")
			}
			files = values
		}
		result["database_files"] = files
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

// DBackup accepts numbers and numeric strings. An absent or invalid override
// inherits the global interval, which is not exposed by the REST API.
func healthInterval(metadata string) types.Int64 {
	var value struct{ HealthCheckIntervalMinutes any }
	if metadata == "" || json.Unmarshal([]byte(metadata), &value) != nil {
		return types.Int64Null()
	}
	minutes, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(value.HealthCheckIntervalMinutes)), 64)
	if err != nil || minutes < 1 || minutes > 1440 || minutes != float64(int64(minutes)) {
		return types.Int64Null()
	}
	return types.Int64Value(int64(minutes))
}
