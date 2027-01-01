package provider

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDatabaseCatalog(t *testing.T) {
	for _, tc := range []struct {
		name, server, rows string
		coverage, fail     bool
	}{
		{"hidden", "", "[]", false, true},
		{"never read", `{"id":"db"}`, "[]", true, false},
		{"limited", `{"id":"db","readError":"private"}`, `[{"serverId":"db","kind":"database","name":"orders"}]`, false, false},
		{"wrong source", `{"id":"db"}`, `[{"serverId":"other","kind":"database","name":"orders"}]`, false, true},
		{"incomplete coverage", `{"id":"db"}`, `[{"serverId":"db","kind":"database","name":"orders"}]`, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			total := 1
			if tc.rows == "[]" {
				total = 0
			}
			c := testAPI(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = fmt.Fprintf(w, `{"data":{"total":%d,"coverage":%t,"serverList":[%s],"rows":%s}}`, total, tc.coverage, tc.server, tc.rows)
			})
			s := catalogState{Source: str("db")}
			err := readCatalog(t.Context(), c, &s)
			if (err != nil) != tc.fail {
				t.Fatalf("error %v", err)
			}
			if !tc.fail && (!s.ReadAt.IsNull() || s.Uncovered.IsNull() == tc.coverage || len(s.Names.Elements()) != total || s.Failed.ValueBool() != (tc.name == "limited")) {
				t.Fatalf("unexpected catalog %+v", s)
			}
		})
	}
}

func TestCatalogPages(t *testing.T) {
	c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("server") != "db" {
			t.Error("missing source filter")
		}
		row := `{"serverId":"db","name":"a","kind":"database","jobIds":["j"]}`
		if q.Get("page") == "2" {
			row = `{"serverId":"db","name":"b","kind":"database","jobIds":[]}`
		}
		_, _ = fmt.Fprintf(w, `{"data":{"total":2,"coverage":true,"serverList":[{"id":"db"}],"rows":[%s]}}`, row)
	})
	s := catalogState{Source: str("db")}
	want, _ := observedStrings([]string{"b"})
	if err := readCatalog(t.Context(), c, &s); err != nil || len(s.Rows.Elements()) != 2 || !s.Uncovered.Equal(want) {
		t.Fatalf("catalog %+v error %v", s, err)
	}
}

func TestLiveDatabases(t *testing.T) {
	for body, valid := range map[string]bool{`{"databases":[]}`: true, `{"databases":["one","two"]}`: true, `{}`: false, `{"databases":["a","a"]}`: false} {
		c := testAPI(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) })
		s := liveDatabasesState{Source: types.StringValue("db")}
		if err := readLiveDatabases(t.Context(), c, &s); (err == nil) != valid {
			t.Fatalf("%s error %v", body, err)
		}
	}
}
