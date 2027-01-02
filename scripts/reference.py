"""Generate user-facing reference tables from the protocol exposed to Terraform."""

import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

from catalog import CONNECTION, LOOKUPS, RESOURCES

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
        provider = json.loads(raw)["provider_schemas"][
            "registry.terraform.io/local/dbackup"
        ]

        # Validate all snippets together with the local provider configuration.
        for name in provider["resource_schemas"]:
            (Path(work) / f"{name}.tf").write_text(
                resource_example(name) + "\n" + import_example(name)
            )
        for name in provider["data_source_schemas"]:
            (Path(work) / f"data_{name}.tf").write_text(lookup_example(name))
        for command in [["fmt", "-check"], ["validate", "-no-color"]]:
            subprocess.run(["terraform", *command], cwd=work, check=True)
        return provider


def resource_example(name):
    return (root / "examples/resources" / name / "resource.tf").read_text()


def import_example(name):
    identifier = RESOURCES[name.removeprefix("dbackup_")][0]
    return f"""import {{
  to = {name}.example
  id = "{identifier}"
}}
"""


OBSERVATIONS = {
    "database_catalog": ('  source_id = "SOURCE_ID"\n', "uncovered_database_names"),
    "live_databases": ('  source_id = "SOURCE_ID"\n', "database_names"),
    "settings": ("", "system_tasks"),
    "scheduler": ("", "timezone"),
    "health": ("", "status"),
    "jobs": ("", "job_ids"),
    "credentials": ("", "credential_ids"),
    "notification_channels": ("", "channel_ids"),
    "job_status": ('  job_id = "JOB_ID"\n', "last_status"),
    "connection_health": ('  adapter_id = "CONNECTION_ID"\n', "status"),
}


def lookup_example(name):
    short = name.removeprefix("dbackup_")
    if short in OBSERVATIONS:
        argument, result = OBSERVATIONS[short]
        return f'''data "{name}" "example" {{
{argument}}}

output "{short}_result" {{
  value = data.{name}.example.{result}
}}
'''
    example, _, _ = LOOKUPS[short]
    return f"""data "{name}" "example" {{
  name = "{example}"
}}

output "{short}_id" {{
  value = data.{name}.example.id
}}
"""


def type_name(kind):
    if isinstance(kind, list):
        return f"{kind[0]}({type_name(kind[1])})"
    return kind


def rows(attrs, prefix=""):
    for name, value in sorted(attrs.items()):
        nested = value.get("nested_type")
        kind = value.get("type")
        if nested:
            kind = nested["nesting_mode"] + "(object)"
        elif isinstance(kind, list):
            kind = type_name(kind)
        flags = [
            f.replace("_", " ")
            for f in ("required", "optional", "computed", "sensitive", "write_only")
            if value.get(f)
        ]
        desc = value.get("description", "").replace("|", "\\|")
        yield f"| `{prefix}{name}` | `{kind}` | {', '.join(flags)} | {desc} |"
        if nested:
            suffix = "." if nested["nesting_mode"] == "single" else "[]."
            yield from rows(nested["attributes"], prefix + name + suffix)


def table(block):
    return "\n".join(
        [
            "| Argument | Type | Behavior | Description |",
            "|---|---|---|---|",
            *rows(block["attributes"]),
        ]
    )


