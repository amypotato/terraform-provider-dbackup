package provider

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestChannelsInventory(t *testing.T) {
	const channel = `{"id":"a","name":"Twin","adapterId":"email","type":"notification","primaryCredentialId":"login","lastStatus":"ONLINE","lastHealthCheck":"2026-01-02T03:04:05Z","config":"private","lastError":"private"}`
	const shared = `{"id":"b","name":"Twin","adapterId":"generic-webhook","type":"notification","provided":{"providerName":"private"},"primaryCredentialId":"private"}`
	for _, tc := range []struct {
		name, reply  string
		status, size int
	}{
		{"empty", "[]", 200, 0},
		{"shared and owned", "[" + channel + "," + shared + "]", 200, 2},
		{"duplicate ID", "[" + channel + "," + channel + "]", 200, -1},
		{"wrong type", strings.Replace("["+channel+"]", "notification", "database", 1), 200, -1},
		{"missing metadata", "[{}]", 200, -1},
		{"null", "null", 200, -1},
		{"denied", "[]", 403, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.RequestURI() != "/api/adapters?type=notification" {
					t.Error("unexpected channel request")
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.reply)
			})
			var s channelsInventoryState
			err := readChannelsInventory(t.Context(), c, &s)
			if (err != nil) != (tc.size < 0) {
				t.Fatalf("error %v", err)
			}
			if err != nil {
				return
			}
			if s.IDs.IsNull() || s.Channels.IsNull() || len(s.IDs.Elements()) != tc.size || len(s.Channels.Elements()) != tc.size || strings.Contains(s.Channels.String(), "private") {
				t.Fatal("incorrect or unsafe channel inventory")
			}
			if tc.size == 2 {
				a := s.Channels.Elements()["a"].(types.Object).Attributes()
				b := s.Channels.Elements()["b"].(types.Object).Attributes()
				if !a["credential_id"].Equal(str("login")) || !a["last_status"].Equal(str("ONLINE")) || !a["last_health_check"].Equal(str("2026-01-02T03:04:05Z")) {
					t.Fatal("missing channel metadata")
				}
				if !b["provided"].Equal(types.BoolValue(true)) || !b["credential_id"].IsNull() || !b["last_health_check"].IsNull() {
					t.Fatal("incorrect shared channel metadata")
				}
			}
		})
	}
}
