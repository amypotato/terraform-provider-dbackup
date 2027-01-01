package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

var (
	_ datasource.DataSourceWithConfigure        = (*lookup)(nil)
	_ datasource.DataSourceWithConfigValidators = (*lookup)(nil)
)

type lookupState struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

type lookup struct {
	name string
	list func(context.Context, *client.Client) ([]client.Ref, error)
	c    *client.Client
}

func (d *lookup) Metadata(_ context.Context, q datasource.MetadataRequest, r *datasource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_" + d.name
}

func (d *lookup) Schema(_ context.Context, _ datasource.SchemaRequest, r *datasource.SchemaResponse) {
	r.Schema = schema.Schema{Description: "Find one " + d.name + " by ID or exact name within the key's scope.", Attributes: map[string]schema.Attribute{
		"id":   schema.StringAttribute{Description: "Object ID.", Validators: []validator.String{idValidator{}}, Optional: true, Computed: true},
		"name": schema.StringAttribute{Description: "Exact, case-sensitive name.", Validators: []validator.String{stringvalidator.LengthAtLeast(1)}, Optional: true, Computed: true},
	}}
}

func (d *lookup) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("name"))}
}

func (d *lookup) Configure(_ context.Context, q datasource.ConfigureRequest, r *datasource.ConfigureResponse) {
	d.c = configuredClient(q.ProviderData, &r.Diagnostics)
}

func findRef(rows []client.Ref, q lookupState) (client.Ref, error) {
	var found client.Ref
	for _, row := range rows {
		if known(q.ID) && q.ID.ValueString() == row.ID || known(q.Name) && q.Name.ValueString() == row.Name {
			if found.ID != "" {
				return client.Ref{}, errors.New("more than one match. Specify an ID")
			}
			if !client.ValidID(row.ID) || row.Name == "" {
				return client.Ref{}, errors.New("incomplete object metadata")
			}
			found = row
		}
	}
	if found.ID == "" {
		return found, errors.New("no matching object was visible to this key")
	}
	return found, nil
}

func (d *lookup) Read(ctx context.Context, q datasource.ReadRequest, r *datasource.ReadResponse) {
	var v lookupState
	r.Diagnostics.Append(q.Config.Get(ctx, &v)...)
	if r.Diagnostics.HasError() {
		return
	}
	rows, e := d.list(ctx, d.c)
	if report(&r.Diagnostics, "Cannot list "+d.name, e) {
		return
	}
	row, e := findRef(rows, v)
	if report(&r.Diagnostics, "Cannot resolve "+d.name, e) {
		return
	}
	v.ID = str(row.ID)
	v.Name = str(row.Name)
	r.Diagnostics.Append(r.State.Set(ctx, &v)...)
}

func lookups() []func() datasource.DataSource {
	var list []func() datasource.DataSource
	add := func(name string, fn func(context.Context, *client.Client) ([]client.Ref, error)) {
		list = append(list, func() datasource.DataSource { return &lookup{name: name, list: fn} })
	}
	for _, a := range connectionKinds {
		add(a.name, func(ctx context.Context, c *client.Client) ([]client.Ref, error) {
			rows, e := a.list(ctx, c)
			refs := make([]client.Ref, len(rows))
			for i, v := range rows {
				refs[i] = v.Ref
			}
			return refs, e
		})
	}
	add("credential", func(ctx context.Context, c *client.Client) ([]client.Ref, error) {
		r, e := client.Decode[client.Envelope[[]client.Ref]](c.ListCredentialProfiles(ctx, nil))
		return r.Data, e
	})
	add("tenant", func(ctx context.Context, c *client.Client) ([]client.Ref, error) {
		r, e := client.Decode[client.Envelope[[]client.Ref]](c.ListTenants(ctx))
		return r.Data, e
	})
	add("job", func(ctx context.Context, c *client.Client) ([]client.Ref, error) {
		return client.Decode[[]client.Ref](c.ListJobs(ctx))
	})
	for _, s := range []struct{ name, route, field string }{
		{"retention_policy", "templates", "retention"}, {"naming_template", "templates", "naming"}, {"schedule_preset", "templates", "schedules"},
		{"notification_template", "templates", "notifications"}, {"exclude_pattern_preset", "templates", "excludes"},
		{"encryption_profile", "vault/keys", "keys"}, {"api_key", "api-keys", "keys"}, {"user", "users", "users"}, {"group", "groups", "groups"},
	} {
		add(s.name, func(ctx context.Context, c *client.Client) ([]client.Ref, error) {
			type model = client.Envelope[map[string]json.RawMessage]
			var r model
			var e error
			switch s.route {
			case "users":
				r, e = client.Decode[model](c.ListUsers(ctx))
			case "groups":
				r, e = client.Decode[model](c.ListGroups(ctx))
			default:
				r, e = client.Decode[model](c.Extra(ctx, s.route))
			}
			if e != nil {
				return nil, e
			}
			var refs []client.Ref
			if json.Unmarshal(r.Data[s.field], &refs) != nil || refs == nil {
				return nil, fmt.Errorf("missing collection %s", s.field)
			}
			return refs, nil
		})
	}
	return list
}
