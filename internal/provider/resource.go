package provider

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type attributes = map[string]schema.Attribute
type body = client.Body
type conn = client.Client

// managed implements the framework lifecycle once for the typed resource models.
// Each constructor supplies its own schema, API mapping and deletion semantics.
type managed[T any] struct {
	name, description string
	attrs             attributes
	c                 *conn
	validate          func(context.Context, *T) error
	// save gets a nil prior on create. Only config may contain write-only arguments.
	save      func(ctx context.Context, c *conn, plan, prior, config *T) (string, error)
	read      func(context.Context, *conn, *T) error
	remove    func(context.Context, *conn, *T) error
	composite bool
}

var (
	_ resource.ResourceWithConfigure      = (*managed[jobState])(nil)
	_ resource.ResourceWithValidateConfig = (*managed[jobState])(nil)
	_ resource.ResourceWithImportState    = (*managed[jobState])(nil)
	_ resource.ResourceWithIdentity       = (*managed[jobState])(nil)
)

func (m *managed[T]) Metadata(_ context.Context, q resource.MetadataRequest, r *resource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_" + m.name
}

func (m *managed[T]) Schema(_ context.Context, _ resource.SchemaRequest, r *resource.SchemaResponse) {
	a := attributes{"id": schema.StringAttribute{Description: "Stable DBackup identifier used for import.", Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}}
	for k, v := range m.attrs {
		a[k] = v
	}
	r.Schema = schema.Schema{Description: m.description, Attributes: a}
}

func (m *managed[T]) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, r *resource.IdentitySchemaResponse) {
	r.IdentitySchema = identityschema.Schema{Attributes: map[string]identityschema.Attribute{"id": identityschema.StringAttribute{RequiredForImport: true}}}
}

func (m *managed[T]) Configure(_ context.Context, q resource.ConfigureRequest, r *resource.ConfigureResponse) {
	if q.ProviderData == nil {
		return
	}
	c, ok := q.ProviderData.(*conn)
	if !ok {
		r.Diagnostics.AddError("Unexpected provider data", "Expected DBackup client.")
		return
	}
	m.c = c
}

func (m *managed[T]) ValidateConfig(ctx context.Context, q resource.ValidateConfigRequest, r *resource.ValidateConfigResponse) {
	if m.validate == nil {
		return
	}
	var v T
	r.Diagnostics.Append(q.Config.Get(ctx, &v)...)
	if !r.Diagnostics.HasError() {
		report(&r.Diagnostics, "Invalid "+m.name, m.validate(ctx, &v))
	}
}

func report(d *diag.Diagnostics, title string, err error) bool {
	if err != nil {
		d.AddError(title, err.Error())
		return true
	}
	return false
}

func (m *managed[T]) checkID(id string) error {
	parts := strings.Split(id, "/")
	if (m.composite && len(parts) != 2) || (!m.composite && len(parts) != 1) {
		return errors.New("invalid ID format. See the import instructions for this resource")
	}
	for _, p := range parts {
		if !client.ValidID(p) {
			return errors.New("expected a DBackup ID containing letters, digits, hyphens or underscores")
		}
	}
	return nil
}

func (m *managed[T]) ImportState(ctx context.Context, q resource.ImportStateRequest, r *resource.ImportStateResponse) {
	resource.ImportStatePassthroughWithIdentity(ctx, path.Root("id"), path.Root("id"), q, r)
	var id types.String
	r.Diagnostics.Append(r.State.GetAttribute(ctx, path.Root("id"), &id)...)
	report(&r.Diagnostics, "Invalid import ID", m.checkID(id.ValueString()))
}

func setID(ctx context.Context, s *tfsdk.State, i *tfsdk.ResourceIdentity, id string, d *diag.Diagnostics) {
	d.Append(s.SetAttribute(ctx, path.Root("id"), id)...)
	if i != nil {
		d.Append(i.SetAttribute(ctx, path.Root("id"), id)...)
	}
}

func (m *managed[T]) Create(ctx context.Context, q resource.CreateRequest, r *resource.CreateResponse) {
	var p, cfg T
	r.Diagnostics.Append(q.Plan.Get(ctx, &p)...)
	r.Diagnostics.Append(q.Config.Get(ctx, &cfg)...)
	if r.Diagnostics.HasError() {
		return
	}
	id, e := m.save(ctx, m.c, &p, nil, &cfg)
	if report(&r.Diagnostics, "Cannot create "+m.name, e) || report(&r.Diagnostics, "Invalid created ID", m.checkID(id)) {
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, &p)...)
	setID(ctx, &r.State, r.Identity, id, &r.Diagnostics)
}

