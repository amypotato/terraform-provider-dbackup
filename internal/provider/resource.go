package provider

import (
	"context"
	"errors"
	"maps"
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

// managed implements the framework lifecycle once for the typed resource models.
// Each constructor supplies its own schema, API mapping and deletion semantics.
type managed[T any] struct {
	name, description string
	attrs             attributes
	c                 *client.Client
	validate          func(context.Context, *T) error
	// save gets a nil prior on create. Only config may contain write-only arguments.
	save       func(ctx context.Context, c *client.Client, plan, prior, config *T) (string, error)
	read       func(context.Context, *client.Client, *T) error
	remove     func(context.Context, *client.Client, *T) error
	composite  bool
	validateID func(string) error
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
	maps.Copy(a, m.attrs)
	r.Schema = schema.Schema{Description: m.description, Attributes: a}
}

func (m *managed[T]) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, r *resource.IdentitySchemaResponse) {
	r.IdentitySchema = identityschema.Schema{Attributes: map[string]identityschema.Attribute{"id": identityschema.StringAttribute{RequiredForImport: true}}}
}

func (m *managed[T]) Configure(_ context.Context, q resource.ConfigureRequest, r *resource.ConfigureResponse) {
	m.c = configuredClient(q.ProviderData, &r.Diagnostics)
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
	if m.validateID != nil {
		return m.validateID(id)
	}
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
		// The framework checks identity even for a null state. Older clients
		// omit it on refresh, so return the ID from the last known state.
		if r.Identity != nil {
			r.Diagnostics.Append(r.Identity.SetAttribute(ctx, path.Root("id"), id)...)
		}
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
	err := m.remove(ctx, m.c, &old)
	// A 404 may mean lost visibility. Confirm absence with the same read
	// used for refresh before allowing the framework to forget the ID.
	if errors.Is(err, client.Err404) {
		readErr := m.read(ctx, m.c, &old)
		if errors.Is(readErr, client.ErrAbsent) {
			return
		}
		if readErr != nil {
			err = readErr
		}
	}
	report(&r.Diagnostics, "Cannot delete "+m.name, err)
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
	elems := x.Elements()
	a := make([]string, 0, len(elems))
	for _, v := range elems {
		a = append(a, v.(types.String).ValueString())
	}
	return a
}

func textSet(ctx context.Context, diags *diag.Diagnostics, ss []string) types.Set {
	if len(ss) == 0 {
		return types.SetNull(types.StringType)
	}
	s, d := types.SetValueFrom(ctx, types.StringType, ss)
	diags.Append(d...)
	return s
}

func textList(ctx context.Context, diags *diag.Diagnostics, ss []string) types.List {
	if len(ss) == 0 {
		return types.ListNull(types.StringType)
	}
	s, d := types.ListValueFrom(ctx, types.StringType, ss)
	diags.Append(d...)
	return s
}

func idAttr(desc string, required, replace bool) schema.StringAttribute {
	a := textAttr(desc, required, replace)
	a.Validators = []validator.String{idValidator{}}
	return a
}

// Optional scalar IDs may be omitted. A supplied collection must contain
// actual IDs, including when its elements resolve only at apply time.
type idValidator struct{ element bool }

func (idValidator) Description(context.Context) string {
	return "A DBackup ID containing letters, digits, hyphens or underscores."
}

func (v idValidator) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (v idValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	value := req.ConfigValue
	if value.IsUnknown() || (value.IsNull() && !v.element) {
		return
	}
	if !client.ValidID(value.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid DBackup ID", v.Description(ctx))
	}
}
