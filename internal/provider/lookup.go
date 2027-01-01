package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"github.com/hashicorp/terraform-plugin-framework/attr"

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
	name    string
	extra   map[string]schema.Attribute
	resolve func(context.Context, *client.Client, lookupState) (client.Ref, lookupFields, error)
	c       *client.Client
}

func (d *lookup) Metadata(_ context.Context, q datasource.MetadataRequest, r *datasource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_" + d.name
}

func (d *lookup) Schema(_ context.Context, _ datasource.SchemaRequest, r *datasource.SchemaResponse) {
	r.Schema = schema.Schema{Description: "Find one " + d.name + " by ID or exact name within the key's scope.", Attributes: map[string]schema.Attribute{
		"id":   schema.StringAttribute{Description: "Object ID.", Validators: []validator.String{idValidator{}}, Optional: true, Computed: true},
		"name": schema.StringAttribute{Description: "Exact, case-sensitive name.", Validators: []validator.String{stringvalidator.LengthAtLeast(1)}, Optional: true, Computed: true},
	}}
	maps.Copy(r.Schema.Attributes, d.extra)
}

func (d *lookup) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("name"))}
}

func (d *lookup) Configure(_ context.Context, q datasource.ConfigureRequest, r *datasource.ConfigureResponse) {
	d.c = configuredClient(q.ProviderData, &r.Diagnostics)
}

func findRef(rows []client.Ref, q lookupState) (client.Ref, error) {
	return findRow(rows, q, func(r client.Ref) client.Ref { return r })
}

func findRow[T any](rows []T, q lookupState, ref func(T) client.Ref) (T, error) {
	var found T
	matched := false
	for _, value := range rows {
		row := ref(value)
		if known(q.ID) && q.ID.ValueString() == row.ID || known(q.Name) && q.Name.ValueString() == row.Name {
			if matched {
				return found, errors.New("more than one match. Specify an ID")
			}
			if !client.ValidID(row.ID) || row.Name == "" {
				return found, errors.New("incomplete object metadata")
			}
			found, matched = value, true
		}
	}
	if !matched {
		return found, errors.New("no matching object was visible to this key")
	}
	return found, nil
}

func (d *lookup) Read(ctx context.Context, q datasource.ReadRequest, r *datasource.ReadResponse) {
	var v lookupState
	r.Diagnostics.Append(q.Config.GetAttribute(ctx, path.Root("id"), &v.ID)...)
	r.Diagnostics.Append(q.Config.GetAttribute(ctx, path.Root("name"), &v.Name)...)
	if r.Diagnostics.HasError() {
		return
	}
	row, fields, e := d.resolve(ctx, d.c, v)
	if report(&r.Diagnostics, "Cannot resolve "+d.name, e) {
		return
	}
	r.Diagnostics.Append(r.State.SetAttribute(ctx, path.Root("id"), str(row.ID))...)
	r.Diagnostics.Append(r.State.SetAttribute(ctx, path.Root("name"), str(row.Name))...)
	for key, value := range fields {
		r.Diagnostics.Append(r.State.SetAttribute(ctx, path.Root(key), value)...)
	}
}

type lookupFields map[string]attr.Value

// Select one authorized row before decoding additional fields. Unrelated
// objects may use newer configuration formats.
func detailLookup[T any](name string, extra map[string]schema.Attribute,
	list func(context.Context, *client.Client) ([]T, error), ref func(T) client.Ref,
	fields func(context.Context, T) (lookupFields, error)) func() datasource.DataSource {
	return func() datasource.DataSource {
		return &lookup{name: name, extra: extra, resolve: func(ctx context.Context, c *client.Client, q lookupState) (client.Ref, lookupFields, error) {
			rows, err := list(ctx, c)
			if err != nil {
				return client.Ref{}, nil, err
			}
			match, err := findRow(rows, q, ref)
			if err != nil {
				return client.Ref{}, nil, err
			}
			var values lookupFields
			if fields != nil {
				values, err = fields(ctx, match)
			}
			return ref(match), values, err
		}}
	}
}

func lookups() []func() datasource.DataSource {
	var list []func() datasource.DataSource
	add := func(name string, fn func(context.Context, *client.Client) ([]client.Ref, error)) {
		list = append(list, detailLookup(name, nil, fn, func(r client.Ref) client.Ref { return r }, nil))
	}
	for _, a := range connectionKinds {
		list = append(list, detailLookup(a.name, connectionAttributes(), a.list, func(r remoteAdapter) client.Ref { return r.Ref }, connectionFields))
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
