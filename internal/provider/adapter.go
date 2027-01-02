package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
	"terraform-provider-dbackup/internal/client/api"
)

// connectionKind binds resource and lookup operations to the same API filters.
type connectionKind struct{ name, kind, role string }

var connectionKinds = []connectionKind{
	{"source", "database", ""},
	{"destination", "storage", "DESTINATION"},
	{"directory_source", "storage", "SOURCE"},
	{"notification_channel", "notification", ""},
}

type adapterState struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Adapter     types.String `tfsdk:"adapter"`
	ConfigLists types.Map    `tfsdk:"config_lists"`
	Config      types.Map    `tfsdk:"config"`
	Credential  types.String `tfsdk:"credential_id"`
	SSH         types.String `tfsdk:"ssh_credential_id"`
	Secrets     types.Map    `tfsdk:"secrets_wo"`
	Version     types.Int64  `tfsdk:"secrets_wo_version"`
}

type remoteAdapter struct {
	client.Ref
	AdapterID, Type, StorageRole, Config, Metadata, PrimaryCredentialID, SSHCredentialID, HostLocal string
	LastStatus, LastHealthCheck                                                                     string
	Provided                                                                                        json.RawMessage
}

func (r remoteAdapter) isProvided() bool {
	return len(r.Provided) > 0 && string(r.Provided) != "null" && string(r.Provided) != "false"
}

func (a connectionKind) list(ctx context.Context, c *client.Client) ([]remoteAdapter, error) {
	kind, role := a.kind, a.role
	params := &api.ListAdaptersParams{Type: api.ListAdaptersParamsType(kind)}
	if role != "" {
		v := api.ListAdaptersParamsRole(role)
		params.Role = &v
	}
	list, e := client.Decode[[]remoteAdapter](c.ListAdapters(ctx, params))
	if e != nil {
		return nil, e
	}
	rows := []remoteAdapter{}
	for _, r := range list {
		if !client.ValidID(r.ID) || r.Name == "" || r.Type != kind || r.AdapterID == "" || (role != "" && r.StorageRole == "") {
			return nil, errors.New("incomplete adapter metadata")
		}
		if role == "" || r.StorageRole == role {
			rows = append(rows, r)
		}
	}
	return rows, nil
}

func wo(desc string) schema.MapAttribute {
	return schema.MapAttribute{Description: desc, Optional: true, WriteOnly: true, Sensitive: true, ElementType: types.StringType, Validators: []validator.Map{mapvalidator.SizeAtLeast(1)}}
}

func versionAttr() schema.Int64Attribute {
	return schema.Int64Attribute{Description: "Set alongside the write-only value. Change to rotate the secret.", Optional: true, Validators: []validator.Int64{int64validator.AtLeast(1)}}
}

func paired(data types.Map, version types.Int64) error {
	for _, v := range data.Elements() {
		if v.IsNull() {
			return errors.New("write-only fields must not be null")
		}
	}
	if !data.IsUnknown() && !version.IsUnknown() && data.IsNull() != version.IsNull() {
		return errors.New("provide the write-only argument and its version together")
	}
	return nil
}

func stringMap(m types.Map) map[string]string {
	result := map[string]string{}
	for k, v := range m.Elements() {
		result[k] = v.(types.String).ValueString()
	}
	return result
}

var secrets = strings.Fields("password token secret secretKey secretAccessKey accessKey accessKeyId apiKey webhookUrl uri passphrase privateKey sshPassword sshPrivateKey sshPassphrase clientSecret refreshToken authHeader customHeaders accountSid authToken appToken botToken accessToken userKey")
var boolOptions = strings.Fields("checkValues disableNotification disableSsl encrypt events forcePathStyle routines singleTransaction tls trustServerCertificate useVss verifyHostKey")
var numericOptions = strings.Fields("port sshPort expire messageThreadId requestTimeout retry")
var kinds = map[string][]string{
	"database":     strings.Fields("mysql mariadb postgres mongodb sqlite mssql azure-sql redis valkey firebird cloudflare-d1"),
	"storage":      strings.Fields("s3-aws s3-generic s3-r2 s3-hetzner google-drive dropbox onedrive sftp ftp webdav smb rsync docker-volume"),
	"notification": strings.Fields("discord slack teams generic-webhook gotify ntfy pushover telegram twilio-sms email"),
}

