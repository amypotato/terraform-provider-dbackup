package provider

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	"terraform-provider-dbackup/internal/client"
)

func TestManualAssignmentOwnership(t *testing.T) {
	for _, tc := range []struct {
		name, rows   string
		absent, fail bool
	}{
		{"history", `[{"databaseName":"orders.eu","tenantId":"old","validUntil":"2026-01-01"}]`, true, false},
		{"returned", `[{"databaseName":"orders.eu","tenantId":null,"validUntil":null}]`, true, false},
		{"unrelated", `[{"databaseName":"other","tenantId":"other","validUntil":null}]`, true, false},
		{"hidden", `[{"databaseName":"orders.eu","tenantId":"beyond-reach","validUntil":null}]`, false, true},
		{"missing tenant", `[{"databaseName":"orders.eu","validUntil":null}]`, false, true},
		{"missing end", `[{"databaseName":"orders.eu","tenantId":"t"}]`, false, true},
		{"missing collection", `null`, false, true},
		{"active", `[{"databaseName":"orders.eu","tenantId":"t","validUntil":null}]`, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/adapters/db/database-assignments" {
					t.Error("wrong request")
				}
				_, _ = io.WriteString(w, `{"data":{"assignments":`+tc.rows+`}}`)
			})
			a := assignment().(*managed[assignmentState])
			s := assignmentState{ID: str("db/orders.eu")}
			err := a.read(t.Context(), c, &s)
			if errors.Is(err, client.ErrAbsent) != tc.absent || (err != nil) != (tc.absent || tc.fail) {
				t.Fatalf("read: %v", err)
			}
			if err == nil && (s.Tenant.ValueString() != "t" || s.Database.ValueString() != "orders.eu" || s.Source.ValueString() != "db") {
				t.Fatal("incomplete imported assignment")
			}
		})
	}
}

func TestManualAssignmentWrites(t *testing.T) {
	for _, tc := range []struct {
		name, data    string
		create, write bool
	}{
		{"manual takeover", `{"assignments":[{"databaseName":"a/b","tenantId":"t","validUntil":null}]}`, true, false},
		{"rule takeover", `{"assignments":[],"databases":[{"name":"a/b","owner":{"via":"rule"}}],"rules":[]}`, true, false},
		{"uncached with rules", `{"assignments":[],"databases":[],"rules":[{"validUntil":null}]}`, true, false},
		{"stale destroy", `{"assignments":[{"databaseName":"a/b","tenantId":"other","validUntil":null}]}`, false, false},
		{"return one", `{"assignments":[{"databaseName":"a/b","tenantId":"t","validUntil":null}]}`, false, true},
		{"assign one", `{"assignments":[],"rules":[],"databases":[]}`, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" {
					_, _ = io.WriteString(w, `{"data":`+tc.data+`}`)
					return
				}
				if !tc.write || r.Method != "PUT" || r.URL.Path != "/api/adapters/db/database-assignments" {
					t.Error("unexpected write")
				}
				var req struct{ Assignments []map[string]any }
				if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Assignments) != 1 {
					t.Error("expected a single assignment")
					return
				}
				item := req.Assignments[0]
				tenant, ok := item["tenantId"]
				if !ok || item["database"] != "a/b" || tc.create && tenant != "t" || !tc.create && tenant != nil {
					t.Error("incorrect assignment change")
				}
				_, _ = io.WriteString(w, `{"data":{"changed":1}}`)
			})
			a := assignment().(*managed[assignmentState])
			s := assignmentState{ID: str("db/a/b"), Source: str("db"), Database: str("a/b"), Tenant: str("t")}
			if a.checkID("db/a/b") != nil || a.checkID("../a") == nil || a.checkID("db/ x") == nil {
				t.Fatal("bad composite ID validation")
			}
			var err error
			if tc.create {
				_, err = a.save(t.Context(), c, &s, nil, &s)
			} else {
				err = a.remove(t.Context(), c, &s)
			}
			if (err == nil) != tc.write {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}
