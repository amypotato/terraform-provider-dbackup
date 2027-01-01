package provider

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"terraform-provider-dbackup/internal/client"
)

func TestProtocolSchema(t *testing.T) {
	srv := providerserver.NewProtocol6(New("test")())()
	s, e := srv.GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{})
	if e != nil {
		t.Fatal(e)
	}
	for _, d := range s.Diagnostics {
		t.Errorf("%s: %s", d.Summary, d.Detail)
	}
	if len(s.ResourceSchemas) != 10 || len(s.DataSourceSchemas) != 16 {
		t.Fatal("unexpected resource or data source count")
	}
	for _, name := range []string{"source", "destination", "directory_source", "notification_channel", "credential"} {
		found := false
		for _, a := range s.ResourceSchemas["dbackup_"+name].Block.Attributes {
			if a.Name == "data_wo" || a.Name == "secrets_wo" {
				found = a.WriteOnly && a.Sensitive
			}
		}
		if !found {
			t.Errorf("%s does not protect secrets", name)
		}
	}
}

func TestJobValidation(t *testing.T) {
	ctx := t.Context()
	s := jobState{Source: types.StringUnknown(), Databases: textSet(ctx, []string{"orders"}), Schedule: str("0 4 L * *")}
	if err := validateJob(ctx, &s); err != nil {
		t.Fatal(err)
	}
	s.Source = str("source")
	for name, change := range map[string]func(*jobState){
		"no source":       func(j *jobState) { j.Source = types.StringNull() },
		"implicit all":    func(j *jobState) { j.Databases = types.SetNull(types.StringType) },
		"empty selection": func(j *jobState) { j.Databases = types.SetValueMust(types.StringType, nil) },
		"blank":           func(j *jobState) { j.Databases = textSet(ctx, []string{" "}) },
		"null": func(j *jobState) {
			j.Databases = types.SetValueMust(types.StringType, []attr.Value{types.StringNull()})
		},
		"conflict": func(j *jobState) { j.All = types.BoolValue(true) },
		"bad cron": func(j *jobState) { j.Schedule = str("60 3 * * *") },
		"channels and templates": func(j *jobState) {
			j.Channels = textSet(ctx, []string{"c"})
			j.Templates = textList(ctx, []string{"t"})
		},
		"duplicates": func(j *jobState) {
			d := destinationState{Adapter: str("a")}
			j.Destinations, _ = types.ListValueFrom(ctx, destinations().GetType().(types.ListType).ElemType, []destinationState{d, d})
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := s
			change(&p)
			if validateJob(ctx, &p) == nil {
				t.Error("expected invalid job")
			}
		})
	}
}

func TestPartialJobUpdate(t *testing.T) {
	ctx := t.Context()
	s := jobState{
		Destinations: types.ListNull(destinations().GetType().(types.ListType).ElemType),
		Folders:      types.ListNull(folders().GetType().(types.ListType).ElemType),
		Templates:    types.ListNull(types.StringType),
		Source:       str("a"), Schedule: str("0 0 * * *"), Databases: textSet(ctx, []string{"orders"}), Channels: textSet(ctx, []string{"notice"})}
	p := s
	p.Schedule = str("15 3 * * *")
	b, e := jobBody(ctx, &p, &s)
	if e != nil || !reflect.DeepEqual(b, body{"schedule": "15 3 * * *"}) {
		t.Fatalf("schedule change: %#v %v", b, e)
	}
	p = s
	p.Channels = types.SetNull(types.StringType)
	p.All = types.BoolValue(true)
	p.Databases = types.SetNull(types.StringType)
	b, e = jobBody(ctx, &p, &s)
	if e != nil || !reflect.DeepEqual(b, body{"notificationIds": []string{}, "databases": []string{}}) {
		t.Fatalf("clear: %#v %v", b, e)
	}
}

func TestAdapterFields(t *testing.T) {
	ctx := t.Context()
	cfg := func(m map[string]string) types.Map {
		v, d := types.MapValueFrom(ctx, types.StringType, m)
		if d.HasError() {
			t.Fatal(d)
		}
		return v
	}
	s := adapterState{Adapter: str("mysql"), Config: cfg(map[string]string{"port": "3306", "tls": "true"})}
	b, e := options(&s)
	if e != nil || !reflect.DeepEqual(b, body{"port": 3306, "tls": true}) {
		t.Fatalf("settings: %#v %v", b, e)
	}
	for _, k := range append([]string{"PASSWORD"}, secrets...) {
		s.Config = cfg(map[string]string{k: "value"})
		if validateAdapter(ctx, &s) == nil {
			t.Errorf("%s allowed in public config", k)
		}
	}
	s.Config = types.MapNull(types.StringType)
	s.Secrets = cfg(map[string]string{"password": "secret"})
	if validateAdapter(ctx, &s) == nil {
		t.Error("missing rotation version")
	}
	s.Version = types.Int64Value(1)
	if e := validateAdapter(ctx, &s); e != nil {
		t.Fatal(e)
	}
	s.Adapter = str("docker-volume")
	if validateAdapter(ctx, &s) == nil {
		t.Error("host-local adapter allowed")
	}
}