func isSecret(k string) bool {
	return slices.ContainsFunc(secrets, func(s string) bool { return strings.EqualFold(s, k) })
}

func options(s *adapterState) (body, error) {
	b := body{}
	for k, x := range s.Config.Elements() {
		if isSecret(k) {
			return nil, fmt.Errorf("%s belongs in secrets_wo or a credential profile", k)
		}
		if x.IsUnknown() {
			continue
		}
		if x.IsNull() {
			return nil, errors.New("config values must not be null")
		}
		v := x.(types.String).ValueString()
		switch {
		case slices.Contains(boolOptions, k):
			if v != "true" && v != "false" {
				return nil, fmt.Errorf("%s requires true or false", k)
			}
			b[k] = v == "true"
		case k == "priority" && !known(s.Adapter):
			continue
		case slices.Contains(numericOptions, k) || k == "priority" && s.Adapter.ValueString() != "pushover" ||
			k == "database" && (s.Adapter.ValueString() == "redis" || s.Adapter.ValueString() == "valkey"):
			n, e := strconv.Atoi(v)
			if e != nil || strconv.Itoa(n) != v {
				return nil, fmt.Errorf("%s requires a decimal integer", k)
			}
			b[k] = n
		default:
			b[k] = v
		}
	}
	for key, v := range s.ConfigLists.Elements() {
		if isSecret(key) || known(s.Adapter) && !listSetting(s.Adapter.ValueString(), key) {
			return nil, errors.New("config_lists supports email to and array-capable database selections only")
		}
		if _, ok := s.Config.Elements()[key]; ok {
			return nil, fmt.Errorf("configure %s in only one of config and config_lists", key)
		}
		if v.IsUnknown() {
			continue
		}
		if v.IsNull() {
			return nil, errors.New("config_lists entries must not be null")
		}
		items := v.(types.List).Elements()
		if key == "to" && len(items) == 0 {
			return nil, errors.New("email requires at least one recipient")
		}
		values := make([]string, len(items))
		for i, x := range items {
			if x.IsUnknown() {
				continue
			}
			value := x.(types.String).ValueString()
			if x.IsNull() || strings.TrimSpace(value) == "" {
				return nil, errors.New("config_lists requires nonempty strings")
			}
			values[i] = value
		}
		b[key] = values
	}
	return b, nil
}

func listSetting(adapter, key string) bool {
	if key == "to" {
		return adapter == "email"
	}
	return key == "database" && slices.Contains([]string{"mysql", "mariadb", "postgres", "mongodb", "mssql", "azure-sql", "cloudflare-d1", "firebird"}, adapter)
}

func validateAdapter(_ context.Context, s *adapterState) error {
	if e := paired(s.Secrets, s.Version); e != nil {
		return e
	}
	for k, v := range s.Secrets.Elements() {
		if !slices.Contains(secrets, k) || v.IsNull() {
			return errors.New("secrets_wo must contain only non-null DBackup secret fields")
		}
	}
	opts, e := options(s)
	if e != nil {
		return e
	}
	if s.Config.IsUnknown() || !known(s.Adapter) {
		return nil
	}
	var mode string
	switch s.Adapter.ValueString() {
	case "sqlite":
		mode = "mode"
	case "docker-volume":
		mode = "connectionMode"
	}
	if value := s.Config.Elements()[mode]; mode != "" && opts[mode] != "ssh" && (value == nil || !value.IsUnknown()) {
		return fmt.Errorf("local access requires a platform-admin session. Configure %s for SSH or reference an existing adapter", mode)
	}
	return validateSettings(s, opts)
}

