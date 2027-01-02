"""CLI acceptance against a new, isolated DBackup instance. No caller-supplied endpoint."""

from http.server import BaseHTTPRequestHandler, HTTPServer
from threading import Thread
import argparse
import io
import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess
import tempfile
import urllib.request
import time
import zipfile
from contextlib import contextmanager

ROOT = Path(__file__).resolve().parents[1]
# Pin the v0.2.0 source independently of the local mirror labels.
BASELINE = "40f5b16244476d2f59d771e7dc818b31b26f06d0"
PREVIOUS, CURRENT = "0.2.0", "0.2.1"
DEFAULT_VERSION = "5.2.0"
http = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def docker(*args, env=None):
    return subprocess.check_output(["docker", *args], env=env, text=True).strip()


@contextmanager
def lab(version=DEFAULT_VERSION):
    nonce = secrets.token_hex(16)
    proc = None
    cid = None
    try:
        env = dict(
            os.environ,
            ENCRYPTION_KEY=secrets.token_hex(32),
            BETTER_AUTH_SECRET=secrets.token_urlsafe(36),
        )
        cid = docker(
            "run",
            "--rm",
            "-d",
            "--network",
            "none",
            "-e",
            "ENCRYPTION_KEY",
            "-e",
            "BETTER_AUTH_SECRET",
            "-e",
            "TRUSTED_PROXIES=none",
            "-e",
            "BETTER_AUTH_URL=http://127.0.0.1:3000",
            "-e",
            "DISABLE_HTTPS=true",
            "-e",
            "DBACKUP_DISCOVERY=" + nonce,
            "-e",
            f"DATABASE_URL=file:/data/db/lab-{nonce}.db",
            "skyfay/dbackup:v" + version,
            env=env,
        )
        for file in ("test/seed.cjs", "test/relay.cjs", "discovery/probe.cjs"):
            docker("cp", str(ROOT / file), cid + ":/tmp/")
        # The relay exits on EOF when run without stdin. Wait for schema creation
        # before seeding, then let the isolated app load its test quotas on startup.
        assert docker("exec", cid, "node", "/tmp/relay.cjs") == "ready"
        key = docker("exec", cid, "node", "/tmp/seed.cjs", nonce)
        assert key.startswith("dbackup_")
        docker("restart", "-t", "3", cid)
        proc = subprocess.Popen(
            ["docker", "exec", "-i", cid, "node", "/tmp/relay.cjs"],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            text=True,
        )
        assert proc.stdout.readline().strip() == "ready"

        forbidden = []

        class Relay(BaseHTTPRequestHandler):
            def log_message(self, *_):
                pass

            def forward(self):
                auth = self.headers.get("Authorization")
                if auth != "Bearer " + key or not self.path.startswith("/api/"):
                    self.send_error(403)
                    return
                parts = self.path.split("?")[0].split("/")
                if {"run", "restore", "restore-files", "purge"}.intersection(parts):
                    forbidden.append(self.command)
                    self.send_error(403)
                    return
                body = self.rfile.read(
                    int(self.headers.get("Content-Length", 0))
                ).decode()
                msg = dict(
                    authorization=auth, path=self.path, method=self.command, body=body
                )
                print(json.dumps(msg), file=proc.stdin, flush=True)
                status, raw = json.loads(proc.stdout.readline())
                if status >= 400:
                    print(self.command, self.path, status, flush=True)
                self.send_response(status)
                self.send_header("Content-Type", "application/json")
                self.end_headers()
                self.wfile.write(raw.encode())

            do_GET = do_POST = do_PUT = do_PATCH = do_DELETE = forward

        class LabServer(HTTPServer):
            request_queue_size = 64

        with LabServer(("127.0.0.1", 0), Relay) as server:
            Thread(target=server.serve_forever, daemon=True).start()
            try:
                yield f"http://127.0.0.1:{server.server_port}/api", key, cid
            finally:
                server.shutdown()
            assert not forbidden, "unexpected operational request through provider relay"
    finally:
        if cid:
            docker("rm", "-fv", cid)
        if proc:
            proc.wait(timeout=10)


