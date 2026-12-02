#!/usr/bin/env python3
"""Local integration tests for the distribution export and boundary gate.

These tests use only temporary repositories, a local bundle and a local clone.
They never create official refs in the source repository and never use a remote.
"""

from __future__ import annotations

import hashlib
import json
import os
import shlex
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
GIT_ENV = {
    "GIT_AUTHOR_NAME": "LiveDock Distribution Test",
    "GIT_AUTHOR_EMAIL": "release@example.invalid",
    "GIT_COMMITTER_NAME": "LiveDock Distribution Test",
    "GIT_COMMITTER_EMAIL": "release@example.invalid",
    "GIT_AUTHOR_DATE": "2026-11-30T00:00:00Z",
    "GIT_COMMITTER_DATE": "2026-11-30T00:00:00Z",
}


def run(args, cwd=None, check=True, env=None):
    command_env = os.environ.copy()
    command_env.update(GIT_ENV)
    if env:
        command_env.update(env)
    result = subprocess.run(args, cwd=cwd, capture_output=True, text=True, env=command_env)
    if check and result.returncode != 0:
        raise AssertionError(f"command failed: {' '.join(map(str, args))}\n{result.stdout}\n{result.stderr}")
    return result


def git(repo, *args, check=True):
    return run(["git", "-C", str(repo), *args], check=check).stdout.strip()


def init_repo(path: Path, source: Path) -> None:
    shutil.copytree(source, path)
    run(["git", "-C", str(path), "init", "-b", "main"])
    git(path, "add", "-A")
    git(path, "commit", "-m", "distribution baseline POC")
    git(path, "tag", "-a", "v0.1.0-beta.1", "-m", "distribution tag POC")


def gate(repo: Path, root: str, gitleaks: str, *, tag="v0.1.0-beta.1", report=None, policy=None, policy_sha=None, source=None, previous=None, manifest=None, version=None, require_state=None, public_repository=None):
    command = [
        sys.executable,
        str(ROOT / "scripts/release/check-distribution-boundary.py"),
        "--repo", str(repo),
        "--expected-root", root,
        "--tag", tag,
        "--gitleaks-command", gitleaks,
    ]
    if report:
        command += ["--export-report", str(report)]
    if policy:
        command += ["--policy", str(policy)]
    if policy_sha:
        command += ["--expected-policy-sha256", policy_sha]
    if source:
        command += ["--source-repo", str(source), "--source-ref", "develop"]
    if previous:
        command += ["--previous-main", previous]
    if manifest:
        command += ["--manifest", str(manifest)]
    if version:
        command += ["--expected-version", version]
    if require_state:
        command += ["--require-state", require_state]
    if public_repository:
        command += ["--public-repository", public_repository]
    return run(command, check=False)


def expect_fail(result, label: str):
    if result.returncode == 0:
        raise AssertionError(f"negative case unexpectedly passed: {label}")
    print(f"NEGATIVE {label}: rejected")


def already_exported(policy: Path) -> bool:
    """Return True when every policy exclusion is absent from this commit.

    The exporter requires a declared exclusion to exist in its source. A tree
    produced by a previous export does not contain them by design, so the
    pipeline test can only run against the private source. Detect that case
    instead of reporting a false regression.
    """
    excluded = [str(item.get("path", "")) for item in json.loads(policy.read_text()).get("excluded_paths", [])]
    if not excluded:
        return False
    for relative in excluded:
        if run(["git", "-C", str(ROOT), "cat-file", "-e", f"HEAD:{relative}"], check=False).returncode == 0:
            return False
    return True


