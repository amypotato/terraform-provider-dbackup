package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type channelsInventoryState struct {
	IDs      types.Set `tfsdk:"channel_ids"`
	Channels types.Map `tfsdk:"channels"`
}

type inventoryChannel struct {
	Name       types.String `tfsdk:"name"`
	Adapter    types.String `tfsdk:"adapter"`
	Provided   types.Bool   `tfsdk:"provided"`
	Credential types.String `tfsdk:"credential_id"`
	LastStatus types.String `tfsdk:"last_status"`
	LastCheck  types.String `tfsdk:"last_health_check"`
}

func channelEntries() schema.MapNestedAttribute {
	return schema.MapNestedAttribute{
		Computed: true, Description: "Visible channels keyed by ID. Names need not be unique.",
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"name":              schema.StringAttribute{Computed: true, Description: "Notification channel name."},
			"adapter":           schema.StringAttribute{Computed: true, Description: "DBackup adapter identifier, such as email."},
			"provided":          schema.BoolAttribute{Computed: true, Description: "Shared with this tenant by another tenant."},
			"credential_id":     schema.StringAttribute{Computed: true, Description: "Primary credential ID. Null for provided channels or when no profile is linked."},
			"last_status":       schema.StringAttribute{Computed: true, Description: "Last status reported by DBackup. Null when unavailable."},
			"last_health_check": schema.StringAttribute{Computed: true, Description: "Time of the last health check (RFC 3339). Null when unavailable."},
		}},
	}
}

func channelsInventory() datasource.DataSource {
	return &observation[channelsInventoryState]{name: "notification_channels", load: readChannelsInventory, schema: schema.Schema{
		Description: "All notification channels visible to the tenant API key. Requires notifications:read. Includes shared channels. This read omits configuration and error messages and never sends a test notification.",
		Attributes: map[string]schema.Attribute{
			"channel_ids": schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "IDs of visible channels. Empty when none are visible."},
			"channels":    channelEntries(),
		},
	}}
}

func readChannelsInventory(ctx context.Context, c *client.Client, s *channelsInventoryState) error {
	rows, err := (connectionKind{kind: "notification"}).list(ctx, c)
	if err != nil {
		return err
	}
	entries := make(map[string]inventoryChannel, len(rows))
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		if _, ok := entries[r.ID]; ok {
			return errors.New("duplicate notification channel ID")
		}
		provided := r.isProvided()
		credential := types.StringNull()
		if !provided {
			credential = str(r.PrimaryCredentialID)
		}
		ids = append(ids, r.ID)
		entries[r.ID] = inventoryChannel{
			Name: str(r.Name), Adapter: str(r.AdapterID), Provided: types.BoolValue(provided),
			Credential: credential, LastStatus: str(r.LastStatus), LastCheck: str(r.LastHealthCheck),
		}
	}
	s.IDs, err = observedStrings(ids)
	if err != nil {
		return err
	}
	channels, d := types.MapValueFrom(ctx, channelEntries().GetType().(types.MapType).ElemType, entries)
	if d.HasError() {
		return errors.New("cannot map notification channel inventory")
	}
	s.Channels = channels
	return nil
}
