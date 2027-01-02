// Package provider implements the DBackup protocol 6 provider.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type dbackup struct{ version string }

var _ provider.Provider = (*dbackup)(nil)

// New returns a fresh provider factory for the given build version.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &dbackup{version} }
}

func (p *dbackup) Metadata(_ context.Context, _ provider.MetadataRequest, r *provider.MetadataResponse) {
	r.TypeName = "dbackup"
	r.Version = p.version
}

func (p *dbackup) Schema(_ context.Context, _ provider.SchemaRequest, r *provider.SchemaResponse) {
	r.Schema = schema.Schema{Description: "Manage a DBackup instance with a tenant-scoped API key.", Attributes: map[string]schema.Attribute{
		"endpoint": schema.StringAttribute{Optional: true, Description: "HTTPS base URL ending in /api. Defaults to DBACKUP_ENDPOINT."},
		"api_key":  schema.StringAttribute{Optional: true, Sensitive: true, Description: "Bearer credential. Defaults to DBACKUP_API_KEY."},
	}}
}

func (p *dbackup) Configure(ctx context.Context, q provider.ConfigureRequest, r *provider.ConfigureResponse) {
	var cfg struct {
		Endpoint types.String `tfsdk:"endpoint"`
		Key      types.String `tfsdk:"api_key"`
	}
	r.Diagnostics.Append(q.Config.Get(ctx, &cfg)...)
	if r.Diagnostics.HasError() {
		return
	}
	if cfg.Key.IsUnknown() {
		r.Diagnostics.AddAttributeError(path.Root("api_key"), "Unknown DBackup API key", "Supply the key before configuring the provider.")
	}
	if cfg.Endpoint.IsUnknown() {
		r.Diagnostics.AddAttributeError(path.Root("endpoint"), "Unknown DBackup endpoint", "Supply the API URL before configuring the provider.")
	}
	if r.Diagnostics.HasError() {
		return
	}
	endpoint, key := cfg.Endpoint.ValueString(), cfg.Key.ValueString()
	if cfg.Endpoint.IsNull() {
		endpoint = os.Getenv("DBACKUP_ENDPOINT")
	}
	if cfg.Key.IsNull() {
		key = os.Getenv("DBACKUP_API_KEY")
	}
	c, err := client.New(endpoint, key, p.version)
	if err != nil {
		r.Diagnostics.AddError("Invalid DBackup configuration", err.Error())
		return
	}
	r.ResourceData = c
	r.DataSourceData = c
}

// The framework can call Configure without provider data during validation.
func configuredClient(data any, diags *diag.Diagnostics) *client.Client {
	if data == nil {
		return nil
	}
	c, ok := data.(*client.Client)
	if !ok || c == nil {
		diags.AddError("Unexpected provider data", "Expected a configured DBackup client.")
	}
	return c
}

func (p *dbackup) Resources(context.Context) []func() resource.Resource {
	resources := []func() resource.Resource{
		job, credential, tenant, member, assignment, rule, share,
	}
	for _, kind := range connectionKinds {
		resources = append(resources, kind.resource)
	}
	return resources
}

func (p *dbackup) DataSources(context.Context) []func() datasource.DataSource {
	return append(lookups(), health, connectionHealth, jobStatus, scheduler, systemSettings, databaseCatalog, liveDatabases)
}