def main() -> int:
    tmp = Path(tempfile.mkdtemp(prefix="livedock-distribution-test-"))
    policy = ROOT / "ci/distribution-policy.json"
    if already_exported(policy):
        print("SKIPPED: already exported distribution tree; run the export pipeline test on the private source")
        print("DISTRIBUTION_PIPELINE_TEST=SKIPPED")
        return 0
    source_sha = git(ROOT, "rev-parse", "HEAD")
    export_a = tmp / "export-a"
    export_b = tmp / "export-b"
    report_a = tmp / "export-a.json"
    report_b = tmp / "export-b.json"
    export_cmd = [
        sys.executable, str(ROOT / "scripts/release/export-distribution.py"),
        "--source-repo", str(ROOT), "--source-sha", source_sha,
        "--policy", str(policy),
    ]
    run(export_cmd + ["--out", str(export_a), "--report", str(report_a), "--ledger-id", "TEST-39D-001"])
    run(export_cmd + ["--out", str(export_b), "--report", str(report_b), "--ledger-id", "TEST-39D-001"])
    a = json.loads(report_a.read_text())
    b = json.loads(report_b.read_text())
    assert a["tree_manifest_sha256"] == b["tree_manifest_sha256"], "export is not deterministic"
    assert a["files"] == b["files"], "file inventory changed between exports"
    print(f"EXPORT deterministic files={a['file_count']} excluded={len(a['excluded'])} transformed={len(a['transformed'])}")

    dist = tmp / "dist"
    init_repo(dist, export_a)
    root = git(dist, "rev-list", "--max-parents=0", "main")
    tip = git(dist, "rev-parse", "main")
    assert git(dist, "rev-list", "--merges", "main") == ""
    print(f"PROMOTION initial root={root[:12]} tip={tip[:12]}")

    fake_out = tmp / "fake-provenance"
    (fake_out / "android").mkdir(parents=True)
    (fake_out / "server").mkdir(parents=True)
    fake = run(
        [str(dist / "scripts/ci/assemble-candidate.sh"), "--version", "0.1.0-alpha.3", "--out", str(fake_out), "--profile", "native"],
        cwd=dist,
        check=False,
        env={
            "GITHUB_EVENT_NAME": "workflow_dispatch",
            "GITHUB_REF": "refs/heads/release/candidates/0.1.0-alpha.3/attempt-99",
            "GITHUB_SHA": git(dist, "rev-parse", "HEAD"),
            "GITHUB_REPOSITORY": "pessoal/livedock",
            "LIVEDOCK_PUBLIC_REPOSITORY": "vitorgfaustino/livedock",
        },
    )
    if fake.returncode == 0 or "does not exist" not in fake.stderr:
        raise AssertionError("simulated build ref was accepted as provenance")
    print("NEGATIVE fake build ref: rejected")

    bad_version = tmp / "bad-version-ref"
    shutil.copytree(dist, bad_version)
    git(bad_version, "branch", "release/candidates/0.1.0-beta.1/attempt-01", "main")
    version_out = tmp / "version-ref-out"
    (version_out / "android").mkdir(parents=True)
    (version_out / "server").mkdir(parents=True)
    mismatch = run(
        [str(bad_version / "scripts/ci/assemble-candidate.sh"), "--version", "0.1.0-alpha.3", "--out", str(version_out), "--profile", "native"],
        cwd=bad_version,
        check=False,
        env={
            "GITHUB_EVENT_NAME": "workflow_dispatch",
            "GITHUB_REF": "refs/heads/release/candidates/0.1.0-beta.1/attempt-01",
            "GITHUB_SHA": git(bad_version, "rev-parse", "HEAD"),
            "GITHUB_REPOSITORY": "pessoal/livedock",
            "LIVEDOCK_PUBLIC_REPOSITORY": "vitorgfaustino/livedock",
        },
    )
    if mismatch.returncode == 0 or "does not match artifact version" not in mismatch.stderr:
        raise AssertionError("candidate ref version mismatch was accepted")
    print("NEGATIVE candidate ref version: rejected")

    gitleaks = os.environ.get("GITLEAKS_BIN", "")
    if gitleaks:
        gitleaks_cmd = f"{shlex.quote(gitleaks)} git . --log-opts='--all --full-history --diff-merges=separate' --redact=100 --no-banner --exit-code 1"
    else:
        gitleaks_cmd = "scripts/ci/check-secrets.sh history"
    policy_sha = hashlib.sha256(policy.read_bytes()).hexdigest()
    source_private = tmp / "source-private"
    source_private.mkdir()
    run(["git", "-C", str(source_private), "init", "-b", "develop"])
    (source_private / "private.txt").write_text("private source\n")
    git(source_private, "add", "private.txt")
    git(source_private, "commit", "-m", "private source fixture")
    result = gate(dist, root, gitleaks_cmd, report=report_a, policy=policy, policy_sha=policy_sha, source=source_private)
    if result.returncode != 0:
        raise AssertionError(result.stdout + result.stderr)
    print("GATE positive accepted")

    # A rejected candidate stays outside the public bundle.
    git(dist, "switch", "-c", "release/candidates/0.1.0-beta.2/attempt-01", "main")
    (dist / "rejected.txt").write_text("rejected candidate\n")
    git(dist, "add", "rejected.txt")
    git(dist, "commit", "-m", "rejected candidate")
    rejected = git(dist, "rev-parse", "HEAD")
    git(dist, "switch", "main")
    bundle = tmp / "publication.bundle"
    git(dist, "bundle", "create", str(bundle), "refs/heads/main", "refs/tags/v0.1.0-beta.1")
    clone = tmp / "publication-clone"
    run(["git", "clone", "--no-hardlinks", "--branch", "main", str(bundle), str(clone)])
    run(["git", "-C", str(clone), "remote", "remove", "origin"])
    assert run(["git", "-C", str(clone), "cat-file", "-e", rejected], check=False).returncode != 0
    print("BUNDLE rejected candidate absent")
    clone_gate = gate(clone, root, gitleaks_cmd, tag="v0.1.0-beta.1")
    if clone_gate.returncode != 0:
        raise AssertionError(clone_gate.stdout + clone_gate.stderr)
    print("BUNDLE clone boundary and Gitleaks accepted")

    # A later attempt can be created without force and fast-forwarded.
    git(dist, "switch", "-c", "release/candidates/0.1.0-beta.2/attempt-02", "main")
    (dist / "beta2.txt").write_text("beta 2\n")
    git(dist, "add", "beta2.txt")
    git(dist, "commit", "-m", "beta 2 candidate")
    candidate = git(dist, "rev-parse", "HEAD")
    git(dist, "switch", "main")
    git(dist, "merge", "--ff-only", "release/candidates/0.1.0-beta.2/attempt-02")
    git(dist, "tag", "-a", "v0.1.0-beta.2", "-m", "beta 2 tag")
    assert git(dist, "rev-parse", "main") == candidate
    git(dist, "tag", "-d", "v0.1.0-beta.1")
    bundle2 = tmp / "publication-beta2.bundle"
    git(dist, "bundle", "create", str(bundle2), "refs/heads/main", "refs/tags/v0.1.0-beta.2")
    publish = tmp / "publish-beta2"
    run(["git", "clone", "--no-hardlinks", "--branch", "main", str(bundle2), str(publish)])
    run(["git", "-C", str(publish), "remote", "remove", "origin"])
    beta2 = gate(publish, root, "true", tag="v0.1.0-beta.2")
    if beta2.returncode != 0:
        raise AssertionError(beta2.stdout + beta2.stderr)
    print("PROMOTION fast-forward accepted")

    official_manifest = {
        "schema": "livedock.release-manifest/v1",
        "product": "LiveDock",
        "version": "0.1.0-beta.2",
        "channel": "beta",
        "state": "official-release",
        "commit": git(publish, "rev-parse", "main"),
        "source": {
            "repository": "vitorgfaustino/livedock",
            "ref": "refs/heads/main",
            "build_ref": "refs/heads/release/candidates/0.1.0-beta.2/attempt-02",
        },
        "publication": {
            "tag": "v0.1.0-beta.2",
            "release_url": "https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.2",
            "channel": "beta",
            "authorized_by": "fixture",
            "authorized_at": "2026-11-30T00:00:00Z",
        },
    }
    official = tmp / "release-manifest-official.json"
    official.write_text(json.dumps(official_manifest, indent=2) + "\n")
    accepted = gate(
        publish, root, "true", tag="v0.1.0-beta.2", manifest=official,
        version="0.1.0-beta.2", require_state="official-release",
        public_repository="vitorgfaustino/livedock",
    )
    if accepted.returncode != 0:
        raise AssertionError(accepted.stdout + accepted.stderr)
    print("GATE official manifest accepted")

    pending = tmp / "release-manifest-homologated.json"
    pending.write_text(json.dumps(dict(official_manifest, state="homologated-artifact"), indent=2) + "\n")
    expect_fail(gate(
        publish, root, "true", tag="v0.1.0-beta.2", manifest=pending,
        version="0.1.0-beta.2", require_state="official-release",
        public_repository="vitorgfaustino/livedock",
    ), "manifest state")

    for label, path, value in (
        ("publication url", ("publication", "release_url"), "https://github.com/example/other/releases/tag/v0.1.0-beta.2"),
        ("publication tag", ("publication", "tag"), "v0.1.0-beta.1"),
        ("publication channel", ("publication", "channel"), "alpha-internal"),
        ("source repository", ("source", "repository"), "example/other"),
    ):
        mutated = json.loads(json.dumps(official_manifest))
        mutated[path[0]][path[1]] = value
        case = tmp / f"release-manifest-{path[1]}.json"
        case.write_text(json.dumps(mutated, indent=2) + "\n")
        expect_fail(gate(
            publish, root, "true", tag="v0.1.0-beta.2", manifest=case,
            version="0.1.0-beta.2", require_state="official-release",
            public_repository="vitorgfaustino/livedock",
        ), label)

    # Reject a second root and an unauthorized merge.
    bad = tmp / "bad-merge"
    shutil.copytree(publish, bad)
    git(bad, "checkout", "--orphan", "intruder")
    (bad / "intruder.txt").write_text("intruder\n")
    git(bad, "add", "intruder.txt")
    git(bad, "commit", "-m", "second root")
    git(bad, "checkout", "main")
    git(bad, "merge", "--allow-unrelated-histories", "--no-edit", "intruder")
    expect_fail(gate(bad, root, "true", tag="v0.1.0-beta.2", policy=policy), "merge/second root")

    source_overlap = tmp / "source-overlap"
    shutil.copytree(publish, source_overlap)
    git(source_overlap, "branch", "develop", "main")
    expect_fail(gate(publish, root, "true", tag="v0.1.0-beta.2", source=source_overlap), "private-source ancestry")

    bad = tmp / "bad-branch"
    shutil.copytree(publish, bad)
    git(bad, "branch", "develop", "main")
    expect_fail(gate(bad, root, "true", tag="v0.1.0-beta.2", policy=policy), "unauthorized branch")

    bad = tmp / "bad-tag"
    shutil.copytree(publish, bad)
    git(bad, "tag", "candidate-v0.1.0-beta.2", "main")
    expect_fail(gate(bad, root, "true", tag="v0.1.0-beta.2", policy=policy), "candidate tag")

    bad = tmp / "bad-tag-target"
    shutil.copytree(publish, bad)
    git(bad, "tag", "-f", "-a", "v0.1.0-beta.2", root, "-m", "wrong target")
    expect_fail(gate(bad, root, "true", tag="v0.1.0-beta.2", policy=policy), "tag target")

    bad = tmp / "bad-policy"
    shutil.copytree(publish, bad)
    policy_path = bad / "ci/distribution-policy.json"
    policy_data = json.loads(policy_path.read_text())
    policy_data.setdefault("notes", []).append("candidate policy tamper")
    policy_path.write_text(json.dumps(policy_data, indent=2) + "\n")
    git(bad, "add", "ci/distribution-policy.json")
    git(bad, "commit", "-m", "tampered policy")
    git(bad, "tag", "-f", "-a", "v0.1.0-beta.2", "main", "-m", "policy tag")
    expect_fail(gate(bad, root, "true", tag="v0.1.0-beta.2", policy=policy_path, policy_sha=policy_sha), "policy tamper")

    beta2_tip = git(publish, "rev-parse", "main")
    bad = tmp / "bad-stale"
    shutil.copytree(publish, bad)
    git(bad, "reset", "--hard", root)
    git(bad, "tag", "-d", "v0.1.0-beta.2")
    git(bad, "tag", "-a", "v0.1.0-beta.1", root, "-m", "stale main tag")
    expect_fail(gate(bad, root, "true", tag="v0.1.0-beta.1", previous=beta2_tip), "stale main candidate")

    bad = tmp / "bad-content"
    shutil.copytree(publish, bad)
    (bad / "README.md").write_text((bad / "README.md").read_text() + "\ntampered\n")
    git(bad, "add", "README.md")
    git(bad, "commit", "-m", "tampered content")
    git(bad, "tag", "-f", "-a", "v0.1.0-beta.2", "main", "-m", "tampered tag")
    expect_fail(gate(bad, root, "true", tag="v0.1.0-beta.2", report=report_a, policy=policy), "artifact/content tamper")

    bad = tmp / "bad-asset"
    shutil.copytree(publish, bad)
    (bad / "docs/assets/illustrations/livedock-hero.webp").write_bytes(b"not an image\n")
    git(bad, "add", "docs/assets/illustrations/livedock-hero.webp")
    git(bad, "commit", "-m", "unauthorized asset")
    git(bad, "tag", "-f", "-a", "v0.1.0-beta.2", "main", "-m", "asset tag")
    expect_fail(gate(bad, root, "true", tag="v0.1.0-beta.2", report=report_a, policy=policy), "unauthorized asset")

    manifest = tmp / "release-manifest.json"
    manifest.write_text(json.dumps({
        "schema": "livedock.release-manifest/v1",
        "product": "LiveDock",
        "state": "official-release",
        "commit": root,
        "source": {"repository": "vitorgfaustino/livedock", "ref": "refs/heads/main", "build_ref": "refs/heads/release/candidates/0.1.0-beta.1/attempt-01"},
    }, indent=2) + "\n")
    expect_fail(gate(publish, root, "true", tag="v0.1.0-beta.2", manifest=manifest), "manifest commit mismatch")
    version_manifest = tmp / "release-manifest-version.json"
    version_manifest.write_text(json.dumps({
        "schema": "livedock.release-manifest/v1",
        "product": "LiveDock",
        "version": "9.9.9",
        "state": "official-release",
        "commit": git(publish, "rev-parse", "main"),
        "source": {"repository": "vitorgfaustino/livedock", "ref": "refs/heads/main", "build_ref": "refs/heads/release/candidates/0.1.0-beta.2/attempt-02"},
    }, indent=2) + "\n")
    expect_fail(gate(publish, root, "true", tag="v0.1.0-beta.2", manifest=version_manifest, version="0.1.0-beta.2"), "version divergence")
    ref_version_manifest = tmp / "release-manifest-ref-version.json"
    ref_version_manifest.write_text(json.dumps({
        "schema": "livedock.release-manifest/v1",
        "product": "LiveDock",
        "version": "0.1.0-alpha.3",
        "state": "official-release",
        "commit": git(publish, "rev-parse", "main"),
        "source": {"repository": "vitorgfaustino/livedock", "ref": "refs/heads/main", "build_ref": "refs/heads/release/candidates/0.1.0-beta.1/attempt-01"},
    }, indent=2) + "\n")
    expect_fail(gate(publish, root, "true", tag="v0.1.0-beta.2", manifest=ref_version_manifest), "candidate ref version divergence")

    previous_ok = gate(publish, root, "true", tag="v0.1.0-beta.2", previous=root)
    if previous_ok.returncode != 0:
        raise AssertionError(previous_ok.stdout + previous_ok.stderr)
    print("GATE previous-main ancestry accepted")

    print("DISTRIBUTION_PIPELINE_TEST=PASS")
    shutil.rmtree(tmp, ignore_errors=True)
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except AssertionError as error:
        print(f"ERROR: {error}", file=sys.stderr)
        raise SystemExit(1)
