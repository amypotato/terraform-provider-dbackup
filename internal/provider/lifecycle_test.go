package provider

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"terraform-provider-dbackup/internal/client"
)

func testAPI(t *testing.T, handler http.HandlerFunc) *client.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := client.New(srv.URL+"/api", "test", "test")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAdapterSecretRotation(t *testing.T) {
	ctx := t.Context()
	adapter := connectionKind{name: "source", kind: "database"}
	prior := adapterState{ID: str("db"), Name: str("test"), Adapter: str("mysql"), Version: types.Int64Value(1)}
	for _, tc := range []struct {
		name       string
		version    int64
		wantSecret bool
	}{
		{"edit only", 1, false}, {"edit and rotate", 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := prior
			plan.Version = types.Int64Value(tc.version)
			plan.Config = types.MapValueMust(types.StringType, map[string]attr.Value{"host": str("new.invalid")})
			cfg := plan
			cfg.Secrets = types.MapValueMust(types.StringType, map[string]attr.Value{"password": str("new-secret")})
			c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "PUT" || r.URL.Path != "/api/adapters/db" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				var payload struct{ Config map[string]string }
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				value, ok := payload.Config["password"]
				if ok != tc.wantSecret || ok && value != "new-secret" || payload.Config["host"] != "new.invalid" {
					t.Error("wrong config or secret rotation")
				}
				_, _ = io.WriteString(w, `{"success":true}`)
			})
			if id, err := adapter.save(ctx, c, &plan, &prior, &cfg); err != nil || id != "db" {
				t.Fatalf("save: %q, %v", id, err)
			}
		})
	}
}

func TestShareChecksSavedRecipients(t *testing.T) {
	ctx := t.Context()
	m := share().(*managed[shareState])
	old := shareState{ID: str("channel"), Adapter: str("channel"), All: types.BoolValue(false), Tenants: testSet("first"), Allow: types.BoolValue(true)}
	c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("stale plan sent %s", r.Method)
		}
		_, _ = io.WriteString(w, `{"data":{"configId":"channel","kind":"channel","shared":true,"reach":{"beyond":false},"settings":{"tenantIds":["first","new"]}}}`)
	})
	_, updateErr := m.save(ctx, c, &old, &old, nil)
	for op, err := range map[string]error{"update": updateErr, "destroy": m.remove(ctx, c, &old)} {
		if err == nil || !strings.Contains(err.Error(), "changed after planning") {
			t.Errorf("%s accepted stale recipients: %v", op, err)
		}
	}
}

// Exercise the framework's delete entry point with real generated HTTP calls.
// An ambiguous 404 must never discard state without checking current access.
func TestDeleteConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"already absent", 200, `{"data":{"members":[]}}`, false},
		{"still present", 200, `{"data":{"members":[{"id":"user","group":{"id":"g"}}]}}`, true},
		{"no access", 403, "{}", true},
		{"unknown tenant", 404, "{}", true},
		{"invalid response", 200, "{}", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			m := member().(*managed[memberState])
			m.c = testAPI(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "DELETE /api/tenants/t/members/user":
					w.WriteHeader(404)
				case "GET /api/tenants/t/members":
					w.WriteHeader(tc.status)
					_, _ = io.WriteString(w, tc.body)
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
			})
			var schema resource.SchemaResponse
			m.Schema(ctx, resource.SchemaRequest{}, &schema)
			state := tfsdk.State{Schema: schema.Schema}
			if d := state.Set(ctx, memberState{ID: str("t/user"), Tenant: str("t"), User: str("user"), Group: str("g")}); d.HasError() {
				t.Fatal(d)
			}
			var resp resource.DeleteResponse
			m.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
		})
	}
}

func TestAdapterRefreshFiltersRolesAndSecrets(t *testing.T) {
	ctx := t.Context()
	kind := connectionKind{name: "directory_source", kind: "storage", role: "SOURCE"}
	c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("type") != "storage" || r.URL.Query().Get("role") != "SOURCE" {
			t.Error("wrong role filter")
		}
		_, _ = io.WriteString(w, `[
 {"id":"other","name":"untouched","type":"storage","adapterId":"sftp","storageRole":"DESTINATION"},
 {"id":"files","name":"files","type":"storage","adapterId":"sftp","storageRole":"SOURCE","config":"{\"port\":22,\"password\":\"canary\",\"privateKey\":\"canary\"}"}
 ]`)
	})
	s := adapterState{ID: str("files"), Version: types.Int64Value(2)}
	if err := kind.read(ctx, c, &s); err != nil {
		t.Fatal(err)
	}
	got := stringMap(s.Config)
	if len(got) != 1 || got["port"] != "22" || s.Version.ValueInt64() != 2 || !s.Secrets.IsNull() {
		t.Error("unexpected public config, version or secrets")
	}
	s.ID = str("other")
	if err := kind.read(ctx, c, &s); !errors.Is(err, client.ErrAbsent) {
		t.Fatalf("wrong role: %v", err)
	}
}

func TestMissingMemberWithoutPriorIdentity(t *testing.T) {
	ctx := t.Context()
	m := member().(*managed[memberState])
	m.c = testAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"data":{"members":[]}}`)
	})
	var schema resource.SchemaResponse
	m.Schema(ctx, resource.SchemaRequest{}, &schema)
	state := tfsdk.State{Schema: schema.Schema}
	if d := state.Set(ctx, memberState{ID: str("t/user"), Tenant: str("t"), User: str("user"), Group: str("g")}); d.HasError() {
		t.Fatal(d)
	}
	var identity resource.IdentitySchemaResponse
	m.IdentitySchema(ctx, resource.IdentitySchemaRequest{}, &identity)
	resp := resource.ReadResponse{State: state, Identity: &tfsdk.ResourceIdentity{
		Schema: identity.IdentitySchema,
		Raw:    tftypes.NewValue(identity.IdentitySchema.Type().TerraformType(ctx), nil),
	}}
	m.Read(ctx, resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
		t.Fatalf("expected missing member to leave state: %v", resp.Diagnostics)
	}
	var id types.String
	if d := resp.Identity.GetAttribute(ctx, path.Root("id"), &id); d.HasError() || id.ValueString() != "t/user" {
		t.Fatalf("missing prior member ID in response: %v", d)
	}
}
