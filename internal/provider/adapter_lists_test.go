package provider

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAdapterLists(t *testing.T) {
	listType := types.ListType{ElemType: types.StringType}
	values := []string{"ops@example.org", "alerts@example.org"}
	recipients, _ := types.ListValueFrom(t.Context(), types.StringType, values)
	for _, tc := range []struct {
		name, key string
		value     attr.Value
		ok        bool
	}{
		{"email", "to", recipients, true},
		{"empty", "to", types.ListValueMust(types.StringType, nil), false},
		{"unknown", "to", types.ListUnknown(types.StringType), true},
		{"unknown item", "to", types.ListValueMust(types.StringType, []attr.Value{types.StringUnknown()}), true},
		{"null item", "to", types.ListValueMust(types.StringType, []attr.Value{types.StringNull()}), false},
		{"secret", "password", recipients, false},
		{"duplicate", "to", recipients, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := map[string]string{"from": "backup@example.org"}
			if tc.name == "duplicate" {
				fields["to"] = "ops@example.org"
			}
			cfg, _ := types.MapValueFrom(t.Context(), types.StringType, fields)
			s := adapterState{Adapter: str("email"), Config: cfg, ConfigLists: types.MapValueMust(listType, map[string]attr.Value{tc.key: tc.value})}
			if err := validateAdapter(t.Context(), &s); (err == nil) != tc.ok {
				t.Fatalf("validation %v", err)
			}
			if tc.name == "email" {
				opts, err := options(&s)
				if err != nil || !reflect.DeepEqual(opts["to"], values) {
					t.Fatal("lost recipient order")
				}
			}
		})
	}
	if !listSetting("mysql", "database") || listSetting("redis", "database") {
		t.Fatal("wrong database list capability")
	}
}
