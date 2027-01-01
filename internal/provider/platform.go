package provider

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type tenantState struct {
	ID     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	Shares types.Bool   `tfsdk:"shares_with_customers"`
}

func tenant() resource.Resource {
	return &managed[tenantState]{name: "tenant", description: "A customer tenant. Requires a home-tenant key. Never forces deletion of a populated tenant.", attrs: attributes{
		"name":                  textAttr("Tenant name.", true, false),
		"shares_with_customers": flagAttr("Allow this tenant to share connections.", false),
	}, save: func(ctx context.Context, c *client.Client, p, old, _ *tenantState) (string, error) {
		b := body{"name": p.Name.ValueString(), "sharesWithCustomers": p.Shares.ValueBool()}
		if old == nil {
			return client.Created(c.CreateTenantWithBody(ctx, client.JSON, b.Reader()))
		}
		id := old.ID.ValueString()
		if p.Shares.Equal(old.Shares) {
			delete(b, "sharesWithCustomers")
		}
		if p.Name.Equal(old.Name) {
			delete(b, "name")
		}
		return id, client.Done(c.UpdateTenantWithBody(ctx, id, client.JSON, b.Reader()))
	}, read: func(ctx context.Context, c *client.Client, s *tenantState) error {
		id := s.ID.ValueString()
		if id == "default" {
			return errors.New("the home tenant cannot be managed as a customer tenant")
		}
		r, e := client.Decode[client.Envelope[struct {
			client.Ref
			SharesWithCustomers bool
		}]](c.GetTenant(ctx, id))
		if errors.Is(e, client.Err404) {
			return errors.New("tenant missing or outside key scope. Verify access before removing it from state")
		}
		if e != nil {
			return e
		}
		if r.Data.ID != id || r.Data.Name == "" {
			return errors.New("invalid tenant response")
		}
		s.Name = str(r.Data.Name)
		s.Shares = types.BoolValue(r.Data.SharesWithCustomers)
		return nil
	}, remove: func(ctx context.Context, c *client.Client, s *tenantState) error {
		if s.ID.ValueString() == "default" {
			return errors.New("cannot delete home tenant")
		}
		return client.Done(c.DeleteTenant(ctx, s.ID.ValueString(), nil))
	}}
}

type memberState struct {
	ID     types.String `tfsdk:"id"`
	Tenant types.String `tfsdk:"tenant_id"`
	User   types.String `tfsdk:"user_id"`
	Group  types.String `tfsdk:"group_id"`
}

func member() resource.Resource {
	return &managed[memberState]{name: "tenant_member", description: "An existing account's membership. Import with tenant_id/user_id.", composite: true, attrs: attributes{
		"tenant_id": idAttr("Tenant ID.", true, true),
		"user_id":   idAttr("Existing account ID.", true, true),
		"group_id":  idAttr("Group within the tenant.", true, false),
	}, save: func(ctx context.Context, c *client.Client, p, old, _ *memberState) (string, error) {
		tenant, user := p.Tenant.ValueString(), p.User.ValueString()
		b := body{"groupId": p.Group.ValueString()}
		if old == nil {
			// DBackup upserts on POST. Avoid adopting an existing membership.
			err := readMember(ctx, c, &memberState{ID: str(tenant + "/" + user)})
			if err == nil {
				return "", errors.New("membership exists. Import it before changing its group")
			}
			if !errors.Is(err, client.ErrAbsent) {
				return "", err
			}
			b["userId"] = user
			return tenant + "/" + user, client.Done(c.AddTenantMemberWithBody(ctx, tenant, client.JSON, b.Reader()))
		}
		return old.ID.ValueString(), client.Done(c.UpdateTenantMemberWithBody(ctx, tenant, user, client.JSON, b.Reader()))
	}, read: readMember, remove: func(ctx context.Context, c *client.Client, s *memberState) error {
		tenant, user, _ := strings.Cut(s.ID.ValueString(), "/")
		return client.Done(c.RemoveTenantMember(ctx, tenant, user))
	}}
}

type ruleState struct {
	ID       types.String `tfsdk:"id"`
	Source   types.String `tfsdk:"source_id"`
	Tenant   types.String `tfsdk:"tenant_id"`
	Pattern  types.String `tfsdk:"pattern"`
	Priority types.Int64  `tfsdk:"priority"`
}