func (a connectionKind) resource() resource.Resource {
	id := textAttr("DBackup adapter identifier. Changes replace the connection.", true, true)
	id.Validators = []validator.String{stringvalidator.OneOf(kinds[a.kind]...)}
	base := &managed[adapterState]{
		name:        a.name,
		description: "A DBackup " + a.kind + " connection. Use a saved credential or write-only secrets.",
		attrs: attributes{
			"name":               textAttr("Connection name.", true, false),
			"adapter":            id,
			"config":             schema.MapAttribute{Description: "Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write.", Optional: true, ElementType: types.StringType, Validators: []validator.Map{mapvalidator.SizeAtLeast(1)}},
			"config_lists":       schema.MapAttribute{Description: "Public ordered lists of strings. Use to for email recipients or database for MySQL, MariaDB, Postgres, MongoDB, MSSQL, Azure SQL, D1 and Firebird. Each key belongs in only one settings map.", Optional: true, ElementType: types.ListType{ElemType: types.StringType}, Validators: []validator.Map{mapvalidator.SizeAtLeast(1)}},
			"credential_id":      idAttr("Existing primary credential.", false, false),
			"ssh_credential_id":  idAttr("Existing SSH credential.", false, false),
			"secrets_wo":         wo("Inline secret fields such as password or webhookUrl. Never stored in state."),
			"secrets_wo_version": versionAttr(),
		},
		validate: validateAdapter,
		save:     a.save,
		read:     a.read,
		remove: func(ctx context.Context, c *client.Client, s *adapterState) error {
			return client.Done(c.DeleteAdapter(ctx, s.ID.ValueString()))
		},
	}
	if a.kind == "database" {
		return a.sourceResource(base)
	}
	return base
}

func (a connectionKind) save(ctx context.Context, c *client.Client, p, old, cfg *adapterState) (string, error) {
	return a.saveConnection(ctx, c, p, old, cfg, nil, false)
}

func (a connectionKind) saveConnection(ctx context.Context, c *client.Client, p, old, cfg *adapterState, files []databaseFile, filesChanged bool) (string, error) {
	if e := validateAdapter(ctx, cfg); e != nil {
		return "", e
	}
	b := body{"name": p.Name.ValueString()}
	// Let DBackup preserve saved secrets on public edits. A changed
	// address requires an explicit rotation before reuse is safe.
	rotate := old == nil || (!p.Version.IsNull() && !p.Version.Equal(old.Version))
	if rotate || filesChanged || !p.Config.Equal(old.Config) || !p.ConfigLists.Equal(old.ConfigLists) {
		opts, e := options(p)
		if e != nil {
			return "", e
		}
		if len(files) > 0 {
			opts["databases"] = files
		}
		if rotate {
			for k, v := range stringMap(cfg.Secrets) {
				opts[k] = v
			}
		}
		b["config"] = opts
	}
	if old == nil || !p.Credential.Equal(old.Credential) {
		b["primaryCredentialId"] = strPtr(p.Credential)
	}
	if old == nil || !p.SSH.Equal(old.SSH) {
		b["sshCredentialId"] = strPtr(p.SSH)
	}
	if old == nil {
		b["type"] = a.kind
		b["adapterId"] = p.Adapter.ValueString()
		if a.role != "" {
			b["storageRole"] = a.role
		}
		return client.Created(c.CreateAdapterWithBody(ctx, client.JSON, b.Reader()))
	}
	id := old.ID.ValueString()
	return id, client.Done(c.UpdateAdapterWithBody(ctx, id, client.JSON, b.Reader()))
}

func (a connectionKind) read(ctx context.Context, c *client.Client, s *adapterState) error {
	return a.readConnection(ctx, c, s, nil)
}

func (a connectionKind) readConnection(ctx context.Context, c *client.Client, s *adapterState, files *types.Map) error {
	rows, e := a.list(ctx, c)
	if e != nil {
		return e
	}
	for _, v := range rows {
		if v.ID != s.ID.ValueString() {
			continue
		}
		if (len(v.Provided) > 0 && string(v.Provided) != "null") || v.HostLocal != "" {
			return errors.New("provided and host-local connections can only be referenced as data sources")
		}
		var fields map[string]any
		if json.Unmarshal([]byte(v.Config), &fields) != nil || fields == nil {
			return errors.New("unexpected connection configuration")
		}
		if files != nil {
			*files = types.MapNull(types.StringType)
			if fileAdapter(v.AdapterID) {
				mapped, err := readDatabaseFiles(ctx, v.AdapterID, fields)
				if err != nil {
					return err
				}
				*files = mapped
				delete(fields, "databases")
			}
		}
		public := map[string]string{}
		lists := map[string][]string{}
		for k, val := range fields {
			if isSecret(k) || val == nil {
				continue
			}
			if k == "trustServerCertificate" && v.AdapterID == "ftp" && val == false && s.Config.Elements()[k] == nil {
				continue
			}
			switch items := val.(type) {
			case []any:
				if !listSetting(v.AdapterID, k) {
					return errors.New("unsupported list setting on connection")
				}
				values := make([]string, len(items))
				for i, item := range items {
					value, ok := item.(string)
					if !ok {
						return errors.New("expected a list of strings on connection")
					}
					values[i] = value
				}
				lists[k] = values
			case string, bool, float64:
				public[k] = fmt.Sprint(val)
			default:
				return errors.New("this connection uses a non-scalar setting unsupported by the provider")
			}
		}
		listType := types.ListType{ElemType: types.StringType}
		s.ConfigLists = types.MapNull(listType)
		if len(lists) > 0 {
			m, d := types.MapValueFrom(ctx, listType, lists)
			if d.HasError() {
				return errors.New("cannot map connection lists")
			}
			s.ConfigLists = m
		}
		s.Config = types.MapNull(types.StringType)
		if len(public) > 0 {
			config, diags := types.MapValueFrom(ctx, types.StringType, public)
			if diags.HasError() {
				return errors.New("cannot map connection settings")
			}
			s.Config = config
		}
		s.Name = str(v.Name)
		s.Adapter = str(v.AdapterID)
		s.Credential = str(v.PrimaryCredentialID)
		s.SSH = str(v.SSHCredentialID)
		return nil
	}
	return client.ErrAbsent
}