func (m *managed[T]) Read(ctx context.Context, q resource.ReadRequest, r *resource.ReadResponse) {
	var v T
	var id types.String
	r.Diagnostics.Append(q.State.Get(ctx, &v)...)
	r.Diagnostics.Append(q.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if r.Diagnostics.HasError() || report(&r.Diagnostics, "Invalid state ID", m.checkID(id.ValueString())) {
		return
	}
	e := m.read(ctx, m.c, &v)
	if errors.Is(e, client.ErrAbsent) {
		r.State.RemoveResource(ctx)
		return
	}
	if report(&r.Diagnostics, "Cannot refresh "+m.name, e) {
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, &v)...)
	setID(ctx, &r.State, r.Identity, id.ValueString(), &r.Diagnostics)
}

func (m *managed[T]) validateStateID(ctx context.Context, state tfsdk.State, d *diag.Diagnostics) bool {
	var id types.String
	d.Append(state.GetAttribute(ctx, path.Root("id"), &id)...)
	return !d.HasError() && !report(d, "Invalid state ID", m.checkID(id.ValueString()))
}

func (m *managed[T]) Update(ctx context.Context, q resource.UpdateRequest, r *resource.UpdateResponse) {
	var p, old, cfg T
	r.Diagnostics.Append(q.Plan.Get(ctx, &p)...)
	r.Diagnostics.Append(q.State.Get(ctx, &old)...)
	r.Diagnostics.Append(q.Config.Get(ctx, &cfg)...)
	if !m.validateStateID(ctx, q.State, &r.Diagnostics) {
		return
	}
	id, e := m.save(ctx, m.c, &p, &old, &cfg)
	if report(&r.Diagnostics, "Cannot update "+m.name, e) {
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, &p)...)
	setID(ctx, &r.State, r.Identity, id, &r.Diagnostics)
}

func (m *managed[T]) Delete(ctx context.Context, q resource.DeleteRequest, r *resource.DeleteResponse) {
	var old T
	r.Diagnostics.Append(q.State.Get(ctx, &old)...)
	if !m.validateStateID(ctx, q.State, &r.Diagnostics) {
		return
	}
	report(&r.Diagnostics, "Cannot delete "+m.name, m.remove(ctx, m.c, &old))
}

func textAttr(desc string, required, replace bool) schema.StringAttribute {
	a := schema.StringAttribute{Description: desc, Required: required, Optional: !required, Validators: []validator.String{stringvalidator.LengthAtLeast(1)}}
	if replace {
		a.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
	}
	return a
}

func flagAttr(desc string, v bool) schema.BoolAttribute {
	return schema.BoolAttribute{Description: desc, Optional: true, Computed: true, Default: booldefault.StaticBool(v)}
}

func known(v attr.Value) bool { return !v.IsNull() && !v.IsUnknown() }
func str(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

func strPtr(v types.String) any {
	if v.IsNull() {
		return nil
	}
	return v.ValueString()
}

func stringsOf(x interface{ Elements() []attr.Value }) []string {
	a := make([]string, 0, len(x.Elements()))
	for _, v := range x.Elements() {
		a = append(a, v.(types.String).ValueString())
	}
	return a
}

func textSet(ctx context.Context, ss []string) types.Set {
	if len(ss) == 0 {
		return types.SetNull(types.StringType)
	}
	s, _ := types.SetValueFrom(ctx, types.StringType, ss)
	return s
}

func textList(ctx context.Context, ss []string) types.List {
	if len(ss) == 0 {
		return types.ListNull(types.StringType)
	}
	s, _ := types.ListValueFrom(ctx, types.StringType, ss)
	return s
}

func idAttr(desc string, required, replace bool) schema.StringAttribute {
	a := textAttr(desc, required, replace)
	a.Validators = append(a.Validators, stringvalidator.RegexMatches(refPattern, "expected an opaque DBackup ID"))
	return a
}

var refPattern = regexp.MustCompile("^[a-zA-Z0-9_-]{1,200}$")
