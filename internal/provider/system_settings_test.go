package provider

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSystemSettings(t *testing.T) {
	const row = `{"id":"system.config_backup","name":"Config backup","timezone":"UTC","schedule":"0 1 * * *","enabled":false,"runOnStartup":true,"platformAdminOnly":true,"lastRun":{"error":"private"}}`
	for _, tc := range []struct {
		name, reply string
		status      int
		valid       bool
	}{
		{"disabled", "[" + row + "]", 200, true},
		{"empty", "[]", 200, true},
		{"grant denied", "[]", 403, false},
		{"missing fields", "[{}]", 200, false},
		{"duplicate", "[" + row + "," + row + "]", 200, false},
		{"mixed time zones", "[" + row + "," + strings.NewReplacer("UTC", "Europe/Dublin", "config_backup", "health_check").Replace(row) + "]", 200, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" {
					t.Error("unexpected write")
				}
				if r.URL.Path == "/api/system/timezone" && tc.name == "empty" {
					_, _ = io.WriteString(w, `{"schedulerTimezone":"UTC"}`)
					return
				}
				if r.URL.RequestURI() != "/api/settings/system-tasks" {
					t.Error("unexpected route")
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.reply)
			})
			var s systemSettingsState
			err := readSystemSettings(t.Context(), c, &s)
			if (err == nil) != tc.valid {
				t.Fatalf("unexpected error %v", err)
			}
			if !tc.valid {
				return
			}
			if s.Timezone.ValueString() != "UTC" || s.Tasks.IsNull() || strings.Contains(s.Tasks.String(), "private") {
				t.Fatal("incorrect task projection")
			}
			if tc.name == "disabled" {
				task := s.Tasks.Elements()["system.config_backup"].(types.Object).Attributes()
				if !task["platform_admin_only"].Equal(types.BoolValue(true)) || !task["enabled"].Equal(types.BoolValue(false)) {
					t.Fatal("unexpected task flags")
				}
			}
		})
	}
}
