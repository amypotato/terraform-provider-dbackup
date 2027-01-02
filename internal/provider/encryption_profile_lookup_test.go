package provider

import (
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRecoveryKitLookup(t *testing.T) {
	c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/vault/keys" {
			t.Error("unexpected vault request")
		}
		_, _ = io.WriteString(w, `{"data":{"keys":[
   {"id":"a","name":"Downloaded","kit":{"at":"2026-01-02T03:04:05Z","by":"private"},"secretKey":"private"},
   {"id":"b","name":"Never","kit":null},
   {"id":"c","name":"Unknown"},
   {"id":"d","name":"Malformed","kit":{"at":"invalid"}}
  ]}}`)
	})
	lookup := encryptionProfileLookup()().(*lookup)
	for _, tc := range []struct {
		id     string
		status types.Bool
		at     types.String
	}{
		{"a", types.BoolValue(true), str("2026-01-02T03:04:05Z")},
		{"b", types.BoolValue(false), types.StringNull()},
		{"c", types.BoolNull(), types.StringNull()},
	} {
		_, fields, err := lookup.resolve(t.Context(), c, lookupState{ID: str(tc.id)})
		if err != nil || len(fields) != 2 || !fields["recovery_kit_downloaded"].Equal(tc.status) || !fields["recovery_kit_downloaded_at"].Equal(tc.at) {
			t.Errorf("unexpected kit metadata for %s: %v", tc.id, err)
		}
	}
	if _, _, err := lookup.resolve(t.Context(), c, lookupState{Name: str("Malformed")}); err == nil {
		t.Error("accepted invalid kit timestamp")
	}
}
