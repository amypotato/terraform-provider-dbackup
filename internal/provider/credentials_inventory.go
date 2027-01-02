package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type credentialsInventoryState struct {
	IDs         types.Set `tfsdk:"credential_ids"`
	Credentials types.Map `tfsdk:"credentials"`
}

func credentialEntries() schema.MapNestedAttribute {
	fields := credentialAttributes()
	fields["name"] = schema.StringAttribute{Computed: true, Description: "Credential profile name."}
	return schema.MapNestedAttribute{
		Computed: true, Description: "Visible profiles keyed by ID. Names need not be unique.",
		NestedObject: schema.NestedAttributeObject{Attributes: fields},
	}
}

func credentialsInventory() datasource.DataSource {
	return &observation[credentialsInventoryState]{name: "credentials", load: readCredentialsInventory, schema: schema.Schema{
		Description: "All credential profiles visible to the tenant API key. Requires credentials:read. Reads metadata and presence flags only. Keep secrets out of descriptions because they are stored in state.",
		Attributes: map[string]schema.Attribute{
			"credential_ids": schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "Credential profile IDs. Empty when none are visible."},
			"credentials":    credentialEntries(),
		},
	}}
}

func readCredentialsInventory(ctx context.Context, c *client.Client, s *credentialsInventoryState) error {
	rows, err := listCredentialMetadata(ctx, c)
	if err != nil {
		return err
	}
	elem := credentialEntries().GetType().(types.MapType).ElemType.(types.ObjectType)
	entries := make(map[string]attr.Value, len(rows))
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		if !client.ValidID(r.ID) || r.Name == "" {
			return errors.New("incomplete credential metadata")
		}
		if _, ok := entries[r.ID]; ok {
			return errors.New("duplicate credential ID")
		}
		values, err := credentialFields(ctx, r)
		if err != nil {
			return err
		}
		values["name"] = str(r.Name)
		entry, d := types.ObjectValue(elem.AttrTypes, values)
		if d.HasError() {
			return errors.New("cannot map credential metadata")
		}
		ids = append(ids, r.ID)
		entries[r.ID] = entry
	}
	s.IDs, err = observedStrings(ids)
	if err != nil {
		return err
	}
	profiles, d := types.MapValue(elem, entries)
	if d.HasError() {
		return errors.New("cannot map credential inventory")
	}
	s.Credentials = profiles
	return nil
}
