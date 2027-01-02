package provider

import (
	"context"
	"errors"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type credentialMetadata struct {
	client.Ref
	Type, CreatedAt, UpdatedAt string
	Description                *string
	SecretStatus               map[string]*bool
}

func credentialLookup() func() datasource.DataSource {
	return detailLookup("credential", credentialAttributes(), listCredentialMetadata, func(r credentialMetadata) client.Ref { return r.Ref }, credentialFields)
}

func credentialAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"description":   schema.StringAttribute{Computed: true, Description: "Profile description as saved in DBackup. Null when absent. Descriptions are stored in state."},
		"type":          schema.StringAttribute{Computed: true, Description: "DBackup credential type, such as WEBHOOK or USERNAME_PASSWORD."},
		"created_at":    schema.StringAttribute{Computed: true, Description: "Profile creation time (RFC 3339)."},
		"updated_at":    schema.StringAttribute{Computed: true, Description: "Latest profile modification time (RFC 3339), including metadata changes."},
		"secret_status": schema.MapAttribute{Computed: true, ElementType: types.BoolType, Description: "Presence flags for known secret fields, keyed by DBackup field name. Missing keys are unreported. Null if the server supplies no status map."},
	}
}

// The normal list response already includes presence flags. Never request
// a decrypted profile to infer a missing flag.
func listCredentialMetadata(ctx context.Context, c *client.Client) ([]credentialMetadata, error) {
	r, err := client.Decode[client.Envelope[[]credentialMetadata]](c.ListCredentialProfiles(ctx, nil))
	if err == nil && r.Data == nil {
		return nil, errors.New("missing credential inventory")
	}
	return r.Data, err
}

func credentialFields(_ context.Context, r credentialMetadata) (lookupFields, error) {
	if r.Type == "" {
		return nil, errors.New("missing credential type")
	}
	for _, timestamp := range []string{r.CreatedAt, r.UpdatedAt} {
		if _, err := time.Parse(time.RFC3339, timestamp); err != nil {
			return nil, errors.New("invalid credential timestamp")
		}
	}
	status := types.MapNull(types.BoolType)
	if r.SecretStatus != nil {
		values := map[string]attr.Value{}
		for _, key := range secrets {
			if v := r.SecretStatus[key]; v != nil {
				values[key] = types.BoolValue(*v)
			}
		}
		m, d := types.MapValue(types.BoolType, values)
		if d.HasError() {
			return nil, errors.New("cannot map credential status")
		}
		status = m
	}
	return lookupFields{
		"type": str(r.Type), "description": types.StringPointerValue(r.Description),
		"created_at": str(r.CreatedAt), "updated_at": str(r.UpdatedAt),
		"secret_status": status,
	}, nil
}
