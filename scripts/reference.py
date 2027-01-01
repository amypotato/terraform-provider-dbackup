"""Generate user-facing reference tables from the protocol exposed to Terraform."""

import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

root = Path(__file__).resolve().parents[1]


def schema(mirror):
    with tempfile.TemporaryDirectory() as work:
        shutil.copy(root / "examples/main.tf", work)
        subprocess.run(
            ["terraform", "init", "-input=false", "-plugin-dir=" + str(mirror)],
            cwd=work,
            check=True,
        )
        raw = subprocess.check_output(
            ["terraform", "providers", "schema", "-json"], cwd=work
        )
        return json.loads(raw)["provider_schemas"][
            "registry.terraform.io/local/dbackup"
        ]


def rows(attrs, prefix=""):
    for name, value in sorted(attrs.items()):
        nested = value.get("nested_type")
        kind = value.get("type")
        if nested:
            kind = nested["nesting_mode"] + "(object)"
        elif isinstance(kind, list):
            kind = f"{kind[0]}({kind[1]})"
        flags = [
            f.replace("_", " ")
            for f in ("required", "optional", "computed", "sensitive", "write_only")
            if value.get(f)
        ]
        desc = value.get("description", "").replace("|", "\\|")
        yield f"| `{prefix}{name}` | `{kind}` | {', '.join(flags)} | {desc} |"
        if nested:
            yield from rows(nested["attributes"], prefix + name + "[].")


def render(provider):
    yield "# DBackup provider reference"
    yield ""
    yield "Generated with `make docs`. See [the guide](../README.md) for permissions, defaults and import IDs."
    for name, entry in [
        ("Provider", provider["provider"]),
        *sorted(provider["resource_schemas"].items()),
    ]:
        block = entry["block"]
        yield ""
        yield "## " + name
        yield ""
        yield block["description"]
        yield ""
        yield "| Argument | Type | Behavior | Description |"
        yield "|---|---|---|---|"
        yield from rows(block["attributes"])
    yield ""
    yield "## Data sources"
    yield ""
    yield "Supply exactly one of `name` or `id`. Each data source returns both attributes. Names are case-sensitive and must be unique within the visible collection."
    yield ""
    for name in sorted(provider["data_source_schemas"]):
        yield f"- `{name}`"


if __name__ == "__main__":
    ref = "\n".join(render(schema(Path(sys.argv[1]).resolve()))) + "\n"
    (root / "docs/reference.md").write_text(ref)
