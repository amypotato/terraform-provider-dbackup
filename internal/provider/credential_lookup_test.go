package provider

import (
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestCredentialMetadata(t *testing.T) {
	c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.RequestURI() != "/api/credentials" {
			t.Error("unexpected credential request")
		}
		_, _ = io.WriteString(w, `{"data":[{"id":"login","name":"Alerts","description":"Ops notes","type":"WEBHOOK","createdAt":"2025-01-02T03:04:05Z","updatedAt":"2026-01-02T03:04:05Z","data":{"url":"private"},"secretStatus":{"authHeader":false,"unknown":true}}]}`)
	})
	d := credentialLookup()().(*lookup)
	_, fields, err := d.resolve(t.Context(), c, lookupState{Name: str("Alerts")})
	if err != nil || len(fields) != 5 || !fields["description"].Equal(str("Ops notes")) || !fields["type"].Equal(str("WEBHOOK")) || !fields["updated_at"].Equal(str("2026-01-02T03:04:05Z")) {
		t.Fatalf("incorrect metadata: %v", err)
	}
	flags := fields["secret_status"].(types.Map).Elements()
	if len(flags) != 1 || !flags["authHeader"].Equal(types.BoolValue(false)) {
		t.Fatal("unexpected presence flags")
	}
}

func TestCredentialStatusAvailability(t *testing.T) {
	r := credentialMetadata{Type: "WEBHOOK", CreatedAt: "2026-01-02T03:04:05Z", UpdatedAt: "2026-02-02T03:04:05Z"}
	for _, status := range []map[string]*bool{nil, {}} {
		r.SecretStatus = status
		fields, err := credentialFields(t.Context(), r)
		if err != nil || fields["secret_status"].IsNull() != (status == nil) {
			t.Fatal("missing and empty status must be distinct")
		}
	}
	r.UpdatedAt = "invalid"
	if _, err := credentialFields(t.Context(), r); err == nil {
		t.Fatal("invalid modification time accepted")
	}
}
