package provider

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestCredentialsInventory(t *testing.T) {
	const profile = `{"id":"a","name":"Twin","description":"Notes","type":"WEBHOOK","createdAt":"2026-01-02T03:04:05Z","updatedAt":"2026-01-02T04:04:05Z","data":{"url":"private"},"secretStatus":{"authHeader":false,"private":true}}`
	const other = `{"id":"b","name":"Twin","description":null,"type":"WEBHOOK","createdAt":"2026-01-02T03:04:05Z","updatedAt":"2026-01-02T04:04:05Z"}`
	for _, tc := range []struct {
		name, reply  string
		status, size int
	}{
		{"empty", `{"data":[]}`, 200, 0},
		{"duplicates by name", `{"data":[` + profile + "," + other + "]}", 200, 2},
		{"duplicate ID", `{"data":[` + profile + "," + profile + "]}", 200, -1},
		{"invalid row", `{"data":[{}]}`, 200, -1},
		{"null", `{"data":null}`, 200, -1},
		{"missing", "{}", 200, -1},
		{"denied", "{}", 403, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.RequestURI() != "/api/credentials" {
					t.Error("unexpected credential request")
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.reply)
			})
			var s credentialsInventoryState
			err := readCredentialsInventory(t.Context(), c, &s)
			if (err != nil) != (tc.size < 0) {
				t.Fatalf("error %v", err)
			}
			if err != nil {
				return
			}
			if s.IDs.IsNull() || s.Credentials.IsNull() || len(s.IDs.Elements()) != tc.size || len(s.Credentials.Elements()) != tc.size || strings.Contains(s.Credentials.String(), "private") {
				t.Fatal("incorrect or unsafe credential inventory")
			}
			if tc.size == 2 {
				a := s.Credentials.Elements()["a"].(types.Object).Attributes()
				b := s.Credentials.Elements()["b"].(types.Object).Attributes()
				if !a["description"].Equal(str("Notes")) || !a["secret_status"].(types.Map).Elements()["authHeader"].Equal(types.BoolValue(false)) {
					t.Fatal("missing profile metadata")
				}
				if !b["description"].IsNull() || !b["secret_status"].IsNull() {
					t.Fatal("missing fields must stay null")
				}
			}
		})
	}
}
