"""Generate and optionally submit the WinGet package for a stable GitHub release."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
from zipfile import ZipFile

REPO = "0xjrr/bigtui"
UPSTREAM = "microsoft/winget-pkgs"
PACKAGE = "0xjrr.bigtui"
SCHEMA = "1.28.0"


def gh(*args, payload=None):
    cmd = ["gh", *args]
    if payload is not None:
        cmd.extend(["--input", "-"])
    return json.loads(subprocess.check_output(
        cmd, text=True, input=json.dumps(payload) if payload is not None else None
    ))


def generate(tag, dest):
    version = tag[1:]
    base = f"https://github.com/{REPO}"
    release = f"{base}/releases"
    subprocess.run(["gh", "release", "download", tag, "-R", REPO,
                    "--pattern", "*_windows_*.zip", "--pattern", "checksums.txt",
                    "--dir", str(dest), "--clobber"], check=True)
    hashes = {}
    for line in (dest / "checksums.txt").read_text().splitlines():
        digest, name = line.split()
        hashes[name] = digest
    installers = ""
    for cpu, arch in (("amd64", "x64"), ("arm64", "arm64")):
        name = f"bigtui_{version}_windows_{cpu}.zip"
        archive = dest / name
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        if digest != hashes[name] or "bigtui.exe" not in ZipFile(archive).namelist():
            raise ValueError(f"Unexpected release archive {name}")
        installers += f"""- Architecture: {arch}
  InstallerUrl: {release}/download/{tag}/{name}
  InstallerSha256: {digest.upper()}
"""
    folder = dest / "manifests" / "0" / "0xjrr" / "bigtui" / version
    folder.mkdir(parents=True, exist_ok=True)
    for kind, suffix, fields in [
        ("version", "", "DefaultLocale: en-US\n"),
        ("installer", ".installer", f"""InstallerType: zip
NestedInstallerType: portable
NestedInstallerFiles:
- RelativeFilePath: bigtui.exe
  PortableCommandAlias: bigtui
Installers:
{installers}"""),
        ("defaultLocale", ".locale.en-US", f"""PackageLocale: en-US
Publisher: 0xjrr
PublisherUrl: https://github.com/0xjrr
PublisherSupportUrl: {base}/issues
PackageName: bigtui
PackageUrl: {base}
License: Apache-2.0
LicenseUrl: {base}/blob/{tag}/LICENSE
ShortDescription: Keyboard-first terminal workspace for querying Google BigQuery.
Tags:
- bigquery
- cli
- sql
- tui
ReleaseNotesUrl: {release}/tag/{tag}
"""),
    ]:
        manifest = folder / f"{PACKAGE}{suffix}.yaml"
        manifest.write_text(f"""# yaml-language-server: $schema=https://aka.ms/winget-manifest.{kind}.{SCHEMA}.schema.json

PackageIdentifier: {PACKAGE}
PackageVersion: {version}
{fields}ManifestType: {kind}
ManifestVersion: {SCHEMA}
""", encoding="utf-8")
    print(folder)


def submit(tag, dest):
    version = tag[1:]
    folder = Path("manifests/0/0xjrr/bigtui") / version
    files = sorted((dest / folder).glob("*.yaml"))
    if len(files) != 3:
        raise ValueError("Validate all three generated manifests before submitting")
    fork = "0xjrr/winget-pkgs"
    api = f"repos/{fork}/git"
    branch = f"bigtui-{version}"
    head = gh("api", f"repos/{UPSTREAM}/commits/master")
    title = f"New package: {PACKAGE} version {version}" if tag == "v1.4.0" else f"Update: {PACKAGE} to {version}"
    tree = gh("api", f"{api}/trees", payload={
        "base_tree": head["commit"]["tree"]["sha"],
        "tree": [{"path": str(folder / f.name), "mode": "100644", "type": "blob",
                  "content": f.read_text(encoding="utf-8")} for f in files],
    })
    commit = gh("api", f"{api}/commits", payload={
        "message": title, "tree": tree["sha"], "parents": [head["sha"]],
    })
    gh("api", f"{api}/refs", payload={
        "ref": f"refs/heads/{branch}", "sha": commit["sha"],
    })
    pr = gh("api", f"repos/{UPSTREAM}/pulls", payload={
        "title": title, "head": f"0xjrr:{branch}", "base": "master",
        "body": f"Portable x64 and ARM64 builds of bigtui. Validated with winget validate. "
                f"Checksums verified against https://github.com/{REPO}/releases/tag/{tag}.",
    })
    print(pr["html_url"])


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tag")
    parser.add_argument("--submit", action="store_true")
    args = parser.parse_args()
    if not re.fullmatch(r"v\d+\.\d+\.\d+", args.tag):
        parser.error("Expected a stable tag such as v1.4.0")
    (submit if args.submit else generate)(args.tag, Path("dist/winget"))
