// Package smoke exercises a GoReleaser ZIP through both real plugin hosts.
// It uses a loopback API and never compiles or substitutes the provider.
package smoke

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	dist      = flag.String("dist", "", "GoReleaser output directory relative to this test package")
	target    = flag.String("target", "", "expected native GOOS_GOARCH")
	namespace = flag.String("namespace", "local", "registry namespace")
)

const platform = runtime.GOOS + "_" + runtime.GOARCH

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestPackage(t *testing.T) {
	if *dist == "" {
		t.Skip("use make smoke with a built snapshot")
	}
	if *target != "" && *target != platform {
		t.Fatalf("expected %s, running on %s", *target, platform)
	}
	var meta struct{ Version string }
	if err := json.Unmarshal(read(t, filepath.Join(*dist, "metadata.json")), &meta); err != nil {
		t.Fatal(err)
	}
	base := "terraform-provider-dbackup_" + meta.Version
	name := base + "_" + platform + ".zip"
	archive := read(t, filepath.Join(*dist, name))
	sums := read(t, filepath.Join(*dist, base+"_SHA256SUMS"))
	expected := fmt.Sprintf("%x  %s", sha256.Sum256(archive), name)
	if !strings.Contains("\n"+string(sums)+"\n", "\n"+expected+"\n") {
		t.Fatalf("missing or incorrect SHA256 for %s", name)
	}
	t.Log(expected)
	for _, cli := range []string{"tofu", "terraform"} {
		t.Run(cli, func(t *testing.T) {
			host := "registry.terraform.io"
			if cli == "tofu" {
				host = "registry.opentofu.org"
			}
			work := t.TempDir()
			source := strings.ToLower(*namespace) + "/dbackup"
			mirror := filepath.Join(work, "mirror", host, source)
			if err := os.MkdirAll(mirror, 0700); err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(mirror, name), archive)
			config := strings.NewReplacer("local/dbackup", source, `"0.1.0"`, fmt.Sprintf("%q", meta.Version)).Replace(string(read(t, "../../examples/main.tf")))
			write(t, filepath.Join(work, "main.tf"), []byte(config))
			run := command(t, cli, work, jobServer(t).URL)
			var version struct{ Platform string }
			if err := json.Unmarshal(run(0, "version", "-json"), &version); err != nil || version.Platform != platform {
				t.Fatalf("expected native %s CLI, got %q: %v", platform, version.Platform, err)
			}
			run(0, "init", "-input=false", "-plugin-dir=mirror")
			run(0, "validate", "-no-color")
			schema := run(0, "providers", "schema", "-json")
			if !bytes.Contains(schema, []byte(host+"/"+source)) || !bytes.Contains(schema, []byte("dbackup_job")) {
				t.Fatal("missing provider schema")
			}
			run(0, "apply", "-input=false", "-auto-approve")
			run(0, "state", "rm", "dbackup_job.nightly")
			run(0, "import", "-input=false", "dbackup_job.nightly", "job")
			run(0, "plan", "-input=false", "-detailed-exitcode")
			run(0, "destroy", "-input=false", "-auto-approve")
			if out := run(1, "plan", "-no-color", "-input=false", "-var=source_id=bad/id"); !bytes.Contains(out, []byte("Invalid DBackup ID")) {
				t.Fatalf("unexpected validation diagnostic: %s", out)
			}
		})
	}
}

// Keep local CLI overrides, credentials and provider caches out of the test.
func command(t *testing.T, cli, work, endpoint string) func(int, ...string) []byte {
	t.Helper()
	rc := filepath.Join(work, "empty.tfrc")
	write(t, rc, nil)
	var env []string
	for _, v := range os.Environ() {
		key := strings.ToUpper(v)
		if !strings.HasPrefix(key, "TF_") && !strings.HasPrefix(key, "TOFU_") && !strings.HasPrefix(key, "DBACKUP_") {
			env = append(env, v)
		}
	}
	env = append(env,
		"CHECKPOINT_DISABLE=1", "TF_CLI_CONFIG_FILE="+rc, "TF_IN_AUTOMATION=1",
		"TF_VAR_source_id=db", "TF_VAR_destination_id=storage",
		"DBACKUP_ENDPOINT="+endpoint+"/api", "DBACKUP_API_KEY=smoke-key",
	)
	return func(code int, args ...string) []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, cli, args...)
		cmd.Dir, cmd.Env = work, env
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code {
			t.Fatalf("%s %v: %v\n%s\n%s", cli, args, err, stderr.String(), out)
		}
		if code != 0 {
			return append(out, stderr.Bytes()...)
		}
		return out
	}
}

// Model just the collection and delete operations used by the paused job example.
func jobServer(t *testing.T) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	var job map[string]any
	var deleted bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer smoke-key" {
			http.Error(w, "missing auth", http.StatusUnauthorized)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /api/jobs":
			if job != nil || json.NewDecoder(r.Body).Decode(&job) != nil || job["enabled"] != false {
				http.Error(w, "invalid job", http.StatusBadRequest)
				return
			}
			job["id"] = "job"
			// DBackup serializes the selected database names on read.
			databases, err := json.Marshal(job["databases"])
			if err != nil {
				t.Error(err)
				return
			}
			job["databases"] = string(databases)
			job["notifications"], job["notificationTemplates"], job["sources"] = []any{}, []any{}, []any{}
			_, _ = w.Write([]byte(`{"id":"job"}`))
		case "GET /api/jobs":
			if job == nil {
				_, _ = w.Write([]byte("[]"))
				return
			}
			_ = json.NewEncoder(w).Encode([]any{job})
		case "DELETE /api/jobs/job":
			deleted = job != nil
			job = nil
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(func() {
		server.Close()
		if !t.Failed() && !deleted {
			t.Error("job was not created and deleted")
		}
	})
	return server
}