def index(block):
    example = (root / "examples/main.tf").read_text().rstrip()
    return f"""# DBackup provider

{block["description"]} This provider supports DBackup 5.1.0 and 5.2.0. It requires OpenTofu or Terraform 1.11 or newer.

## Configure access

Create an API key in **Access Management → API Keys**. Set `DBACKUP_ENDPOINT` to your instance's API URL, for example `https://backup.example.org/api`. Supply the raw key through `DBACKUP_API_KEY` from your secret manager. HTTPS is required except on loopback.

Each key is scoped to its issuing tenant and the owner's current permissions. Use a separate provider alias and key for each tenant. A bearer key cannot act as a platform administrator. Configure host-local connections in the UI when required.

## Try a paused job

This example uses the local development mirror. From the repository root run `make install`, then `tofu -chdir=examples init -plugin-dir="$PWD/.local-mirror"`. The local version is a development label. For a published build, use the source and version from its registry listing.

Grant `jobs:read` and `jobs:write`. Supply existing connection IDs through `TF_VAR_source_id` and `TF_VAR_destination_id`. Run `tofu -chdir=examples plan` and review the database name and schedule before applying.

```hcl
{example}
```

## Schema

{table(block)}

## Secrets and changes

Use sensitive, ephemeral inputs for write-only values. Provide those inputs again when applying a saved plan. A version change triggers rotation. The provider cannot detect drift in write-only secrets. Protect state and plans because connection settings and object metadata remain visible.

Before importing an object, write matching configuration and check the key's tenant and permissions. Review the first plan for replacements or changes to sharing. If a write is interrupted, check DBackup and import any object that was created before retrying.

See the [full resource and data source reference](reference.md) for permissions, examples and import IDs.
"""


def resource_page(name, block):
    short = name.removeprefix("dbackup_")
    identifier, access, notes = RESOURCES[short]
    if "secrets_wo" in block["attributes"]:
        notes += "\n\n" + CONNECTION
    return f"""# {name} (Resource)

{block["description"]}

**Access** — {access}.

{notes}

## Example usage

```hcl
{resource_example(name).rstrip()}
```

## Schema

{table(block)}

## Import

Write matching configuration and replace `{identifier}` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import {name}.example {identifier}
```

```hcl
{import_example(name).rstrip()}
```

Terraform 1.12 and newer also accept `identity = {{ id = "{identifier}" }}` in place of the import block's `id` argument.
"""


def data_page(name, block):
    short = name.removeprefix("dbackup_")
    if short in OBSERVATIONS:
        return f"""# {name} (Data Source)

{block["description"]} Values reflect the time of the read and can change between plans.

## Example usage

```hcl
{lookup_example(name).rstrip()}
```

## Schema

{table(block)}
"""
    _, grant, notes = LOOKUPS[short]
    return f"""# {name} (Data Source)

Find one {short.replace('_', ' ').replace('api key', 'API key')} visible in this tenant. The lookup requires `{grant}`. {notes}

## Example usage

```hcl
{lookup_example(name).rstrip()}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

{table(block)}
"""


def generate(provider):
    docs = root / "docs"
    provider_block = provider["provider"]["block"]
    (docs / "index.md").write_text(index(provider_block))
    reference = [
        "# DBackup provider reference",
        "Generated with `make docs`. See [provider setup](index.md) and [compatibility](compatibility.md).",
        "## Provider",
        provider_block["description"],
        table(provider_block),
    ]
    for section, entries, render in [
        ("resources", provider["resource_schemas"], resource_page),
        ("data-sources", provider["data_source_schemas"], data_page),
    ]:
        directory = docs / section
        directory.mkdir(exist_ok=True)
        expected = set()
        links = []
        for name, entry in sorted(entries.items()):
            block = entry["block"]
            page = directory / (name.removeprefix("dbackup_") + ".md")
            expected.add(page)
            page.write_text(render(name, block))
            url = page.relative_to(docs).as_posix()
            if section == "resources":
                reference.extend(
                    [
                        f"## {name}",
                        block["description"],
                        f"[Usage and import]({url})",
                        table(block),
                    ]
                )
            else:
                links.append(f"- [`{name}`]({url})")
        stale = set(directory.glob("*.md")) - expected
        if stale:
            raise ValueError(f"Remove obsolete documentation pages: {sorted(stale)}")
        if links:
            reference.extend(
                [
                    "## Data sources",
                    "For object lookups, supply exactly one of `name` or `id`. The lookup returns both. Operational and inventory data sources have separate inputs. Names must match exactly and be unique within the visible collection.",
                    "\n".join(links),
                ]
            )
    (docs / "reference.md").write_text("\n\n".join(reference) + "\n")


if __name__ == "__main__":
    generate(schema(Path(sys.argv[1]).resolve()))
