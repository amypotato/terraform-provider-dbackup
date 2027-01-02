package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestTemplateFields(t *testing.T) {
	for _, tc := range []struct {
		kind, raw string
		valid     bool
	}{
		{"retention", `{"config":{"mode":"NONE"}}`, true},
		{"retention", `{"config":{"mode":"SIMPLE"}}`, false},
		{"retention", `{"config":{"mode":"SMART","smart":{"daily":7,"weekly":4,"monthly":6,"yearly":0}}}`, true},
		{"retention", `{"config":{"mode":"SMART","smart":{"daily":-1}}}`, false},
		{"notifications", `{"channels":[],"jobIds":[]}`, true},
		{"notifications", `{"channels":[]}`, false},
		{"notifications", `{"channels":[],"jobIds":["x","x"]}`, false},
		{"notifications", `{"channels":[],"jobIds":["bad/id"]}`, false},
		{"notifications", `{"jobIds":[],"channels":[{"configId":"a","events":"FAILED"},{"configId":"a","events":"SUCCESS"}]}`, false},
		{"excludes", `{"patterns":[]}`, false},
	} {
		var row templateRow
		if err := json.Unmarshal([]byte(tc.raw), &row); err != nil {
			t.Fatal(err)
		}
		fields, err := row.fields(t.Context(), tc.kind)
		if (err == nil) != tc.valid {
			t.Fatalf("%s error %v", tc.raw, err)
		}
		if tc.valid && row.Config.Mode == "SMART" {
			m := fields["smart_counts"].(types.Map).Elements()
			if !m["hourly"].Equal(types.Int64Value(0)) || !m["daily"].Equal(types.Int64Value(7)) {
				t.Fatal("incorrect retention tiers")
			}
		}
	}
}

func TestRetentionFlags(t *testing.T) {
	for _, tc := range []struct {
		raw                   string
		defaultPolicy, system types.Bool
	}{
		{`{"isDefault":true,"isSystem":false}`, types.BoolValue(true), types.BoolValue(false)},
		{`{"isDefault":false,"isSystem":true}`, types.BoolValue(false), types.BoolValue(true)},
		{`{}`, types.BoolNull(), types.BoolNull()},
	} {
		var row templateRow
		if err := json.Unmarshal([]byte(tc.raw), &row); err != nil {
			t.Fatal(err)
		}
		row.Config.Mode = "NONE"
		fields, err := row.retention(t.Context())
		if err != nil || !fields["is_default"].Equal(tc.defaultPolicy) || !fields["is_system"].Equal(tc.system) {
			t.Errorf("wrong flags for %s: %v", tc.raw, err)
		}
	}
}

func TestNotificationTemplateAssociations(t *testing.T) {
	var d *lookup
	for _, factory := range templateLookups() {
		if l := factory().(*lookup); l.name == "notification_template" {
			d = l
			break
		}
	}
	if d == nil {
		t.Fatal("missing notification template data source")
	}
	for _, status := range []int{200, 403} {
		calls := 0
		c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			if r.Method != "GET" || r.URL.RequestURI() != "/api/templates" {
				t.Error("unexpected template request")
			}
			w.WriteHeader(status)
			_, _ = io.WriteString(w, `{"data":{"notifications":[{"id":"t","name":"Alerts","isDefault":true,"isSystem":false,"jobIds":["j2","j1"],"channels":[{"configId":"email","events":"FAILED"}]}]}}`)
		})
		_, fields, err := d.resolve(t.Context(), c, lookupState{ID: str("t")})
		if calls != 1 || (err != nil) != (status == 403) {
			t.Fatalf("status %d: calls %d, error %v", status, calls, err)
		}
		if err != nil {
			continue
		}
		jobs, _ := observedStrings([]string{"j1", "j2"})
		if !fields["job_ids"].Equal(jobs) || !fields["is_default"].Equal(types.BoolValue(true)) || !fields["is_system"].Equal(types.BoolValue(false)) {
			t.Fatal("wrong template associations or flags")
		}
	}
}
