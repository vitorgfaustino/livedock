"""Create local-only test promotion inputs from pre-built native outputs.

The APK and homologation record are synthetic. Use only a disposable Server
signing key, and never distribute any artifact made with this helper.
"""

import argparse
import hashlib
import json
import shutil
import subprocess
from pathlib import Path


def write_json(path, value):
    path.write_text(json.dumps(value, sort_keys=True) + "\n", encoding="utf-8")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("build", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    scripts = Path(__file__).resolve().parent
    source = args.build.resolve()
    root = args.output.resolve()
    policy = json.loads((source / "server" / "NATIVE-amd64.json").read_text(encoding="utf-8"))
    version, commit = policy["version"], policy["commit"]
    root.mkdir(mode=0o700)
    for name in ("server", "build-policy"):
        shutil.copytree(source / name, root / name)
    android = root / "android"
    android.mkdir()
    unsigned = android / "test-release-unsigned.apk"
    signed = android / "test-release.apk"
    unsigned.write_bytes(b"synthetic unsigned APK metadata fixture; never install\n")
    signed.write_bytes(b"synthetic signed APK metadata fixture; never install\n")
    cert = hashlib.sha256(b"non-production Android fixture certificate").hexdigest()
    pin = root / "test-certificate.sha256"
    pin.write_text(cert + "\n", encoding="utf-8")
    identity = {
        "application_id": "app.livedock.android",
        "version_name": version,
        "version_code": 3,
    }
    for file, status in ((unsigned, "unsigned"), (signed, "signed")):
        item = {"file": file.name, "size_bytes": file.stat().st_size, "sha256": hashlib.sha256(file.read_bytes()).hexdigest()}
        write_json(file.with_suffix(".metadata.json"), {
            "schema": "livedock.android.release-metadata/v1",
            "artifact": item,
            "identity": identity,
            "signing": {"status": status, "certificate_sha256": cert},
            "source": {"commit": commit, "worktree_dirty": False},
        })
    write_json(android / "SBOM.cdx.json", {"bomFormat": "CycloneDX", "specVersion": "1.5", "version": 1})
    (root / "homologation").mkdir()
    record = root / "homologation" / "synthetic.json"
    write_json(record, {
        "schema": "livedock.android.homologation/v1",
        "status": "approved-with-caveats",
        "artifact": item,
        "identity": identity,
        "signing": {"certificate_sha256": cert},
        "notes": "Synthetic native lifecycle test only. No Android homologation or release approval.",
    })
    manifest = root / "release-manifest.json"
    def run(script, *options):
        subprocess.run(["python3", scripts / script, *options], check=True)
    run(
        "create-manifest.py", "--root", root, "--version", version, "--commit", commit,
        "--ref", "refs/heads/agents/native-lifecycle-fixture",
        "--android-metadata", unsigned.with_suffix(".metadata.json").relative_to(root),
    )
    run(
        "promote-release.py", "--root", root, "--manifest", manifest, "--to", "signed-artifact",
        "--signed-apk", signed.relative_to(root), "--signed-metadata", signed.with_suffix(".metadata.json").relative_to(root),
        "--signed-sbom", "android/SBOM.cdx.json", "--cert-pin", pin,
    )
    run("promote-release.py", "--root", root, "--manifest", manifest, "--to", "homologated-artifact",
        "--record", record.relative_to(root), "--cert-pin", pin)


if __name__ == "__main__":
    main()