func TestLookup(t *testing.T) {
	rows := []client.Ref{{ID: "a", Name: "Twin"}, {ID: "b", Name: "Twin"}}
	for _, name := range []string{"Twin", "twin", "missing"} {
		if _, e := findRef(rows, lookupState{Name: str(name)}); e == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if row, e := findRef(rows, lookupState{ID: str("b")}); e != nil || row != rows[1] {
		t.Fatalf("lookup: %v %v", row, e)
	}
}

func TestJobDisappearance(t *testing.T) {
	for _, tc := range []struct {
		status int
		raw    string
		absent bool
	}{
		{200, "[]", true}, {200, "[{}]", false}, {200, "null", false}, {200, "{}", false}, {401, "[]", false}, {403, "[]", false}, {404, "[]", false},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.status); io.WriteString(w, tc.raw) }))
		c, e := client.New(srv.URL+"/api", "test", "test")
		if e != nil {
			t.Fatal(e)
		}
		err := readJob(t.Context(), c, &jobState{ID: str("job")})
		srv.Close()
		if err == nil || errors.Is(err, client.ErrAbsent) != tc.absent {
			t.Errorf("response %d %q: %v", tc.status, tc.raw, err)
		}
	}
}

func TestPlatformGuards(t *testing.T) {
	m := member().(*managed[memberState])
	for _, id := range []string{"single", "tenant/../user", "tenant/", "/user"} {
		if m.checkID(id) == nil {
			t.Errorf("unexpected import ID %s", id)
		}
	}
	if m.checkID("tenant/user") != nil {
		t.Error("invalid composite ID")
	}
	if share().(*managed[shareState]).remove(t.Context(), nil, &shareState{}) == nil {
		t.Error("unshare accepted")
	}
	if tenant().(*managed[tenantState]).remove(t.Context(), nil, &tenantState{ID: str("default")}) == nil {
		t.Error("home tenant delete accepted")
	}
}

func TestAdvancedJobReadAndUpdate(t *testing.T) {
	ctx := t.Context()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "testdata/job.json")
	}))
	defer srv.Close()
	c, e := client.New(srv.URL+"/api", "test", "test")
	if e != nil {
		t.Fatal(e)
	}
	old := jobState{ID: str("job")}
	if err := readJob(ctx, c, &old); err != nil {
		t.Fatal(err)
	}
	if old.Encryption.ValueString() != "vault" || old.PG.ValueString() != "ZSTD:3" || !old.Hash.ValueBool() || old.Every.ValueInt64() != 10 ||
		old.Mode.ValueString() != "INCREMENTAL" || !old.Templates.Equal(textList(ctx, []string{"alerts"})) {
		t.Fatal("advanced fields lost on refresh")
	}
	p := old
	p.Schedule = str("0 1 * * *")
	b, e := jobBody(ctx, &p, &old)
	if e != nil || !reflect.DeepEqual(b, body{"schedule": "0 1 * * *"}) {
		t.Fatalf("schedule change: %#v %v", b, e)
	}
	p = old
	p.PG = types.StringNull()
	items := p.Destinations.Elements()
	items[0], items[1] = items[1], items[0]
	p.Destinations = types.ListValueMust(destinations().GetType().(types.ListType).ElemType, items)
	b, e = jobBody(ctx, &p, &old)
	want := body{"pgCompression": "", "destinations": []body{
		{"configId": "second", "priority": 0, "retentionPolicyId": nil},
		{"configId": "first", "priority": 1, "retentionPolicyId": "keep"},
	}}
	if e != nil || !reflect.DeepEqual(b, want) {
		t.Fatalf("reorder: %#v %v", b, e)
	}
}

func TestExistingMembershipIsNotAdopted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("unexpected write: %s", r.Method)
		}
		io.WriteString(w, `{"data":{"members":[{"id":"user","group":{"id":"g"}}]}}`)
	}))
	defer srv.Close()
	c, e := client.New(srv.URL+"/api", "test", "test")
	if e != nil {
		t.Fatal(e)
	}
	m := member().(*managed[memberState])
	_, e = m.save(t.Context(), c, &memberState{Tenant: str("t"), User: str("user"), Group: str("other")}, nil, nil)
	if e == nil {
		t.Error("membership adopted")
	}
}
