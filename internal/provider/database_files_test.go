package provider

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDatabaseFileConfig(t *testing.T) {
	for _, tc := range []struct {
		name, adapter string
		files         map[string]attr.Value
		path          bool
		valid         bool
	}{
		{"single", "sqlite", nil, true, true},
		{"neither", "sqlite", nil, false, false},
		{"both", "sqlite", map[string]attr.Value{"a": str("/data/a")}, true, false},
		{"unknown", "sqlite", map[string]attr.Value{"a": types.StringUnknown()}, false, true},
		{"null", "sqlite", map[string]attr.Value{"a": types.StringNull()}, false, false},
		{"blank", "sqlite", map[string]attr.Value{"a": str(" ")}, false, false},
		{"option", "sqlite", map[string]attr.Value{"-a": str("/data/a")}, false, false},
		{"too long", "sqlite", map[string]attr.Value{strings.Repeat("x", 201): str("/data/a")}, false, false},
		{"same path", "sqlite", map[string]attr.Value{"a": str("/data/one"), "b": str("/data/sub/../one")}, false, false},
		{"firebird", "firebird", map[string]attr.Value{"a": str("/data/main.fdb")}, false, true},
		{"unsupported", "mysql", map[string]attr.Value{"a": str("/a")}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := sourceState{adapterState: adapterState{Adapter: str(tc.adapter)}, Files: types.MapNull(types.StringType)}
			if tc.files != nil {
				s.Files = types.MapValueMust(types.StringType, tc.files)
			}
			if tc.path {
				s.Config = types.MapValueMust(types.StringType, map[string]attr.Value{"path": str("/a")})
			}
			if _, err := s.databaseFiles(); (err == nil) != tc.valid {
				t.Fatalf("validation error: %v", err)
			}
		})
	}
}

func TestNamedFileRoundTrip(t *testing.T) {
	r := remoteAdapter{Type: "database", AdapterID: "sqlite", Config: `{"mode":"local","databases":[{"name":"z","path":"/z/main.db"},{"name":"a","path":"/a/main.db"}]}`}
	values, err := connectionFields(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	s := sourceState{adapterState: adapterState{Adapter: str("sqlite")}, Files: values["database_files"].(types.Map)}
	files, err := s.databaseFiles()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(files)
	if err != nil || string(raw) != `[{"name":"a","path":"/a/main.db"},{"name":"z","path":"/z/main.db"}]` {
		t.Fatal("incorrect wire format or order")
	}
	r.Config = `{"path":"/data/legacy.sqlite"}`
	values, err = connectionFields(t.Context(), r)
	if err != nil || stringMap(values["database_files"].(types.Map))["legacy.sqlite"] != "/data/legacy.sqlite" {
		t.Fatal("legacy filename missing")
	}
	for _, bad := range []string{
		`{"databases":[{"name":"a","path":"/a"},{"name":"a","path":"/b"}]}`,
		`{"databases":[{"name":"a","path":"https://private@host"}]}`,
		`{"databases":["private"]}`,
	} {
		r.Config = bad
		if _, err := connectionFields(t.Context(), r); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal("expected a safe error")
		}
	}
	r.Provided = json.RawMessage(`{"owner":"other"}`)
	values, err = connectionFields(t.Context(), r)
	if err != nil || !values["database_files"].IsNull() {
		t.Fatal("provided source exposed files")
	}
}

func TestHealthIntervalMetadata(t *testing.T) {
	for raw, expected := range map[string]int64{
		`{}`:                                  0,
		`{"healthCheckIntervalMinutes":0}`:    0,
		`{"healthCheckIntervalMinutes":1441}`: 0,
		`{"healthCheckIntervalMinutes":2.5}`:  0,
		`{"healthCheckIntervalMinutes":"15"}`: 15,
		`{"healthCheckIntervalMinutes":1440}`: 1440,
	} {
		got := healthInterval(raw)
		if got.IsNull() != (expected == 0) || got.ValueInt64() != expected {
			t.Errorf("interval %v, want %d", got, expected)
		}
	}
}
