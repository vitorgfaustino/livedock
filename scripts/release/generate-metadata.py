#!/usr/bin/env python3
"""Generate a CycloneDX 1.5 SBOM and release metadata for one LiveDock APK.

The dependency inventory is parsed from Gradle's
`:app:dependencies --configuration releaseRuntimeClasspath` report, so the SBOM
reflects the resolved runtime graph instead of a hand-maintained list.
"""

import hashlib
import json
import os
import re
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
COORDINATE = re.compile(
    r"^([A-Za-z0-9_.-]+):([A-Za-z0-9_.-]+):([A-Za-z0-9_.+-]+)"
    r"(?:\s*->\s*([A-Za-z0-9_.+-]+))?"
)
TREE_PREFIX = re.compile(r"^[|+\\\-\s]+")


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def git_value(*args: str) -> str:
    try:
        return subprocess.check_output(
            ["git", "-C", str(ROOT), *args], text=True, stderr=subprocess.DEVNULL
        ).strip()
    except (OSError, subprocess.CalledProcessError):
        return "unknown"


def git_dirty() -> bool:
    override = os.environ.get("LIVEDOCK_SOURCE_DIRTY")
    if override in {"0", "1"}:
        return override == "1"
    try:
        return bool(
            subprocess.check_output(
                ["git", "-C", str(ROOT), "status", "--porcelain"],
                text=True,
                stderr=subprocess.DEVNULL,
            ).strip()
        )
    except (OSError, subprocess.CalledProcessError):
        return True


def dependencies(path: Path):
    components = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        if "(c)" in line or "FAILED" in line or "project :" in line:
            continue
        match = COORDINATE.match(TREE_PREFIX.sub("", line))
        if not match:
            continue
        group, name, requested, selected = match.groups()
        version = selected or requested
        components[(group, name)] = version
    return components


def main() -> int:
    if len(sys.argv) != 7:
        print(
            "usage: generate-metadata.py OUTPUT_DIR APK VERSION VERSION_CODE "
            "DEPENDENCIES_FILE CERT_SHA256|UNSIGNED",
            file=sys.stderr,
        )
        return 2

    output_dir = Path(sys.argv[1])
    apk = Path(sys.argv[2])
    version, version_code, dependencies_file, cert_sha256 = sys.argv[3:]
    if not apk.is_file():
        print(f"APK not found: {apk}", file=sys.stderr)
        return 2
    if not Path(dependencies_file).is_file():
        print(f"dependency report not found: {dependencies_file}", file=sys.stderr)
        return 2

    output_dir.mkdir(parents=True, exist_ok=True)
    package = "app.livedock.android"
    apk_hash = sha256(apk)
    artifacts = []

    components = [
        {
            "type": "library",
            "bom-ref": f"{group}:{name}@{component_version}",
            "group": group,
            "name": name,
            "version": component_version,
            "purl": f"pkg:maven/{group}/{name}@{component_version}",
        }
        for (group, name), component_version in sorted(dependencies(Path(dependencies_file)).items())
    ]

    bom = {
        "bomFormat": "CycloneDX",
        "specVersion": "1.5",
        "version": 1,
        "metadata": {
            "timestamp": datetime.fromtimestamp(int(os.environ.get("SOURCE_DATE_EPOCH", "0")) or datetime.now(timezone.utc).timestamp(), timezone.utc).isoformat(),
            "tools": [{"name": "scripts/release/generate-metadata.py"}],
            "component": {
                "type": "application",
                "bom-ref": f"livedock-app@{version}",
                "name": "livedock-app",
                "version": version,
                "hashes": [{"alg": "SHA-256", "content": apk_hash}],
                "properties": [
                    {"name": "livedock:android:applicationId", "value": package},
                    {"name": "livedock:android:versionCode", "value": version_code},
                    {"name": "livedock:android:minSdk", "value": "31"},
                    {"name": "livedock:android:targetSdk", "value": "34"},
                ],
            },
        },
        "components": components,
    }
    sbom_path = output_dir / "SBOM.cdx.json"
    sbom_path.write_text(json.dumps(bom, indent=2) + "\n", encoding="utf-8")
    artifacts.append(sbom_path)

    signing = {
        "status": "unsigned" if cert_sha256 == "UNSIGNED" else "signed",
    }
    if cert_sha256 != "UNSIGNED":
        signing["certificate_sha256"] = cert_sha256

    metadata = {
        "schema": "livedock.android.release-metadata/v1",
        "generated_at": datetime.fromtimestamp(int(os.environ.get("SOURCE_DATE_EPOCH", "0")) or datetime.now(timezone.utc).timestamp(), timezone.utc).isoformat(),
        "artifact": {
            "file": apk.name,
            "size_bytes": apk.stat().st_size,
            "sha256": apk_hash,
        },
        "identity": {
            "application_id": package,
            "version_name": version,
            "version_code": int(version_code),
            "min_sdk": 31,
            "target_sdk": 34,
            "compile_sdk": 35,
        },
        "signing": signing,
        "source": {
            "commit": os.environ.get("LIVEDOCK_SOURCE_COMMIT") or git_value("rev-parse", "HEAD"),
            "branch": os.environ.get("LIVEDOCK_SOURCE_BRANCH") or git_value("rev-parse", "--abbrev-ref", "HEAD"),
            "worktree_dirty": git_dirty(),
        },
    }
    metadata_path = output_dir / f"{apk.stem}.metadata.json"
    metadata_path.write_text(json.dumps(metadata, indent=2) + "\n", encoding="utf-8")
    artifacts.append(metadata_path)

    for path in artifacts:
        print(path)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
