package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAdapterSettings(t *testing.T) {
	for _, tc := range []struct {
		adapter string
		fields  map[string]string
		problem string
	}{
		{"mysql", map[string]string{"port": "65536"}, "port"},
		{"postgres", map[string]string{"sshPort": "0"}, "sshPort"},
		{"redis", map[string]string{"database": "16"}, "database"},
		{"valkey", map[string]string{"database": "15"}, ""},
		{"cloudflare-d1", map[string]string{"accountId": "canary"}, "accountId"},
		{"s3-aws", map[string]string{"region": "us-east-1"}, "bucket"},
		{"s3-r2", map[string]string{"bucket": "x", "accountId": "a", "jurisdiction": "canary"}, "jurisdiction"},
		{"s3-generic", map[string]string{"bucket": "x", "endpoint": "https://canary@storage.invalid"}, "endpoint"},
		{"sftp", map[string]string{"host": "files.invalid", "authType": "privateKey"}, ""},
		{"ntfy", map[string]string{"topic": "news", "priority": "6"}, "priority"},
		{"gotify", map[string]string{"serverUrl": "https://app.invalid", "priority": "10"}, ""},
		{"pushover", map[string]string{"priority": "high", "expire": "29"}, "expire"},
		{"telegram", map[string]string{"chatId": "1", "parseMode": "canary"}, "parseMode"},
		{"generic-webhook", map[string]string{"method": "DELETE"}, "method"},
		{"email", map[string]string{"from": "a@example.org", "to": "b@example.org", "secure": "starttls"}, ""},
	} {
		t.Run(tc.adapter, func(t *testing.T) {
			cfg, d := types.MapValueFrom(t.Context(), types.StringType, tc.fields)
			if d.HasError() {
				t.Fatal(d)
			}
			s := adapterState{Adapter: str(tc.adapter), Config: cfg}
			err := validateAdapter(t.Context(), &s)
			if (err == nil) != (tc.problem == "") || err != nil && (!strings.Contains(err.Error(), tc.problem) || strings.Contains(err.Error(), "canary")) {
				t.Fatalf("expected field %q, got %v", tc.problem, err)
			}
			if tc.adapter == "valkey" {
				b, e := options(&s)
				if e != nil || b["database"] != 15 {
					t.Fatal("expected numeric database index")
				}
			}
		})
	}
}

func TestUnknownAdapterSettings(t *testing.T) {
	for _, s := range []adapterState{
		{Adapter: str("s3-generic"), Config: types.MapUnknown(types.StringType)},
		{Adapter: str("sftp"), Config: types.MapValueMust(types.StringType, map[string]attr.Value{"host": types.StringUnknown()})},
		{Adapter: types.StringUnknown(), Config: types.MapValueMust(types.StringType, map[string]attr.Value{"priority": str("high")})},
	} {
		if err := validateAdapter(t.Context(), &s); err != nil {
			t.Fatal(err)
		}
	}
}
