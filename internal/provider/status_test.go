package provider

import (
	"io"
	"net/http"
	"testing"
)

func TestOperationalReads(t *testing.T) {
	c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected write")
		}
		var reply string
		switch r.URL.RequestURI() {
		case "/api/health":
			reply = `{"status":"healthy","database":"connected","uptime":0}`
		case "/api/adapters/db/health-history?limit=1":
			reply = `{"history":[{"status":"OFFLINE","latencyMs":52,"error":"private"}],"since":"2026-01-01T10:00:00Z","lastPassedAt":null}`
		case "/api/adapters/unchecked/health-history?limit=1":
			reply = `{"history":[]}`
		case "/api/jobs":
			reply = `[{"id":"job","name":"Nightly"}]`
		case "/api/jobs/job/runs":
			reply = `{"data":{"runs":[{"status":"Success","startedAt":"2026-01-01T00:00:00Z"},{"status":"Failed","startedAt":"2026-01-02T00:00:00Z"}],"successRate":{"succeeded":1,"failed":1,"partial":0},"lastSuccess":{"at":"2026-01-01T00:00:00Z"}}}`
		default:
			t.Error(r.URL.RequestURI())
		}
		_, _ = io.WriteString(w, reply)
	})
	ctx := t.Context()
	var instance healthState
	if err := readHealth(ctx, c, &instance); err != nil || instance.Status.ValueString() != "healthy" || instance.Database.ValueString() != "connected" || instance.Uptime.IsNull() {
		t.Fatalf("health: %v", err)
	}
	adapter := connectionHealthState{ID: str("db")}
	if err := readConnectionHealth(ctx, c, &adapter); err != nil || adapter.Status.ValueString() != "OFFLINE" || adapter.Latency.ValueInt64() != 52 || !adapter.LastPassed.IsNull() {
		t.Fatalf("check: %v", err)
	}
	adapter.ID = str("unchecked")
	if err := readConnectionHealth(ctx, c, &adapter); err != nil || !adapter.Status.IsNull() || !adapter.Latency.IsNull() || !adapter.Since.IsNull() {
		t.Fatalf("empty check: %v", err)
	}
	job := jobStatusState{ID: str("job")}
	if err := readJobStatus(ctx, c, &job); err != nil || job.Status.ValueString() != "Failed" || job.Failed.ValueInt64() != 1 || job.Success.ValueString() != "2026-01-01T00:00:00Z" {
		t.Fatalf("history: %v", err)
	}
	job.ID = str("hidden")
	if readJobStatus(ctx, c, &job) == nil {
		t.Error("accepted invisible job")
	}
}

func TestIncompleteStatus(t *testing.T) {
	c := testAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/jobs" {
			_, _ = io.WriteString(w, `[{"id":"job","name":"Nightly"}]`)
			return
		}
		_, _ = io.WriteString(w, `{}`)
	})
	ctx := t.Context()
	if readHealth(ctx, c, &healthState{}) == nil || readConnectionHealth(ctx, c, &connectionHealthState{ID: str("db")}) == nil || readJobStatus(ctx, c, &jobStatusState{ID: str("job")}) == nil {
		t.Error("missing fields reported as valid")
	}
}