def baseline(folder):
    archive = subprocess.check_output(
        [
            "git",
            "archive",
            "--format=zip",
            BASELINE,
            "--",
            "go.mod",
            "go.sum",
            "internal",
            "main.go",
            "test/main.tf",
        ],
        cwd=ROOT,
    )
    source = folder / "baseline"
    with zipfile.ZipFile(io.BytesIO(archive)) as files:
        files.extractall(source)
    return source


def run(cli, folder, endpoint, key, schema_only, upgrade=False, cid=None, version=DEFAULT_VERSION):
    host = "registry.opentofu.org" if cli == "tofu" else "registry.terraform.io"
    platform = subprocess.check_output(
        ["go", "env", "GOOS", "GOARCH"], text=True
    ).split()
    mirror = folder / "mirror"

    def build(source, version):
        package = mirror / host / "local/dbackup" / version / "_".join(platform)
        package.mkdir(parents=True)
        subprocess.run(
            [
                "go",
                "build",
                "-ldflags",
                "-X main.version=" + version,
                "-o",
                str(package / ("terraform-provider-dbackup_v" + version)),
                ".",
            ],
            cwd=source,
            check=True,
        )

    build(ROOT, CURRENT)
    fixture = ROOT
    if upgrade:
        fixture = baseline(folder)
        build(fixture, PREVIOUS)
    config = folder / "cli.tfrc"
    config.write_text(
        'provider_installation {\n filesystem_mirror { path = "'
        + str(mirror)
        + '" }\n}\n'
    )
    provider_tf = folder / "provider.tf"
    current_config = (ROOT / "test/provider.tf").read_text()
    provider_tf.write_text(
        current_config.replace(CURRENT, PREVIOUS) if upgrade else current_config
    )
    shutil.copy(fixture / "test/main.tf", folder)
    secret = secrets.token_hex(20)
    protected = [key, secret]
    env = {
        k: v
        for k, v in os.environ.items()
        if not k.startswith(("TF_", "TOFU_", "DBACKUP_"))
    }
    env.update(
        TF_CLI_CONFIG_FILE=str(config),
        TF_IN_AUTOMATION="1",
        CHECKPOINT_DISABLE="1",
        TF_CLI_ARGS_plan="-parallelism=3",
        TF_CLI_ARGS_apply="-parallelism=3",
        TF_CLI_ARGS_destroy="-parallelism=3",
        TF_VAR_secret=secret,
        DBACKUP_ENDPOINT=endpoint,
        DBACKUP_API_KEY=key,
    )

    def cmd(*args, code=0):
        print(cli, *args[:2], flush=True)
        result = subprocess.run(
            [cli, *args],
            cwd=folder,
            env=env,
            capture_output=True,
            text=True,
            timeout=140,
        )
        output = result.stdout + result.stderr
        if any(value in output for value in protected):
            raise RuntimeError("Sensitive value in CLI output")
        if result.returncode != code:
            raise RuntimeError(output[-3500:])
        return output if code == 1 else result.stdout

    cmd("init", "-input=false")
    cmd("validate", "-no-color")
    schema = json.loads(cmd("providers", "schema", "-json"))["provider_schemas"]
    provider = next(v for k, v in schema.items() if k.endswith("/local/dbackup"))
    if upgrade:
        assert len(provider["resource_schemas"]) == 11
        assert len(provider["data_source_schemas"]) == 24
    else:
        for kind, pages in (("resource", "resources"), ("data_source", "data-sources")):
            documented = {"dbackup_" + f.stem for f in (ROOT / "docs" / pages).glob("*.md")}
            assert set(provider[kind + "_schemas"]) == documented
    # Exercise planning errors without depending on any server-side validation.
    main = folder / "main.tf"
    config_text = main.read_text()
    main.write_text(
        """
resource "dbackup_credential" "incomplete" {
  name = "Missing login"
  type = "USERNAME_PASSWORD"
}
"""
    )
    assert "Missing credential data" in cmd("plan", "-input=false", "-no-color", code=1)
    main.write_text(
        """
resource "dbackup_connection_share" "invalid" {
  adapter_id = "channel"
  tenant_ids = [null]
}
"""
    )
    assert "Invalid DBackup ID" in cmd("validate", "-no-color", code=1)
    main.write_text(config_text)
    if schema_only:
        return

    def state():
        raw = (folder / "terraform.tfstate").read_text()
        assert all(value not in raw for value in protected)
        return {
            r["type"]: r["instances"][0]["attributes"]
            for r in json.loads(raw)["resources"]
            if r["mode"] == "managed"
        }

    def api(path, method="GET", body=None):
        request = urllib.request.Request(
            endpoint + path,
            method=method,
            data=json.dumps(body).encode() if body is not None else None,
            headers={
                "Authorization": "Bearer " + key,
                "Content-Type": "application/json",
            },
        )
        with http.open(request, timeout=30) as response:
            result = json.load(response)
        if isinstance(result, dict):
            assert not result.get("error") and result.get("success", True), path
            return result.get("data", result)
        return result

    def plan():
        cmd("plan", "-detailed-exitcode", "-no-color", "-input=false")

    cmd("plan", "-out=plan.bin", "-no-color", "-input=false")
    with zipfile.ZipFile(folder / "plan.bin") as archive:
        for name in archive.namelist():
            assert secret.encode() not in archive.read(
                name
            ) and key.encode() not in archive.read(name)
    cmd("apply", "-no-color", "plan.bin")
    initial = state()
    assert len(initial) == 10
    plan()
    if upgrade:
        lock = folder / ".terraform.lock.hcl"
        assert f'"{PREVIOUS}"' in lock.read_text()
        provider_tf.write_text(current_config)
        cmd("init", "-upgrade", "-input=false")
        assert f'"{CURRENT}"' in lock.read_text()
        # A refresh could conceal dropped attributes by reading them from the API.
        cmd("plan", "-refresh=false", "-detailed-exitcode", "-no-color", "-input=false")
        cmd("apply", "-refresh-only", "-auto-approve", "-no-color")
        # Only the new database_files attribute is absent from v0.2.0 state.
        initial["dbackup_source"]["database_files"] = None
        assert state() == initial, "provider upgrade changed managed attributes"
        plan()
        cmd("destroy", "-no-color", "-auto-approve")
        assert not state()
        return

    job = initial["dbackup_job"]["id"]
    # Change the real key in this disposable database, leaving the relay and
    # provider credentials untouched. A failed refresh must keep managed state.
    docker("cp", str(ROOT / "test/revoke.cjs"), cid + ":/tmp/")
    for action, status in (("remove-read", 403), ("disable", 401)):
        docker("exec", cid, "node", "/tmp/revoke.cjs", action)
        try:
            error = cmd(
                "apply", "-refresh-only", "-auto-approve", "-no-color",
                "-target=dbackup_job.backup", code=1,
            )
            assert f"DBackup {status}" in error, "unexpected refresh error"
            if action == "remove-read":
                assert "Cannot refresh job" in error
            assert state() == initial, "revocation discarded managed state"
        finally:
            docker("exec", cid, "node", "/tmp/revoke.cjs", "restore")
        assert [r["id"] for r in api("/jobs")] == [job]
        plan()

    addresses = {
        r["type"]: r["type"] + "." + r["name"]
        for r in json.loads((folder / "terraform.tfstate").read_text())["resources"]
        if r["mode"] == "managed"
    }
    cmd("state", "rm", *addresses.values())
    identity = False
    if cli == "terraform":
        cli_version = json.loads(cmd("version", "-json"))["terraform_version"]
        identity = tuple(map(int, cli_version.split(".")[:2])) >= (1, 12)

    def changes(filename):
        plan_json = json.loads(cmd("show", "-json", filename))
        return {
            r["type"]: r["change"]
            for r in plan_json["resource_changes"]
            if r["mode"] == "managed"
        }

    imports = folder / "import.tf"
    with imports.open("w") as out:
        for kind, address in addresses.items():
            value = "id = " + json.dumps(initial[kind]["id"])
            if identity:
                value = "identity = { " + value + " }"
            print(f"import {{\n  to = {address}\n  {value}\n}}", file=out)
    cmd("plan", "-out=import.bin", "-input=false", "-no-color")
    imported = changes("import.bin")
    assert imported.keys() == initial.keys()
    for kind, change in imported.items():
        assert change.get("importing") is not None, kind
        assert change["before"]["id"] == initial[kind]["id"], kind
        # The API cannot return local rotation counters or unshare consent.
        local = {"data_wo_version", "secrets_wo_version", "allow_unshare"}
        expected = {k for k in local if initial[kind].get(k)}
        assert change["actions"] == (["update"] if expected else ["no-op"]), kind
        changed = {
            k for k, v in change["before"].items() if v != change["after"].get(k)
        }
        assert changed == expected, (kind, changed)
    cmd("apply", "-no-color", "import.bin")
    imports.unlink()
    assert state() == initial
    if cli == "tofu":
        cmd("state", "rm", "dbackup_job.backup")
        cmd("import", "-no-color", "dbackup_job.backup", job)
    plan()
    env["TF_VAR_revision"] = "2"
    secret = secrets.token_hex(20)
    protected.append(secret)
    env["TF_VAR_secret"] = secret
    cmd("apply", "-no-color", "-auto-approve")
    updated = state()
    assert initial.keys() == updated.keys()
    for kind, old in initial.items():
        new = updated[kind]
        assert old != new, f"{kind} had no lifecycle change"
        # Rule edits end the old rule and create a replacement. All other
        # updates must preserve identity, including credential rotation.
        replaced = kind == "dbackup_database_assignment_rule"
        assert (old["id"] != new["id"]) == replaced, kind
    assert updated["dbackup_connection_share"]["all_tenants"]
    assert (
        updated["dbackup_tenant_member"]["group_id"]
        != initial["dbackup_tenant_member"]["group_id"]
    )
    assert (
        updated["dbackup_job"]["encryption_profile_id"]
        == initial["dbackup_job"]["encryption_profile_id"]
    )
    plan()
    # Change remote settings directly. Ending a rule also covers recovery
    # when an object disappears outside the provider.
    api("/jobs/" + job, "PUT", {"schedule": "30 4 * * *"})
    for kind in ("source", "directory_source", "destination", "notification_channel"):
        adapter = updated["dbackup_" + kind]["id"]
        api("/adapters/" + adapter, "PUT", {"name": "Drift " + kind})
    api(
        "/credentials/" + updated["dbackup_credential"]["id"],
        "PUT",
        {"name": "Changed login"},
    )
    tenant = updated["dbackup_tenant"]["id"]
    api("/tenants/" + tenant, "PATCH", {"name": "Changed customer"})
    member = initial["dbackup_tenant_member"]
    api(
        f"/tenants/{member['tenant_id']}/members/{member['user_id']}",
        "PATCH",
        {"groupId": member["group_id"]},
    )
    channel = updated["dbackup_notification_channel"]["id"]
    api(
        f"/adapters/{channel}/share",
        "PUT",
        {"allTenants": False, "tenantIds": [tenant]},
    )
    rule = "dbackup_database_assignment_rule"
    source, rule_id = updated[rule]["id"].split("/")
    api(f"/adapters/{source}/database-assignments/rules/{rule_id}", "DELETE")
    cmd(
        "plan",
        "-detailed-exitcode",
        "-out=drift.bin",
        "-no-color",
        "-input=false",
        code=2,
    )
    drift = changes("drift.bin")
    assert drift.keys() == updated.keys()
    for kind, change in drift.items():
        assert change["actions"] == (["create"] if kind == rule else ["update"]), kind
    cmd("apply", "-no-color", "drift.bin")
    repaired = state()
    assert repaired[rule]["id"] != updated[rule]["id"]
    updated[rule]["id"] = repaired[rule]["id"]
    assert repaired == updated
    plan()
    # Keep a second, unmanaged destination outside the import fixture.
    second = api("/adapters", "POST", {
        "type": "storage", "storageRole": "DESTINATION", "adapterId": "s3-generic",
        "name": "Second storage",
        "config": {"bucket": "second", "region": "us-east-1",
                   "endpoint": "https://second.invalid", "accessKeyId": "lab",
                   "secretAccessKey": secret},
    })["id"]
    primary = updated["dbackup_job"]["destinations"][0]
    alternate = {"adapter_id": second, "retention_policy_id": next(
        p["id"] for p in api("/templates")["retention"] if p["name"] == "Simple - 14 Days"
    )}

    def edit_job(targets, resume=False):
        env["TF_VAR_test_destinations"] = json.dumps(targets)
        if resume:
            # Choose a different month so the scheduler never runs this dummy job.
            env["TF_VAR_resume_schedule"] = f"0 0 1 {time.gmtime().tm_mon % 12 + 1} *"
        else:
            env.pop("TF_VAR_resume_schedule", None)
        cmd("apply", "-no-color", "-auto-approve")
        remote = next(r for r in api("/jobs") if r["id"] == job)
        assert remote["enabled"] is resume
        observations = folder / "scheduler.tf"
        shutil.copy(ROOT / "test/fixtures/scheduler.tf", observations)
        plan()
        observations.unlink()
        assert [(d["configId"], d["retentionPolicyId"]) for d in remote["destinations"]] == [
            (d["adapter_id"], d["retention_policy_id"]) for d in targets
        ]
        plan()

    edit_job([primary, alternate], resume=True)
    edit_job([alternate, primary])
    edit_job([dict(primary, retention_policy_id=alternate["retention_policy_id"])])
    edit_job([primary])
    del env["TF_VAR_test_destinations"]
    api("/adapters/" + second, "DELETE")
    assert state() == updated

    # Delete the job through the API. Only the missing job should be recreated.
    api("/jobs/" + job, "DELETE")
    cmd("plan", "-detailed-exitcode", "-out=missing.bin", "-no-color", "-input=false", code=2)
    assert {kind: change["actions"] for kind, change in changes("missing.bin").items()
            if change["actions"] != ["no-op"]} == {"dbackup_job": ["create"]}
    cmd("apply", "-no-color", "missing.bin")
    new_id = state()["dbackup_job"]["id"]
    assert new_id != job
    updated["dbackup_job"]["id"] = new_id
    initial["dbackup_job"]["id"] = new_id
    assert state() == updated
    plan()

    # Link one unmanaged, paused job. The managed job uses a direct channel.
    template = next(t for t in api("/templates")["notifications"] if t["name"] == "Lab failures")
    linked = api("/jobs", "POST", {
        "name": "Linked job", "sourceId": source, "enabled": False,
        "schedule": "0 2 * * *", "databases": ["orders"],
        "destinations": [{"configId": primary["adapter_id"], "priority": 0,
                          "retentionPolicyId": primary["retention_policy_id"]}],
        "notificationTemplateIds": [template["id"]],
    })["id"]
    env["TF_VAR_linked_job_id"] = linked

    # Exercise by-ID reads against created fixtures without retaining them in state.
    refs = folder / "lookups.tf"
    refs.write_text(
        "".join(
            f'data "{kind}" "by_id" {{ id = "{attrs["id"]}" }}\n'
            for kind, attrs in initial.items()
            if kind
            not in {
                "dbackup_connection_share",
                "dbackup_tenant_member",
                "dbackup_database_assignment_rule",
            }
        )
    )
    with refs.open("a") as out:
        print((ROOT / "test/fixtures/channels.tf").read_text(), file=out)
        print((ROOT / "test/fixtures/credential.tf").read_text(), file=out)
        print('data "dbackup_health" "instance" {}', file=out)
        print(f'data "dbackup_job_status" "latest" {{ job_id = "{updated["dbackup_job"]["id"]}" }}', file=out)
        print(f'data "dbackup_connection_health" "source" {{ adapter_id = "{source}" }}', file=out)
        print((ROOT / "test/fixtures/template.tf").read_text(), file=out)
        for kind, name in {
            "schedule_preset": "Lab daily",
            "exclude_pattern_preset": "Lab excludes",
            "api_key": "broad",
        }.items():
            print(f'data "dbackup_{kind}" "by_name" {{ name = "{name}" }}', file=out)
    plan()
    refs.unlink()
    del env["TF_VAR_linked_job_id"]
    api("/jobs/" + linked, "DELETE")
    # Keep a sibling assignment as a control across writes and deletion.
    server = api("/adapters", "POST", {
        "type": "database", "adapterId": "mysql", "name": "Manual assignments",
        "config": {"host": "db.invalid", "user": "lab", "password": secret},
    })["id"]
    path = f"/adapters/{server}/database-assignments"

    def assign(database, owner):
        api(path, "PUT", {"assignments": [{"database": database, "tenantId": owner}]})

    def owners():
        return {r["databaseName"]: r["tenantId"] for r in api(path)["assignments"]
                if r["validUntil"] is None and r["tenantId"] is not None}

    assign("control", tenant)
    assignment = folder / "assignment.tf"
    address = "dbackup_database_assignment.example"
    example = ROOT / "examples/resources/dbackup_database_assignment/resource.tf"
    assignment.write_text(example.read_text().replace("SOURCE_ID", server).replace("CUSTOMER_ID", tenant))
    cmd("apply", "-no-color", "-auto-approve")
    assert owners() == {"orders.eu": tenant, "control": tenant}
    cmd("state", "rm", address)
    cmd("import", "-no-color", address, server + "/orders.eu")
    plan()
    other = api("/tenants", "POST", {"name": "Other customer"})["id"]
    assign("orders.eu", other)
    cmd("plan", "-detailed-exitcode", "-out=owner.bin", "-input=false", code=2)
    assert changes("owner.bin")["dbackup_database_assignment"]["actions"] == ["update"]
    cmd("apply", "-no-color", "owner.bin")
    assert owners() == {"orders.eu": tenant, "control": tenant}
    plan()
    assignment.unlink()
    cmd("apply", "-no-color", "-auto-approve")
    assert owners() == {"control": tenant}
    assign("control", None)
    api("/tenants/" + other, "DELETE")
    api("/adapters/" + server, "DELETE")

    # Verify child deletions while their parent routes are still reachable.
    cmd(
        "destroy",
        "-no-color",
        "-auto-approve",
        "-target=dbackup_connection_share.notice",
        "-target=dbackup_database_assignment_rule.orders",
    )
    assert api(f"/adapters/{channel}/share")["shared"] is False
    rules = api(f"/adapters/{source}/database-assignments/rules")
    assert not any(rule["validUntil"] is None for rule in rules)

    cmd("destroy", "-no-color", "-auto-approve")
    assert not state()
    for kind, route in {
        "job": "/jobs",
        "source": "/adapters?type=database",
        "directory_source": "/adapters?type=storage&role=SOURCE",
        "destination": "/adapters?type=storage&role=DESTINATION",
        "notification_channel": "/adapters?type=notification",
        "credential": "/credentials",
        "tenant": "/tenants",
    }.items():
        rows = api(route)
        assert isinstance(rows, list), kind
        assert updated["dbackup_" + kind]["id"] not in [r["id"] for r in rows], kind
    member = updated["dbackup_tenant_member"]
    members = api("/tenants/" + member["tenant_id"] + "/members")["members"]
    assert member["user_id"] not in [r["id"] for r in members]

    # Exercise an array-only edit and ensure import preserves order and shape.
    email = (ROOT / "test/fixtures/email.tf").read_text()
    main.write_text(email)
    cmd("apply", "-no-color", "-auto-approve")
    channel = state()["dbackup_notification_channel"]
    recipients = channel["config_lists"]["to"]
    assert recipients == ["ops@example.org", "alerts@example.org"]
    plan()
    main.write_text(email.replace('"ops@example.org", ', ""))
    cmd("apply", "-no-color", "-auto-approve")
    address = "dbackup_notification_channel.email"
    cmd("state", "rm", address)
    cmd("import", "-no-color", address, channel["id"])
    assert state()["dbackup_notification_channel"]["config_lists"]["to"] == recipients[1:]
    plan()
    cmd("destroy", "-no-color", "-auto-approve")
    assert not state()

    if version == "5.2.0":
        # No SSH server is needed to configure files or read their saved names.
        fixture = (ROOT / "test/fixtures/sqlite.tf").read_text()
        main.write_text(fixture)
        cmd("apply", "-no-color", "-auto-approve")
        source = state()["dbackup_source"]
        assert source["database_files"] == {"orders": "/data/orders.db", "logs": "/data/logs.db"}
        plan()
        api("/adapters/" + source["id"], "PUT", {"metadata": {"healthCheckIntervalMinutes": 15}})
        env["TF_VAR_expected_interval"] = "15"
        main.write_text(fixture.replace("/data/logs.db", "/archive/logs.db"))
        cmd("apply", "-no-color", "-auto-approve")
        plan()
        address = "dbackup_source.sqlite"
        cmd("state", "rm", address)
        cmd("import", "-no-color", address, source["id"])
        assert state()["dbackup_source"]["database_files"]["logs"] == "/archive/logs.db"
        # Restore the write-only counter after import.
        cmd("apply", "-no-color", "-auto-approve")
        plan()
        cmd("destroy", "-no-color", "-auto-approve")
        assert not state()
        del env["TF_VAR_expected_interval"]

    # Reuse the now-empty state. Only the fixture operator can trigger a run
    # or download the encrypted file, directly inside the isolated container.
    shutil.copy(ROOT / "test/fixtures/retention.tf", main)
    docker("cp", str(ROOT / "test/backup.cjs"), cid + ":/tmp/")
    operator = ("exec", cid, "node", "/tmp/backup.cjs")
    docker(*operator, "prepare")
    cmd("apply", "-no-color", "-auto-approve")
    archive_job = state()["dbackup_job"]["id"]
    plan()
    digest = docker(*operator, "run", archive_job)
    assert len(digest) == 64
    plan()
    cmd("destroy", "-no-color", "-auto-approve")
    assert not state()
    assert archive_job not in [r["id"] for r in api("/jobs")]
    assert docker(*operator, "verify") == digest, "backup changed after job destroy"


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("cli", choices=("tofu", "terraform"))
    parser.add_argument("--dbackup", choices=("5.1.0", "5.2.0"), default=DEFAULT_VERSION)
    parser.add_argument("--schema", action="store_true")
    parser.add_argument("--upgrade", action="store_true")
    args = parser.parse_args()
    cli = args.cli
    with tempfile.TemporaryDirectory(prefix="dbackup-acc-") as work:
        if args.schema:
            run(cli, Path(work), "http://localhost:3000/api", "fake-key", True)
        else:
            with lab(args.dbackup) as (endpoint, key, cid):
                run(
                    cli,
                    Path(work),
                    endpoint,
                    key,
                    False,
                    upgrade=args.upgrade,
                    version=args.dbackup,
                    cid=cid,
                )
