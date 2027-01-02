package provider

import (
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestJobsInventory(t *testing.T) {
	for _, tc := range []struct {
		name, reply  string
		status, size int
	}{
		{"empty", "[]", 200, 0},
		{"duplicates by name", `[{"id":"a","name":"Twin","enabled":false},{"id":"b","name":"Twin","enabled":true,"schedule":"unused","schedulePreset":{"schedule":"0 1 * * *"}}]`, 200, 2},
		{"duplicate ID", `[{"id":"a","name":"X","enabled":false},{"id":"a","name":"Y","enabled":true}]`, 200, -1},
		{"missing enabled", `[{"id":"a","name":"X"}]`, 200, -1},
		{"denied", "[]", 403, -1},
		{"null", "null", 200, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.RequestURI() != "/api/jobs" {
					t.Error("unexpected request")
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.reply)
			})
			var s jobsInventoryState
			err := readJobsInventory(t.Context(), c, &s)
			if (err != nil) != (tc.size < 0) {
				t.Fatalf("error %v", err)
			}
			if err != nil {
				return
			}
			if s.IDs.IsNull() || s.Jobs.IsNull() || len(s.IDs.Elements()) != tc.size || len(s.Jobs.Elements()) != tc.size {
				t.Fatal("incorrect job inventory")
			}
			if tc.size == 2 && !s.Jobs.Elements()["b"].(types.Object).Attributes()["schedule"].Equal(str("0 1 * * *")) {
				t.Fatal("expected preset schedule")
			}
		})
	}
}
