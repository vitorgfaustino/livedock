#!/usr/bin/env python3
"""Promote a LiveDock release manifest without changing artifact bytes.

The script verifies every existing artifact, refuses identity or hash
divergence, records the previous manifest hash, and removes any stale
signature. The owner must sign the resulting manifest offline.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import sys
from datetime import datetime, timezone
from pathlib import Path

from publication import publication_errors

STATES = {
    "development-build": 0,
    "release-candidate": 1,
    "signed-artifact": 2,
    "homologated-artifact": 3,
    "official-release": 4,
}
SIGNATURE_NAME = "release-manifest.json.ed25519.sig"


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def fail(message: str) -> None:
    print(f"ERROR: {message}", file=sys.stderr)
    raise SystemExit(1)


def read_json(path: Path) -> dict:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        fail(f"cannot read {path}: {error}")


def relative_to_root(root: Path, value: str) -> str:
    path = Path(value)
    if not path.is_absolute():
        path = root / path
    try:
        relative = path.resolve().relative_to(root.resolve())
    except ValueError:
        fail(f"artifact is outside the release root: {value}")
    if not path.is_file():
        fail(f"artifact does not exist: {value}")
    return relative.as_posix()


def kind_for(relative: str) -> str:
    name = Path(relative).name
    if name.endswith(".apk"):
        return "android-apk"
    if name.endswith(".metadata.json"):
        return "android-metadata"
    if name == "SBOM.cdx.json":
        return "android-sbom"
    if relative.startswith("homologation/"):
        return "homologation-record"
    return "artifact"


def file_record(root: Path, relative: str) -> dict:
    path = root / relative
    return {
        "name": path.name,
        "path": relative,
        "kind": kind_for(relative),
        "architecture": "noarch",
        "size_bytes": path.stat().st_size,
        "sha256": sha256(path),
        "distribution": not ("debug" in path.name or "unsigned" in path.name),
    }


def ensure_file(root: Path, manifest: dict, relative: str) -> dict:
    record = file_record(root, relative)
    for index, item in enumerate(manifest["files"]):
        if item["path"] == relative:
            manifest["files"][index] = record
            return record
    manifest["files"].append(record)
    manifest["files"].sort(key=lambda item: item["path"])
    return record


def verify_existing(root: Path, manifest: dict) -> None:
    for item in manifest["files"]:
        path = root / item["path"]
        if not path.is_file():
            fail(f"release artifact disappeared: {item['path']}")
        if path.stat().st_size != item["size_bytes"]:
            fail(f"release artifact size changed: {item['path']}")
        if sha256(path) != item["sha256"]:
            fail(f"release artifact hash changed: {item['path']}")


def read_pin(args: argparse.Namespace) -> str:
    if args.cert_pin:
        value = Path(args.cert_pin).read_text(encoding="utf-8")
    else:
        value = (Path(__file__).resolve().parents[2] / "docs/release/android-release-cert.sha256").read_text(encoding="utf-8")
    pin = value.strip().lower()
    if not re.fullmatch(r"[0-9a-f]{64}", pin):
        fail("Android certificate pin is invalid")
    return pin


def check_metadata(manifest: dict, metadata: dict, pin: str, signed_sha: str) -> None:
    if metadata.get("schema") != "livedock.android.release-metadata/v1":
        fail("unsupported Android metadata schema")
    source = metadata.get("source", {})
    if source.get("commit") != manifest["commit"]:
        fail("signed metadata commit does not match the release manifest")
    if source.get("worktree_dirty"):
        fail("signed metadata reports a dirty worktree")
    identity = metadata.get("identity", {})
    android = manifest["android"]
    for key in ("application_id", "version_name", "version_code"):
        if identity.get(key) != android.get(key):
            fail(f"signed metadata {key} differs from the manifest")
    signing = metadata.get("signing", {})
    if signing.get("status") != "signed":
        fail("metadata does not describe a signed APK")
    if signing.get("certificate_sha256") != pin:
        fail("signed APK certificate does not match the official pin")
    if metadata.get("artifact", {}).get("sha256") != signed_sha:
        fail("signed metadata hash does not match the signed APK")


def update_manifest(args: argparse.Namespace, target: str) -> dict:
    root = Path(args.root).resolve()
    path = Path(args.manifest).resolve()
    if path != root / "release-manifest.json":
        fail("manifest must be the release root's release-manifest.json")
    manifest = read_json(path)
    previous_state = manifest.get("state")
    if STATES.get(previous_state, -1) + 1 != STATES[target]:
        fail(f"cannot promote {previous_state} directly to {target}")
    verify_existing(root, manifest)
    previous_hash = sha256(path)
    pin = read_pin(args)
    now = datetime.now(timezone.utc).isoformat()

    if target == "signed-artifact":
        signed_apk = relative_to_root(root, args.signed_apk)
        metadata_rel = relative_to_root(root, args.signed_metadata)
        sbom_rel = relative_to_root(root, args.signed_sbom) if args.signed_sbom else manifest["android"].get("sbom", "")
        if not sbom_rel:
            fail("signed SBOM is required")
        sbom_rel = relative_to_root(root, sbom_rel)
        signed_sha = sha256(root / signed_apk)
        if signed_sha == manifest["android"].get("unsigned_apk_sha256"):
            fail("signed APK is byte-identical to the unsigned artifact")
        metadata = read_json(root / metadata_rel)
        check_metadata(manifest, metadata, pin, signed_sha)
        ensure_file(root, manifest, signed_apk)
        ensure_file(root, manifest, metadata_rel)
        ensure_file(root, manifest, sbom_rel)
        manifest["android"].update(
            {
                "signed": True,
                "homologated": False,
                "certificate_sha256": pin,
                "signed_apk": signed_apk,
                "signed_apk_sha256": signed_sha,
                "metadata": metadata_rel,
                "sbom": sbom_rel,
            }
        )
        manifest["homologation"] = {"status": "pending", "record": None}

    elif target == "homologated-artifact":
        if not args.record:
            fail("--record is required for homologated-artifact")
        record_rel = relative_to_root(root, args.record)
        record = read_json(root / record_rel)
        android = manifest["android"]
        if record.get("schema") != "livedock.android.homologation/v1":
            fail("unsupported homologation record schema")
        if record.get("status") not in {"approved", "approved-with-caveats"}:
            fail("homologation record is not approved")
        if record.get("artifact", {}).get("sha256") != android.get("signed_apk_sha256"):
            fail("homologation record APK hash differs from the signed APK")
        if record.get("signing", {}).get("certificate_sha256") != pin:
            fail("homologation record certificate differs from the official pin")
        identity = record.get("identity", {})
        for key in ("application_id", "version_name", "version_code"):
            if identity.get(key) != android.get(key):
                fail(f"homologation {key} differs from the manifest")
        ensure_file(root, manifest, record_rel)
        manifest["android"]["homologated"] = True
        manifest["homologation"] = {"status": record["status"], "record": record_rel}

    elif target == "official-release":
        if args.confirm != "OFFICIAL":
            fail("official release requires --confirm OFFICIAL")
        prospective = dict(manifest)
        prospective["state"] = "official-release"
        prospective["publication"] = {
            "tag": args.tag,
            "release_url": args.release_url,
            "channel": args.channel,
            "authorized_by": args.authorized_by,
            "authorized_at": args.authorized_at,
        }
        errors = publication_errors(prospective, args.public_repository)
        if errors:
            fail(errors[0])
        manifest["publication"] = prospective["publication"]
    else:
        fail(f"unsupported target state {target}")

    manifest["state"] = target
    manifest.setdefault("history", []).append(
        {
            "state": previous_state,
            "manifest_sha256": previous_hash,
            "at": now,
        }
    )
    path.write_text(json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    signature = root / SIGNATURE_NAME
    if signature.exists():
        signature.unlink()
    write_checksums(root)
    print(f"STATE={target}")
    print(f"MANIFEST={path}")
    print(f"MANIFEST_SHA256={sha256(path)}")
    print("SIGNATURE_REMOVED=yes")
    print("RESIGN_REQUIRED=yes")
    return manifest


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


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--manifest", required=True)
    parser.add_argument("--root", required=True)
    parser.add_argument("--to", required=True, choices=["signed-artifact", "homologated-artifact", "official-release"])
    parser.add_argument("--signed-apk", default="")
    parser.add_argument("--signed-metadata", default="")
    parser.add_argument("--signed-sbom", default="")
    parser.add_argument("--record", default="")
    parser.add_argument("--cert-pin", default="")
    parser.add_argument("--tag", default="")
    parser.add_argument("--release-url", default="")
    parser.add_argument("--public-repository", default="")
    parser.add_argument("--channel", default="alpha-internal", choices=["alpha-internal", "beta", "stable"])
    parser.add_argument("--authorized-by", default="")
    parser.add_argument("--authorized-at", default="")
    parser.add_argument("--confirm", default="")
    args = parser.parse_args()
    update_manifest(args, args.to)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