type credentialState struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Type        types.String `tfsdk:"type"`
	Description types.String `tfsdk:"description"`
	Data        types.Map    `tfsdk:"data_wo"`
	Version     types.Int64  `tfsdk:"data_wo_version"`
}

type credentialResource struct {
	*managed[credentialState]
}

var _ resource.ResourceWithModifyPlan = (*credentialResource)(nil)

// Imports and metadata-only updates need no secret. A new profile does.
func (c *credentialResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || !req.State.Raw.IsNull() {
		return
	}
	var version types.Int64
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("data_wo_version"), &version)...)
	if !resp.Diagnostics.HasError() && version.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("data_wo"), "Missing credential data", "Creating a credential requires data_wo and data_wo_version. Import an existing profile to manage its metadata.")
	}
}

func credential() resource.Resource {
	a := textAttr("Credential profile type.", true, true)
	a.Validators = []validator.String{stringvalidator.OneOf("USERNAME_PASSWORD", "SSH_KEY", "ACCESS_KEY", "TOKEN", "SMTP", "WEBHOOK")}
	profile := &managed[credentialState]{
		name:        "credential",
		description: "A saved login. Creation requires data_wo and data_wo_version. Import never reveals credentials.",
		attrs: attributes{
			"name":            textAttr("Profile name.", true, false),
			"description":     textAttr("Optional profile description.", false, false),
			"type":            a,
			"data_wo":         wo("Complete profile payload, e.g. username and password."),
			"data_wo_version": versionAttr(),
		}, validate: func(_ context.Context, s *credentialState) error { return paired(s.Data, s.Version) },
		save: func(ctx context.Context, c *client.Client, p, old, cfg *credentialState) (string, error) {
			b := body{"name": p.Name.ValueString(), "description": strPtr(p.Description)}
			if old == nil || !p.Version.Equal(old.Version) && !p.Version.IsNull() {
				if !known(cfg.Data) || !known(p.Version) {
					return "", errors.New("credential creation or rotation requires data_wo and data_wo_version")
				}
				b["data"] = stringMap(cfg.Data)
			}
			if old == nil {
				b["type"] = p.Type.ValueString()
				return client.Created(c.CreateCredentialProfileWithBody(ctx, client.JSON, b.Reader()))
			}
			id := old.ID.ValueString()
			return id, client.Done(c.UpdateCredentialProfileWithBody(ctx, id, client.JSON, b.Reader()))
		},
		read: func(ctx context.Context, c *client.Client, s *credentialState) error {
			r, e := client.Decode[client.Envelope[struct {
				client.Ref
				Type, Description string
			}]](c.GetCredentialProfile(ctx, s.ID.ValueString()))
			if errors.Is(e, client.Err404) {
				return client.ErrAbsent
			}
			if e != nil {
				return e
			}
			if r.Data.ID != s.ID.ValueString() || r.Data.Name == "" || r.Data.Type == "" {
				return errors.New("incomplete credential metadata")
			}
			s.Name = str(r.Data.Name)
			s.Description = str(r.Data.Description)
			s.Type = str(r.Data.Type)
			return nil
		}, remove: func(ctx context.Context, c *client.Client, s *credentialState) error {
			return client.Done(c.DeleteCredentialProfile(ctx, s.ID.ValueString()))
		}}
	return &credentialResource{profile}
}
