package client

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestConfiguration(t *testing.T) {
	for _, endpoint := range []string{"", "http://example.org/api", "https://dbackup.example", "https://user:pass@host/api", "https://host/api?key=value", "https://host/api#x"} {
		if _, err := New(endpoint, "key", "test"); err == nil {
			t.Errorf("accepted %q", endpoint)
		}
	}
	for _, key := range []string{"", " ", "a\nb", "Bearer key"} {
		if _, err := New("https://example.org/api", key, "test"); err == nil {
			t.Error("accepted invalid token")
		}
	}
}

func testClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c, e := New(srv.URL+"/prefix/api/", "test-secret", "test")
	if e != nil {
		t.Fatal(e)
	}
	return c
}

func TestGeneratedTransport(t *testing.T) {
	var count atomic.Int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-secret" || r.Header.Get("User-Agent") != "terraform-provider-dbackup/test" {
			t.Error("missing headers")
		}
		if r.URL.Path != "/prefix/api/jobs" {
			t.Errorf("wrong URL %s", r.URL.Path)
		}
		if count.Add(1) <= 2 || r.Method == "POST" {
			w.Header().Set("Retry-After", "0")
			http.Error(w, "test-secret", 429)
			return
		}
		io.WriteString(w, `[{"id":"a","name":"orders"}]`)
	})
	rows, err := Decode[[]Ref](c.ListJobs(t.Context()))
	if err != nil || len(rows) != 1 || rows[0].ID != "a" || count.Load() != 3 {
		t.Fatalf("GET: %v %v", rows, err)
	}
	_, err = Created(c.CreateJobWithBody(t.Context(), JSON, Body{"name": "new"}.Reader()))
	if err == nil || !strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "test-secret") || count.Load() != 4 {
		t.Fatalf("POST retried or unsafe error: %v", err)
	}
}

func TestRejectRedirectAndForeignRequest(t *testing.T) {
	var count atomic.Int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		http.Redirect(w, r, "/login", http.StatusTemporaryRedirect)
	})
	if _, err := Decode[[]Ref](c.Extra(t.Context(), "templates")); err == nil || count.Load() != 1 {
		t.Fatal("redirect followed")
	}
	req, _ := http.NewRequest("GET", "https://elsewhere.invalid/api/jobs", nil)
	if _, err := c.Do(req); err == nil || req.Header.Get("Authorization") != "" {
		t.Fatal("unguarded foreign request")
	}
	if _, err := c.Extra(t.Context(), "../admin"); err == nil {
		t.Fatal("unguarded extension")
	}
}

func TestResponses(t *testing.T) {
	for _, tc := range []struct {
		status int
		raw    string
		want   string
	}{
		{201, `{"id":"a"}`, "a"}, {200, `{"data":{"id":"b"}}`, "b"}, {200, `{"id":"../x"}`, ""},
		{200, `{"success":false,"id":"a","message":"secret"}`, ""}, {200, "null", ""}, {200, "secret", ""}, {204, "", ""},
		{401, "secret", ""}, {403, "secret", ""}, {404, "secret", ""}, {500, "secret", ""},
	} {
		id, err := Created(&http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.raw))}, nil)
		if (err == nil) != (tc.want != "") || id != tc.want || (err != nil && strings.Contains(err.Error(), "secret")) || (tc.status == 404) != errors.Is(err, Err404) {
			t.Errorf("status %d: id=%q err=%v", tc.status, id, err)
		}
	}
}
