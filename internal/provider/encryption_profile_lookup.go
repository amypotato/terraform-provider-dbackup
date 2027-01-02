package provider

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type vaultProfile struct {
	client.Ref
	Kit json.RawMessage
}

func encryptionProfileLookup() func() datasource.DataSource {
	return detailLookup("encryption_profile", map[string]schema.Attribute{
		"recovery_kit_downloaded":    schema.BoolAttribute{Computed: true, Description: "Whether DBackup records this key in a downloaded recovery kit. Null if the API omits kit metadata."},
		"recovery_kit_downloaded_at": schema.StringAttribute{Computed: true, Description: "Time of the latest recorded kit containing this key (RFC 3339), if any."},
	}, listVaultProfiles, func(r vaultProfile) client.Ref { return r.Ref }, recoveryKitFields)
}

func listVaultProfiles(ctx context.Context, c *client.Client) ([]vaultProfile, error) {
	r, err := client.Decode[client.Envelope[struct{ Keys []vaultProfile }]](c.Extra(ctx, "vault/keys"))
	if err != nil {
		return nil, err
	}
	if r.Data.Keys == nil {
		return nil, errors.New("missing vault key collection")
	}
	return r.Data.Keys, nil
}

func recoveryKitFields(_ context.Context, r vaultProfile) (lookupFields, error) {
	fields := lookupFields{"recovery_kit_downloaded": types.BoolNull(), "recovery_kit_downloaded_at": types.StringNull()}
	// An omitted field carries no information. DBackup returns an explicit
	// null for a profile without any kit download record.
	if len(r.Kit) == 0 {
		return fields, nil
	}
	var kit *struct{ At string }
	if json.Unmarshal(r.Kit, &kit) != nil {
		return nil, errors.New("invalid recovery kit metadata")
	}
	fields["recovery_kit_downloaded"] = types.BoolValue(kit != nil)
	if kit != nil {
		if _, err := time.Parse(time.RFC3339, kit.At); err != nil {
			return nil, errors.New("invalid recovery kit download timestamp")
		}
		fields["recovery_kit_downloaded_at"] = str(kit.At)
	}
	return fields, nil
}
