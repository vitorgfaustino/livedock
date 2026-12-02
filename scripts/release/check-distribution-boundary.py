#!/usr/bin/env python3
"""Fail-closed distribution boundary checks for LiveDock.

The gate is intended to run on a filtered publication clone, after export and
promotion, before a release manager or an explicit refspec touches the public
destination. It checks refs, ancestry, commit history, policy, export inventory,
tag targeting and secret/privacy markers.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
from pathlib import Path, PurePosixPath

from publication import publication_errors, release_tag

SHA_RE = re.compile(r"^[0-9a-f]{40}$")
OFFICIAL_TAG_RE = re.compile(r"^v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?$")
PRIVATE_MARKERS = re.compile(
    r"-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----|"
    r"\bAKIA[0-9A-Z]{16}\b|"
    r"\bgh[pousr]_[A-Za-z0-9]{20,}\b|"
    r"\bgithub_pat_[A-Za-z0-9_]{20,}\b|"
    r"\bxox[baprs]-[A-Za-z0-9-]{10,}\b",
    re.IGNORECASE,
)
ABSOLUTE_HOME = re.compile(r"/(?:Users|home)/[A-Za-z0-9._-]+/")
FORBIDDEN_SUFFIXES = (".jks", ".keystore", ".p12", ".pfx", ".key", ".apk", ".aab", ".ap_", ".pyc")


def fail(message: str) -> None:
    raise SystemExit(f"ERROR: {message}")


def git(repo: Path, *args: str, check: bool = True) -> subprocess.CompletedProcess:
    result = subprocess.run(["git", "-C", str(repo), *args], capture_output=True, text=True)
    if check and result.returncode != 0:
        fail(result.stderr.strip() or f"git {' '.join(args)} failed")
    return result


def output(repo: Path, *args: str) -> str:
    return git(repo, *args).stdout.strip()


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def git_bytes(repo: Path, *args: str) -> bytes:
    result = subprocess.run(["git", "-C", str(repo), *args], capture_output=True)
    if result.returncode != 0:
        fail(result.stderr.decode("utf-8", "replace").strip() or f"git {' '.join(args)} failed")
    return result.stdout


def sha256_path(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def ref_map(repo: Path) -> dict[str, str]:
    result = {}
    for line in output(repo, "for-each-ref", "--format=%(refname) %(objectname)").splitlines():
        name, oid = line.split()
        result[name] = oid
    return result


def load_policy(repo: Path, policy_path: str) -> dict | None:
    if not policy_path:
        return None
    path = Path(policy_path).resolve()
    if not path.is_file():
        fail(f"policy not found: {policy_path}")
    try:
        policy = json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as error:
        fail(f"invalid policy JSON: {error}")
    if policy.get("schema") != "livedock.distribution-policy/v1":
        fail("unsupported distribution policy schema")
    return policy


def tree_inventory(repo: Path, commit: str) -> dict[str, dict]:
    inventory = {}
    for line in output(repo, "ls-tree", "-r", "-z", commit).split("\0"):
        if not line:
            continue
        meta, path = line.split("\t", 1)
        mode, kind, oid = meta.split()
        if kind != "blob":
            fail(f"unsupported tree object in {path}: {kind}")
        data = git_bytes(repo, "cat-file", "blob", oid)
        inventory[path] = {"mode": mode, "sha256": sha256_bytes(data), "oid": oid}
    return inventory


def check_report(repo: Path, report_path: str, policy: dict | None, policy_sha: str, main_commit: str) -> None:
    if not report_path:
        return
    path = Path(report_path).resolve()
    if not path.is_file():
        fail(f"export report not found: {report_path}")
    try:
        report = json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as error:
        fail(f"invalid export report: {error}")
    if report.get("schema") != "livedock.distribution-export/v1":
        fail("unsupported export report schema")
    expected = {item["path"]: item for item in report.get("files", [])}
    actual = tree_inventory(repo, main_commit)
    if set(expected) != set(actual):
        missing = sorted(set(expected) - set(actual))[:5]
        extra = sorted(set(actual) - set(expected))[:5]
        fail(f"export inventory mismatch; missing={missing} extra={extra}")
    for relative, item in expected.items():
        if actual[relative]["mode"] != item["mode"]:
            fail(f"mode mismatch for {relative}")
        if actual[relative]["sha256"] != item["sha256"]:
            fail(f"hash mismatch for {relative}")
    if policy_sha and report.get("policy_sha256") != policy_sha:
        fail("policy hash mismatch")


def check_tag(repo: Path, tag: str, main: str, allow_refs: set[str]) -> None:
    if not OFFICIAL_TAG_RE.fullmatch(tag):
        fail(f"tag is not an official v-semver tag: {tag}")
    full = f"refs/tags/{tag}"
    if full not in allow_refs:
        fail(f"tag is not in the allowed ref set: {tag}")
    if output(repo, "cat-file", "-t", full) != "tag":
        fail(f"tag is not annotated: {tag}")
    if output(repo, "rev-parse", f"{full}^{{}}") != output(repo, "rev-parse", main):
        fail(f"tag does not point to main: {tag}")


def check_manifest(repo: Path, manifest_path: str, main: str, tags: list[str], public_repository: str, require_state: str, expected_version: str) -> None:
    if not manifest_path:
        return
    path = Path(manifest_path).resolve()
    if not path.is_file():
        fail(f"manifest not found: {manifest_path}")
    try:
        manifest = json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as error:
        fail(f"invalid manifest: {error}")
    if manifest.get("schema") != "livedock.release-manifest/v1":
        fail("unsupported release manifest schema")
    if manifest.get("product") != "LiveDock":
        fail("manifest product is not LiveDock")
    if expected_version and manifest.get("version") != expected_version:
        fail("manifest version does not match the expected distribution version")
    if require_state and manifest.get("state") != require_state:
        fail(f"manifest state is not {require_state}")
    tip = output(repo, "rev-parse", main)
    if manifest.get("commit") != tip:
        fail("manifest commit does not match main")
    source = manifest.get("source", {})
    if public_repository and source.get("repository") != public_repository:
        fail("manifest source.repository does not match the public repository")
    if source.get("ref") != "refs/heads/main":
        fail("manifest source.ref is not refs/heads/main")
    build_ref = source.get("build_ref", "")
    if build_ref and not re.fullmatch(r"refs/heads/(?:main|release/candidates/[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?/attempt-[0-9]{2,})", build_ref):
        fail("manifest source.build_ref is not an authorized distribution ref")
    candidate = re.fullmatch(
        r"refs/heads/release/candidates/([0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?)/attempt-[0-9]{2,}",
        build_ref,
    )
    if candidate and manifest.get("version") != candidate.group(1):
        fail("manifest version does not match the candidate ref version")
    publication_tag = manifest.get("publication", {}).get("tag")
    if require_state == "official-release" and tags and publication_tag not in tags:
        fail("manifest publication.tag is not an authorized tag")
    if require_state == "official-release":
        errors = publication_errors(manifest, public_repository, expected_version)
        if errors:
            fail(errors[0])
        if tags and release_tag(str(manifest.get("version", ""))) not in tags:
            fail("manifest version tag is not in the authorized tag set")


def scan_tree(repo: Path, commit: str, policy: dict | None) -> None:
    names = [line.split("\t", 1)[1] for line in output(repo, "ls-tree", "-r", commit).splitlines()]
    if policy:
        excluded = {item["path"] for item in policy.get("excluded_paths", [])}
        for relative in names:
            if relative in excluded:
                fail(f"excluded path present in history: {relative}")
            if relative.startswith(tuple(policy.get("forbidden_paths", []))):
                fail(f"forbidden path present in history: {relative}")
        for required in policy.get("required_paths", []):
            if required not in names:
                fail(f"required distribution path missing from history: {required}")
    for relative in names:
        if relative.lower().endswith(FORBIDDEN_SUFFIXES):
            fail(f"forbidden artifact suffix in history: {relative}")
    for pattern, message in ((PRIVATE_MARKERS, "private-key or token marker found in distribution history"), (ABSOLUTE_HOME, "absolute personal home path found in distribution history")):
        grep = git(repo, "grep", "-I", "-n", "-P", "-e", pattern.pattern, commit, "--", ".", check=False)
        if grep.returncode not in (0, 1):
            fail(f"history grep failed: {grep.stderr.strip()}")
        if grep.returncode == 0 and grep.stdout.strip():
            fail(message)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--repo", required=True)
    parser.add_argument("--main", default="main")
    parser.add_argument("--expected-root", required=True)
    parser.add_argument("--previous-main", default="")
    parser.add_argument("--source-repo", default="")
    parser.add_argument("--source-ref", default="develop")
    parser.add_argument("--tag", action="append", default=[])
    parser.add_argument("--policy", default="")
    parser.add_argument("--expected-policy-sha256", default="")
    parser.add_argument("--export-report", default="")
    parser.add_argument("--manifest", default="")
    parser.add_argument("--public-repository", default="")
    parser.add_argument("--require-state", default="official-release")
    parser.add_argument("--expected-version", default="")
    parser.add_argument("--gitleaks-command", default="")
    parser.add_argument("--report", default="")
    args = parser.parse_args()

    repo = Path(args.repo).resolve()
    if not SHA_RE.fullmatch(args.expected_root):
        fail("--expected-root must be a full commit SHA")
    if git(repo, "rev-parse", "--is-inside-work-tree", check=False).returncode != 0:
        fail("repo is not a Git worktree")
    if output(repo, "status", "--porcelain", "--untracked-files=all"):
        fail("working tree is not clean")

    policy = load_policy(repo, args.policy) if args.policy else None
    policy_sha = sha256_path(Path(args.policy).resolve()) if args.policy else ""
    if args.expected_policy_sha256:
        if not args.policy:
            fail("--expected-policy-sha256 requires --policy")
        if policy_sha != args.expected_policy_sha256.lower():
            fail("policy hash does not match the trusted pin")
    refs = ref_map(repo)
    allowed = {f"refs/heads/{args.main}"} | {f"refs/tags/{tag}" for tag in args.tag}
    if set(refs) != allowed:
        fail(f"unexpected refs: {sorted(set(refs) - allowed)}; missing: {sorted(allowed - set(refs))}")
    main_ref = f"refs/heads/{args.main}"
    if main_ref not in refs:
        fail("main ref is missing")
    tip = output(repo, "rev-parse", main_ref)
    roots = output(repo, "rev-list", "--max-parents=0", main_ref).splitlines()
    if roots != [args.expected_root]:
        fail("main does not have exactly the pinned distribution root")
    if output(repo, "rev-list", "--merges", main_ref):
        fail("main contains merge commits")
    if args.previous_main:
        if git(repo, "merge-base", "--is-ancestor", args.previous_main, main_ref, check=False).returncode != 0:
            fail("main does not descend from the previous official main")
    for tag in args.tag:
        check_tag(repo, tag, main_ref, set(refs))

    if args.source_repo:
        source_repo = Path(args.source_repo).resolve()
        if git(source_repo, "rev-parse", "--is-inside-work-tree", check=False).returncode != 0:
            fail("source repo is not a Git worktree")
        source = set(output(source_repo, "rev-list", args.source_ref).splitlines())
        main_commits = set(output(repo, "rev-list", main_ref).splitlines())
        if source & main_commits:
            fail("distribution history intersects private source history")
        if args.expected_root in source:
            fail("distribution root is reachable from private source history")

    for commit in output(repo, "rev-list", "--reverse", main_ref).splitlines():
        scan_tree(repo, commit, policy)

    if args.export_report:
        check_report(repo, args.export_report, policy, policy_sha, tip)
    check_manifest(repo, args.manifest, main_ref, args.tag, args.public_repository, args.require_state, args.expected_version)

    unreachable = output(repo, "fsck", "--full", "--unreachable", "--no-reflogs")
    if unreachable:
        fail("repository contains unreachable objects")
    git(repo, "fsck", "--full", "--strict")

    if not args.gitleaks_command:
        fail("--gitleaks-command is required; the gate must not skip secret scanning")
    result = subprocess.run(args.gitleaks_command, cwd=repo, shell=True, capture_output=True, text=True)
    if result.returncode != 0:
        fail("Gitleaks history scan failed")

    report = {
        "schema": "livedock.distribution-boundary/v1",
        "status": "pass",
        "main": tip,
        "root": args.expected_root,
        "refs": sorted(refs),
        "commits": len(output(repo, "rev-list", main_ref).splitlines()),
        "tags": args.tag,
        "source_ref": args.source_ref,
        "policy_sha256": policy_sha,
        "checks": ["refs", "root", "merge", "ancestry", "history", "policy", "tag", "provenance"],
    }
    if args.report:
        path = Path(args.report).resolve()
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
        os.chmod(path, 0o600)
    print("DISTRIBUTION_BOUNDARY=PASS")
    print(f"MAIN={tip}")
    print(f"ROOT={args.expected_root}")
    print(f"REFS={','.join(sorted(refs))}")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (KeyError, TypeError, ValueError) as error:
        print(f"ERROR: {error}", file=sys.stderr)
        raise SystemExit(1)
