package provider

import (
	"encoding/json"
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
		{"notifications", `{"channels":[]}`, true},
		{"notifications", `{"channels":[{"configId":"a","events":"FAILED"},{"configId":"a","events":"SUCCESS"}]}`, false},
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
