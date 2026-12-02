#!/usr/bin/env python3
"""Create a deterministic LiveDock release manifest and SHA256SUMS.

The manifest is unsigned. A later promotion and the owner's offline Ed25519
key add authenticity; SHA-256 alone is never treated as authentication.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path

SCHEMA = "livedock.release-manifest/v1"
EXCLUDED = {"release-manifest.json", "release-manifest.json.ed25519.sig", "SHA256SUMS"}
BUNDLE_ARCH = re.compile(r"livedock-bundle-(amd64|arm64)-.*\.tar\.gz$")


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def classify(relative: str) -> tuple[str, str, bool]:
    path = Path(relative)
    name = path.name
    parts = path.parts
    architecture = "noarch"
    distribution = True
    if parts and parts[0] == "server":
        bundle = BUNDLE_ARCH.search(name)
        if bundle:
            return "native-bundle", bundle.group(1), True
        if name.endswith(".sha256"):
            return "checksum", architecture, False
        for arch in ("amd64", "arm64"):
            if name.startswith(f"livedock-server-linux-{arch}"):
                return "server-binary", arch, True
            if name.startswith(f"livedock-verify-release-linux-{arch}"):
                return "verification-tool", arch, True
            if name.startswith(f"livedock-admin-linux-{arch}"):
                return "administration-tool", arch, True
            if name == f"livedock-watchdog-linux-{arch}":
                return "watchdog-binary", arch, True
            if name == f"NATIVE-{arch}.json":
                return "native-metadata", arch, True
            if name == f"SBOM-{arch}.cdx.json":
                return "sbom", arch, True
        return "server-artifact", architecture, True
    if parts and parts[0] == "android":
        if name.endswith(".apk"):
            if "debug" in name:
                return "android-debug-apk", "noarch", False
            if "unsigned" in name:
                return "android-unsigned-apk", "noarch", False
            return "android-apk", "noarch", True
        if name.endswith(".metadata.json"):
            return "android-metadata", "noarch", True
        if name == "SBOM.cdx.json":
            return "android-sbom", "noarch", True
        if name.endswith(".sha256"):
            return "checksum", "noarch", False
        return "android-artifact", "noarch", True
    if parts and parts[0] == "docker":
        if name.endswith((".oci.tar", ".docker.tar", ".tar")):
            return "container-image-archive", "multi", True
        if name == "docker-images.json":
            return "container-image-metadata", "multi", True
        if name.endswith(".sha256"):
            return "checksum", "multi", False
        return "container-artifact", "multi", True
    if parts and parts[0] == "homologation":
        return "homologation-record", "noarch", True
    if parts and parts[0] == "trust":
        if name.endswith(".pub"):
            return "trust-key", "noarch", True
        return "trust-pin", "noarch", True
    if parts and parts[0] == "build-policy":
        return "build-policy", "noarch", True
    if name.endswith(".cdx.json"):
        return "sbom", "noarch", True
    if name.endswith(".sha256"):
        return "checksum", "noarch", False
    if name.endswith(".json"):
        return "metadata", "noarch", True
    return "artifact", "noarch", True


def scan(root: Path) -> list[dict]:
    files = []
    for path in sorted(root.rglob("*")):
        if not path.is_file() or path.is_symlink():
            continue
        relative = path.relative_to(root).as_posix()
        if relative in EXCLUDED or any(part.startswith(".") for part in path.relative_to(root).parts):
            continue
        if path.name.endswith((".tmp", ".log")):
            continue
        kind, architecture, distribution = classify(relative)
        files.append(
            {
                "name": path.name,
                "path": relative,
                "kind": kind,
                "architecture": architecture,
                "size_bytes": path.stat().st_size,
                "sha256": sha256(path),
                "distribution": distribution,
            }
        )
    return files


def add_file(root: Path, files: list[dict], relative: str) -> dict:
    path = root / relative
    if not path.is_file():
        raise SystemExit(f"missing artifact: {relative}")
    kind, architecture, distribution = classify(relative)
    record = {
        "name": path.name,
        "path": relative,
        "kind": kind,
        "architecture": architecture,
        "size_bytes": path.stat().st_size,
        "sha256": sha256(path),
        "distribution": distribution,
    }
    if not any(item["path"] == relative for item in files):
        files.append(record)
    return record


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", required=True)
    parser.add_argument("--output", default="")
    parser.add_argument("--version", required=True)
    parser.add_argument("--channel", default="alpha-internal", choices=["alpha-internal", "beta", "stable"])
    parser.add_argument("--state", default="release-candidate", choices=["development-build", "release-candidate"])
    parser.add_argument("--commit", required=True)
    parser.add_argument("--ref", required=True)
    parser.add_argument("--build-ref", default="")
    parser.add_argument("--require-build-ref", action="store_true")
    parser.add_argument("--repository", default="your-org/livedock")
    parser.add_argument("--android-metadata", required=True)
    parser.add_argument("--dependencies", default="build-policy/critical-dependencies.json")
    parser.add_argument("--profile", default="auto", choices=["auto", "native", "full"])
    args = parser.parse_args()

    if args.build_ref and not re.fullmatch(
        r"refs/heads/(?:main|release/candidates/[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?/attempt-[0-9]{2,}|develop|agents/.+|feature/.+|fix/.+)",
        args.build_ref,
    ):
        raise SystemExit(f"invalid --build-ref: {args.build_ref}")
    root = Path(args.root).resolve()
    if not root.is_dir():
        raise SystemExit(f"release root not found: {root}")
    if args.require_build_ref:
        if not args.build_ref:
            raise SystemExit("--require-build-ref needs an explicit --build-ref")
        candidate = re.fullmatch(
            r"refs/heads/release/candidates/([0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?)/attempt-[0-9]{2,}",
            args.build_ref,
        )
        if candidate and candidate.group(1) != args.version:
            raise SystemExit("candidate ref version does not match --version")
        current = subprocess.run(["git", "rev-parse", "HEAD"], capture_output=True, text=True)
        if current.returncode != 0 or current.stdout.strip() != args.commit:
            raise SystemExit("candidate commit does not match the checked-out HEAD")
        target = subprocess.run(["git", "rev-parse", "--verify", args.build_ref], capture_output=True, text=True)
        if target.returncode != 0 or target.stdout.strip() != args.commit:
            raise SystemExit("build ref does not resolve to the candidate commit")
    output = Path(args.output).resolve() if args.output else root / "release-manifest.json"
    if (root / (output.name + ".ed25519.sig")).exists():
        raise SystemExit("stale signature exists; remove it before rebuilding the manifest")
    metadata_path = Path(args.android_metadata)
    if not metadata_path.is_absolute():
        metadata_path = root / metadata_path
    if not metadata_path.is_file():
        raise SystemExit(f"Android metadata not found: {metadata_path}")

    files = scan(root)
    has_server = any(item["path"].startswith("server/") for item in files)
    has_android = any(item["path"].startswith("android/") for item in files)
    has_docker = any(item["path"].startswith("docker/") for item in files)
    if not has_server or not has_android:
        raise SystemExit("distribution profile requires both server and android artifacts")
    profile = args.profile
    if profile == "auto":
        profile = "full" if has_docker else "native"
    if profile == "native" and has_docker:
        raise SystemExit("native distribution profile must not contain Docker artifacts")
    if profile == "full" and not has_docker:
        raise SystemExit("full distribution profile requires Docker artifacts")
    distribution = {
        "profile": profile,
        "includes_server": has_server,
        "includes_android": has_android,
        "includes_docker": has_docker,
    }
    dependencies_path = root / args.dependencies
    if not dependencies_path.is_file():
        raise SystemExit(f"dependency inventory not found: {dependencies_path}")
    dependencies = json.loads(dependencies_path.read_text(encoding="utf-8"))

    metadata = json.loads(metadata_path.read_text(encoding="utf-8"))
    identity = metadata.get("identity", {})
    source = metadata.get("source", {})
    signing = metadata.get("signing", {})
    if source.get("commit") != args.commit:
        raise SystemExit("Android metadata commit does not match --commit")
    if source.get("worktree_dirty"):
        raise SystemExit("Android metadata reports a dirty worktree")
    apk_name = metadata.get("artifact", {}).get("file", "")
    apk = next((item for item in files if item["name"] == apk_name and item["path"].startswith("android/")), None)
    if apk is None:
        raise SystemExit(f"Android APK not found in the release set: {apk_name}")
    if apk["sha256"] != metadata.get("artifact", {}).get("sha256"):
        raise SystemExit("Android metadata hash does not match the APK")

    metadata_rel = metadata_path.relative_to(root).as_posix()
    debug_apk = next((item for item in files if item["kind"] == "android-debug-apk"), None)
    sbom = next((item for item in files if item["path"] == "android/SBOM.cdx.json"), None)
    android = {
        "application_id": identity.get("application_id", ""),
        "version_name": identity.get("version_name", ""),
        "version_code": identity.get("version_code", 0),
        "certificate_sha256": signing.get("certificate_sha256"),
        "signed": signing.get("status") == "signed",
        "homologated": False,
        "metadata": add_file(root, files, metadata_rel)["path"],
        "sbom": sbom["path"] if sbom else "",
        "debug_apk": debug_apk["path"] if debug_apk else "",
        "debug_apk_sha256": debug_apk["sha256"] if debug_apk else "",
    }
    if android["signed"]:
        android["signed_apk"] = apk["path"]
        android["signed_apk_sha256"] = apk["sha256"]
    else:
        android["unsigned_apk"] = apk["path"]
        android["unsigned_apk_sha256"] = apk["sha256"]

    manifest = {
        "schema": SCHEMA,
        "product": "LiveDock",
        "version": args.version,
        "channel": args.channel,
        "state": args.state,
        "commit": args.commit,
        "source": {
            "repository": args.repository,
            "ref": args.ref,
            "build_ref": args.build_ref or args.ref,
            "dirty": False,
        },
        "generated_at": datetime.fromtimestamp(int(os.environ.get("SOURCE_DATE_EPOCH", "0")) or datetime.now(timezone.utc).timestamp(), timezone.utc).isoformat(),
        "distribution": distribution,
        "files": sorted(files, key=lambda item: item["path"]),
        "dependencies": dependencies,
        "android": android,
        "homologation": {"status": "not-homologated", "record": None},
        "authentication": {"scheme": "ed25519", "signature_file": output.name + ".ed25519.sig"},
        "history": [],
    }
    output.write_text(json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    write_checksums(root)
    print(f"MANIFEST={output}")
    print(f"FILES={len(files)}")
    print(f"PROFILE={profile}")
    print(f"CHECKSUMS={root / 'SHA256SUMS'}")
    return 0


def write_checksums(root: Path) -> None:
    lines = []
    for path in sorted(root.rglob("*")):
        if not path.is_file() or path.is_symlink():
            continue
        relative = path.relative_to(root).as_posix()
        if relative == "SHA256SUMS" or relative.endswith(".ed25519.sig"):
            continue
        lines.append(f"{sha256(path)}  {relative}")
    (root / "SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="utf-8")


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (KeyError, ValueError) as error:
        print(f"ERROR: {error}", file=sys.stderr)
        raise SystemExit(1)
