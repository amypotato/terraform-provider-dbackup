"""Check the GoReleaser archives and signed-file inventory without network access."""

import hashlib
import json
from pathlib import Path
import zipfile


def check_sbom(path, archive, digest):
    sbom = json.loads(path.read_text())
    assert sbom["spdxVersion"] == "SPDX-2.3", path
    packages = {p["name"]: p for p in sbom["packages"]}
    assert "github.com/hashicorp/terraform-plugin-framework" in packages, path
    assert {
        "algorithm": "SHA256",
        "checksumValue": digest,
    } in packages[archive]["checksums"], path


def check_packages():
    if not __debug__:
        raise RuntimeError("Package verification requires Python assertions")
    dist = Path("dist")
    version = json.loads((dist / "metadata.json").read_text())["version"]
    project = "terraform-provider-dbackup"
    base = f"{project}_{version}"
    manifest = Path("terraform-registry-manifest.json")
    assert json.loads(manifest.read_text()) == {
        "version": 1,
        "metadata": {"protocol_versions": ["6.0"]},
    }

    # GoReleaser uploads the manifest from the source tree under its release name.
    expected = {
        f"{base}_manifest.json": hashlib.sha256(manifest.read_bytes()).hexdigest()
    }
    for system in ("linux", "darwin", "windows"):
        for arch in ("amd64", "arm64"):
            archive = dist / f"{base}_{system}_{arch}.zip"
            binary = f"{project}_v{version}" + (".exe" if system == "windows" else "")
            with zipfile.ZipFile(archive) as package:
                assert package.testzip() is None, archive.name
                assert package.getinfo(binary).file_size > 0
                assert package.read("LICENSE") == Path("LICENSE").read_bytes()
                assert set(package.namelist()) == {
                    "LICENSE",
                    binary,
                    "README.md",
                    "DBackup-API-LICENSE",
                    "DBackup-API-NOTICE.md",
                }, archive.name
            expected[archive.name] = hashlib.sha256(archive.read_bytes()).hexdigest()
            sbom = dist / (archive.name + ".spdx.json")
            check_sbom(sbom, archive.name, expected[archive.name])
            expected[sbom.name] = hashlib.sha256(sbom.read_bytes()).hexdigest()

    sums = (dist / f"{base}_SHA256SUMS").read_text().splitlines()
    assert sorted(sums) == sorted(
        f"{digest}  {name}" for name, digest in expected.items()
    )
    print(f"Verified {base} archives and SBOMs for six platforms and protocol 6.0")


if __name__ == "__main__":
    check_packages()