func rule() resource.Resource {
	return &managed[ruleState]{name: "database_assignment_rule", composite: true, description: "Assign matching databases to a tenant. Rule edits replace the rule. Import with source_id/rule_id.", attrs: attributes{
		"source_id": idAttr("Shared database source.", true, true),
		"tenant_id": idAttr("Receiving tenant.", true, true),
		"pattern":   textAttr("Database name pattern, e.g. shop_*.", true, true),
		"priority":  schema.Int64Attribute{Description: "Rule priority from -1000 to 1000.", Computed: true, Optional: true, Default: int64default.StaticInt64(0), Validators: []validator.Int64{int64validator.Between(-1000, 1000)}, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
	}, save: func(ctx context.Context, c *client.Client, p, old, _ *ruleState) (string, error) {
		if old != nil {
			return "", errors.New("assignment rules require replacement")
		}
		src := p.Source.ValueString()
		b := body{"pattern": p.Pattern.ValueString(), "priority": p.Priority.ValueInt64(), "tenantId": p.Tenant.ValueString()}
		id, e := client.Created(c.AddAssignmentRuleWithBody(ctx, src, client.JSON, b.Reader()))
		return src + "/" + id, e
	}, read: func(ctx context.Context, c *client.Client, s *ruleState) error {
		src, id, _ := strings.Cut(s.ID.ValueString(), "/")
		r, e := client.Decode[client.Envelope[[]struct {
			ID, TenantID, Pattern string
			Priority              int64
			ValidUntil            *string
		}]](c.ListAssignmentRules(ctx, src))
		if e != nil {
			return e
		}
		if r.Data == nil {
			return errors.New("missing assignment rules")
		}
		for _, v := range r.Data {
			if !client.ValidID(v.ID) {
				return errors.New("incomplete rule metadata")
			}
			if v.ID == id && v.ValidUntil == nil {
				if v.TenantID == "beyond-reach" {
					return errors.New("rule tenant outside the key scope")
				}
				s.Source = str(src)
				s.Tenant = str(v.TenantID)
				s.Pattern = str(v.Pattern)
				s.Priority = types.Int64Value(v.Priority)
				return nil
			}
		}
		return client.ErrAbsent
	}, remove: func(ctx context.Context, c *client.Client, s *ruleState) error {
		src, id, _ := strings.Cut(s.ID.ValueString(), "/")
		return client.Done(c.RemoveAssignmentRule(ctx, src, id))
	}}
}

type shareState struct {
	ID        types.String `tfsdk:"id"`
	Adapter   types.String `tfsdk:"adapter_id"`
	Tenants   types.Set    `tfsdk:"tenant_ids"`
	All       types.Bool   `tfsdk:"all_tenants"`
	Encrypted types.Bool   `tfsdk:"encrypted_only"`
	Own       types.Bool   `tfsdk:"own_recipients"`
	Allow     types.Bool   `tfsdk:"allow_unshare"`
}

type shareView struct {
	ConfigID, Kind        string
	Email, CleanupPending bool
	Reach                 struct{ Beyond *bool }
	Shared                *bool
	Settings              struct {
		TenantIDs                                []string
		AllTenants, EncryptedOnly, OwnRecipients bool
	}
}

func getShare(ctx context.Context, c *client.Client, id string) (shareView, error) {
	r, e := client.Decode[client.Envelope[shareView]](c.GetConnectionShare(ctx, id))
	if e != nil {
		return shareView{}, e
	}
	v := r.Data
	if v.ConfigID != id || v.Shared == nil || v.Reach.Beyond == nil || v.Settings.TenantIDs == nil || (v.Kind != "channel" && v.Kind != "destination") {
		return shareView{}, errors.New("incomplete share response")
	}
	if *v.Reach.Beyond || v.CleanupPending {
		return shareView{}, errors.New("share has recipients outside this key's reach or pending cleanup. Resolve this in DBackup first")
	}
	if *v.Shared && v.Settings.AllTenants == (len(v.Settings.TenantIDs) > 0) {
		return shareView{}, errors.New("inconsistent sharing recipients")
	}
	for _, tenant := range v.Settings.TenantIDs {
		if !client.ValidID(tenant) {
			return shareView{}, errors.New("invalid sharing recipient")
		}
	}
	return v, nil
}

// Recheck the recipients before sending confirmation. A saved plan may be old.
func (v shareView) checkRecipients(ctx context.Context, prior *shareState) error {
	var diags diag.Diagnostics
	tenants := textSet(ctx, &diags, v.Settings.TenantIDs)
	if diags.HasError() || !*v.Shared || v.Settings.AllTenants != prior.All.ValueBool() || !tenants.Equal(prior.Tenants) {
		return errors.New("sharing recipients changed after planning. Review a new plan before applying")
	}
	return nil
}

func share() resource.Resource {
	return &managed[shareState]{name: "connection_share", description: "Exclusive sharing policy for one channel or destination. Removing a destination share can delete customer backups.", attrs: attributes{
		"adapter_id":     idAttr("Owned connection ID.", true, true),
		"tenant_ids":     idSet("Recipient tenant IDs."),
		"all_tenants":    flagAttr("Share with all current and future tenants.", false),
		"encrypted_only": flagAttr("Require encryption on a shared destination.", false),
		"own_recipients": flagAttr("Allow recipients on shared email channels.", false),
		"allow_unshare":  flagAttr("Allow destructive withdrawal, including deletion of customer backups. Apply before destroying.", false),
	}, validate: func(_ context.Context, s *shareState) error {
		if !s.All.IsUnknown() && !s.Tenants.IsUnknown() && s.All.ValueBool() == known(s.Tenants) {
			return errors.New("select exactly one of tenant_ids or all_tenants = true")
		}
		return nil
	}, save: func(ctx context.Context, c *client.Client, p, old, _ *shareState) (string, error) {
		id := p.Adapter.ValueString()
		v, e := getShare(ctx, c, id)
		if e != nil {
			return "", e
		}
		if old == nil && *v.Shared {
			return "", errors.New("connection is already shared. Import its policy before making changes")
		}
		if old != nil {
			if err := v.checkRecipients(ctx, old); err != nil {
				return "", err
			}
		}
		if p.Own.ValueBool() && !v.Email {
			return "", errors.New("own_recipients is only supported for email")
		}
		if p.Encrypted.ValueBool() && v.Kind != "destination" {
			return "", errors.New("encrypted_only requires a destination")
		}
		b := body{
			"allTenants": p.All.ValueBool(), "tenantIds": stringsOf(p.Tenants),
			"ownRecipients": p.Own.ValueBool(), "encryptedOnly": p.Encrypted.ValueBool(),
			"confirmed": old != nil && p.Allow.ValueBool(),
		}
		return id, client.Done(c.ShareConnectionWithBody(ctx, id, client.JSON, b.Reader()))
	}, read: func(ctx context.Context, c *client.Client, s *shareState) error {
		v, e := getShare(ctx, c, s.ID.ValueString())
		if e != nil {
			return e
		}
		if !*v.Shared {
			return client.ErrAbsent
		}
		s.Adapter = s.ID
		var diags diag.Diagnostics
		s.Tenants = textSet(ctx, &diags, v.Settings.TenantIDs)
		if diags.HasError() {
			return errors.New("cannot map sharing recipients")
		}
		s.All = types.BoolValue(v.Settings.AllTenants)
		s.Encrypted = types.BoolValue(v.Settings.EncryptedOnly)
		s.Own = types.BoolValue(v.Settings.OwnRecipients)
		if s.Allow.IsNull() {
			s.Allow = types.BoolValue(false)
		}
		return nil
	}, remove: func(ctx context.Context, c *client.Client, s *shareState) error {
		if !s.Allow.ValueBool() {
			return errors.New("unsharing can delete customer backups. Review the impact and apply allow_unshare = true before destroying")
		}
		v, err := getShare(ctx, c, s.ID.ValueString())
		if err != nil {
			return err
		}
		if !*v.Shared {
			return nil
		}
		if err := v.checkRecipients(ctx, s); err != nil {
			return err
		}
		b := body{"allTenants": false, "tenantIds": []string{}, "confirmed": true}
		return client.Done(c.ShareConnectionWithBody(ctx, s.ID.ValueString(), client.JSON, b.Reader()))
	}}
}

func readMember(ctx context.Context, c *client.Client, s *memberState) error {
	tenant, user, _ := strings.Cut(s.ID.ValueString(), "/")
	r, e := client.Decode[client.Envelope[struct {
		Members []struct {
			ID    string
			Group client.Ref
		}
	}]](c.ListTenantMembers(ctx, tenant))
	if e != nil {
		return e
	}
	if r.Data.Members == nil {
		return errors.New("missing tenant members")
	}
	for _, v := range r.Data.Members {
		if !client.ValidID(v.ID) || (v.ID == user && !client.ValidID(v.Group.ID)) {
			return errors.New("incomplete tenant membership")
		}
		if v.ID == user {
			s.User = str(user)
			s.Tenant = str(tenant)
			s.Group = str(v.Group.ID)
			return nil
		}
	}
	return client.ErrAbsent
}
