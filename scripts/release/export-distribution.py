#!/usr/bin/env python3
"""Export a deterministic, reviewed LiveDock distribution tree.

The exporter reads a commit object directly through git archive. It never copies
the worktree, .git directory, ignored files, remotes, reflogs or local artifacts.
The policy is applied to the extracted tree and the result is validated before
an external release commit is created.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import shutil
import stat
import subprocess
import sys
import tarfile
import tempfile
import urllib.parse
from pathlib import Path, PurePosixPath

SCHEMA = "livedock.distribution-export/v1"
POLICY_SCHEMA = "livedock.distribution-policy/v1"
SHA_RE = re.compile(r"^[0-9a-f]{40}$")
LINK_RE = re.compile(r"!?\[[^\]]*\]\(([^)]+)\)")


def fail(message: str) -> None:
    raise SystemExit(f"ERROR: {message}")


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_path(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def git(repo: Path, *args: str) -> str:
    result = subprocess.run(
        ["git", "-C", str(repo), *args],
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        fail(result.stderr.strip() or f"git {' '.join(args)} failed")
    return result.stdout.strip()


def load_policy(path: Path) -> dict:
    if not path.is_file():
        fail(f"policy not found: {path}")
    try:
        policy = json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as error:
        fail(f"invalid policy JSON: {error}")
    if policy.get("schema") != POLICY_SCHEMA:
        fail(f"unsupported policy schema: {policy.get('schema')}")
    if not re.fullmatch(r"[0-9A-Za-z._-]+", str(policy.get("version", ""))):
        fail("policy version is missing or invalid")
    return policy


def safe_extract(archive: Path, destination: Path) -> None:
    with tarfile.open(archive, "r:") as handle:
        members = handle.getmembers()
        seen = set()
        folded = set()
        for member in members:
            name = PurePosixPath(member.name)
            if name.is_absolute() or ".." in name.parts:
                fail(f"unsafe archive path: {member.name}")
            if member.issym() or member.islnk():
                fail(f"symlinks are not allowed in distribution exports: {member.name}")
            if not (member.isfile() or member.isdir()):
                fail(f"unsupported archive member: {member.name}")
            normalized = name.as_posix()
            if normalized.startswith(".git/") or normalized == ".git":
                fail(f"Git metadata path is not allowed: {member.name}")
            if any(ord(char) < 32 for char in normalized):
                fail(f"control character in archive path: {member.name!r}")
            if normalized in seen:
                fail(f"duplicate archive path: {member.name}")
            if normalized.casefold() in folded:
                fail(f"case-colliding archive path: {member.name}")
            seen.add(normalized)
            folded.add(normalized.casefold())
        handle.extractall(destination)


def normalize_lines(text: str) -> str:
    return text.replace("\r\n", "\n").replace("\r", "\n")


def apply_image_omissions(root: Path, rules: list[dict]) -> list[dict]:
    transformed = []
    for rule in rules:
        relative = str(rule.get("path", ""))
        path = root / relative
        if not path.is_file():
            fail(f"image omission target not found: {relative}")
        images = [str(item) for item in rule.get("images", [])]
        if not images:
            fail(f"image omission rule has no images: {relative}")
        replacement = str(rule.get("replacement", ""))
        remove_markdown = bool(rule.get("remove_markdown_images", False))
        original = normalize_lines(path.read_text(encoding="utf-8"))
        output = []
        changed = 0
        for line in original.splitlines():
            if any(image in line for image in images) and ("![" in line or "<img " in line):
                changed += 1
                if "<img " in line and replacement:
                    output.append(replacement)
                elif not remove_markdown:
                    fail(f"image line in {relative} has no replacement: {line.strip()[:80]}")
                continue
            output.append(line)
        text = "\n".join(output)
        if original.endswith("\n"):
            text += "\n"
        if changed == 0:
            fail(f"image omission rule did not match any line in {relative}")
        path.write_text(text, encoding="utf-8")
        transformed.append({"path": relative, "operation": "omit_images", "lines": changed})
    return transformed


def apply_notices(root: Path, notices: list[dict]) -> list[dict]:
    transformed = []
    for notice in notices:
        relative = str(notice.get("path", ""))
        text = str(notice.get("text", "")).strip()
        path = root / relative
        if not path.is_file() or not text:
            fail(f"invalid notice target: {relative}")
        original = normalize_lines(path.read_text(encoding="utf-8"))
        if text in original:
            fail(f"notice already present in {relative}")
        lines = original.splitlines()
        insert_at = 1 if lines and lines[0].startswith("# ") else 0
        lines[insert_at:insert_at] = ["", text, ""]
        path.write_text("\n".join(lines) + "\n", encoding="utf-8")
        transformed.append({"path": relative, "operation": "insert_notice", "lines": 3})
    return transformed


def validate_no_excluded_embeds(root: Path, policy: dict) -> None:
    images = [Path(item["path"]).name for item in policy.get("excluded_paths", []) if item["path"].endswith(".webp")]
    if not images:
        return
    for path in sorted(root.rglob("*.md")):
        text = path.read_text(encoding="utf-8", errors="replace")
        for line in text.splitlines():
            if any(image in line for image in images) and ("![" in line or "<img " in line):
                fail(f"excluded image embed remains in {path.relative_to(root).as_posix()}")


def check_links(root: Path) -> dict:
    broken = []
    checked = 0
    for path in sorted(root.rglob("*.md")):
        text = path.read_text(encoding="utf-8", errors="replace")
        for match in LINK_RE.finditer(text):
            target = match.group(1).strip().split()[0].strip("<>")
            if not target or target.startswith(("#", "http://", "https://", "mailto:", "tel:", "data:")):
                continue
            target = urllib.parse.unquote(target.split("#", 1)[0].split("?", 1)[0])
            if not target:
                continue
            checked += 1
            destination = (path.parent / target).resolve()
            try:
                destination.relative_to(root.resolve())
            except ValueError:
                broken.append({"path": path.relative_to(root).as_posix(), "target": target, "reason": "outside export"})
                continue
            if not destination.exists():
                broken.append({"path": path.relative_to(root).as_posix(), "target": target, "reason": "missing"})
    return {"checked": checked, "broken": broken}


def validate_policy_paths(root: Path, policy: dict) -> None:
    for relative in policy.get("required_paths", []):
        if not (root / relative).is_file():
            fail(f"required path missing: {relative}")
    for relative in policy.get("required_licenses", []):
        if not (root / relative).is_file():
            fail(f"required licence or notice missing: {relative}")
    for relative in policy.get("forbidden_paths", []):
        clean = relative.rstrip("/")
        if (root / clean).exists():
            fail(f"forbidden path present: {relative}")
    forbidden_names = set(policy.get("forbidden_filenames", []))
    for path in sorted(root.rglob("*")):
        if path.is_file() and path.name in forbidden_names:
            fail(f"forbidden file present: {path.relative_to(root).as_posix()}")
    suffixes = tuple(str(item).lower() for item in policy.get("forbidden_suffixes", []))
    for path in sorted(root.rglob("*")):
        if path.is_symlink():
            fail(f"symlink present: {path.relative_to(root).as_posix()}")
        if path.is_file() and suffixes and path.name.lower().endswith(suffixes):
            fail(f"forbidden file suffix: {path.relative_to(root).as_posix()}")


def validate_source_objects(source_repo: Path, source_sha: str) -> None:
    tree = git(source_repo, "ls-tree", "-r", "-z", source_sha)
    for entry in tree.split("\0"):
        if not entry:
            continue
        meta, path = entry.split("\t", 1)
        mode, kind, _ = meta.split()
        if mode == "160000" or kind == "commit":
            fail(f"submodules are not supported in distribution exports: {path}")
    attributes = subprocess.run(
        ["git", "-C", str(source_repo), "show", f"{source_sha}:.gitattributes"],
        capture_output=True,
        text=True,
    )
    if attributes.returncode == 0:
        if "filter=lfs" in attributes.stdout or "diff=lfs" in attributes.stdout:
            fail("Git LFS attributes are not supported in distribution exports")


def validate_no_lfs_pointers(root: Path) -> None:
    marker = b"version https://git-lfs.github.com/spec/v1"
    for path in sorted(root.rglob("*")):
        if not path.is_file() or path.is_symlink():
            continue
        with path.open("rb") as handle:
            head = handle.read(len(marker))
        if head == marker:
            fail(f"Git LFS pointer present in export: {path.relative_to(root).as_posix()}")


def git_inventory(root: Path) -> list[dict]:
    """Hash files as Git will store them, including eol/text attributes."""
    files = []
    with tempfile.TemporaryDirectory(prefix="livedock-index-") as tmp:
        git_dir = Path(tmp) / "index.git"
        env = os.environ.copy()
        env["GIT_DIR"] = str(git_dir)
        env["GIT_WORK_TREE"] = str(root)
        init = subprocess.run(["git", "init", "--bare", str(git_dir)], capture_output=True, text=True)
        if init.returncode != 0:
            fail(init.stderr.strip() or "temporary Git index initialization failed")
        add = subprocess.run(["git", "add", "-f", "-A"], env=env, capture_output=True, text=True)
        if add.returncode != 0:
            fail(add.stderr.strip() or "temporary Git index add failed")
        tree = subprocess.run(["git", "write-tree"], env=env, capture_output=True, text=True)
        if tree.returncode != 0:
            fail(tree.stderr.strip() or "temporary Git tree write failed")
        tree_oid = tree.stdout.strip()
        listing = subprocess.run(["git", "ls-tree", "-r", "-z", tree_oid], env=env, capture_output=True)
        if listing.returncode != 0:
            fail("temporary Git tree listing failed")
        for entry in listing.stdout.split(b"\0"):
            if not entry:
                continue
            meta, raw_path = entry.split(b"\t", 1)
            mode, kind, oid = meta.decode().split()
            if kind != "blob":
                fail(f"unsupported exported object: {raw_path.decode()}")
            relative = raw_path.decode("utf-8", "replace")
            blob = subprocess.run(["git", "cat-file", "blob", oid], env=env, capture_output=True)
            if blob.returncode != 0:
                fail(f"cannot read exported blob: {relative}")
            files.append(
                {
                    "path": relative,
                    "mode": mode,
                    "size_bytes": len(blob.stdout),
                    "sha256": sha256_bytes(blob.stdout),
                }
            )
    return sorted(files, key=lambda item: item["path"])


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--source-repo", default=".")
    parser.add_argument("--source-sha", required=True)
    parser.add_argument("--source-ref", default="")
    parser.add_argument("--policy", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--report", required=True)
    parser.add_argument("--ledger-id", default="")
    parser.add_argument("--skip-link-check", action="store_true")
    args = parser.parse_args()

    if not SHA_RE.fullmatch(args.source_sha):
        fail("--source-sha must be a full 40-character lowercase commit SHA")
    source_repo = Path(args.source_repo).resolve()
    policy_path = Path(args.policy).resolve()
    out = Path(args.out).resolve()
    report = Path(args.report).resolve()
    if report == out or out in report.parents:
        fail("--report must be outside the exported tree")
    if out == source_repo or source_repo in out.parents:
        fail("--out must be outside the source repository")
    if out.exists() and any(out.iterdir()):
        fail(f"output directory is not empty: {out}")
    policy = load_policy(policy_path)
    git(source_repo, "cat-file", "-e", f"{args.source_sha}^{{commit}}")
    source_tree = git(source_repo, "rev-parse", f"{args.source_sha}^{{tree}}")
    if args.source_ref:
        reachable = subprocess.run(
            ["git", "-C", str(source_repo), "merge-base", "--is-ancestor", args.source_sha, args.source_ref],
            capture_output=True,
        )
        if reachable.returncode != 0:
            fail(f"source SHA is not reachable from --source-ref {args.source_ref}")
    validate_source_objects(source_repo, args.source_sha)
    out.mkdir(parents=True, exist_ok=True)

    with tempfile.TemporaryDirectory(prefix="livedock-export-") as tmp:
        archive = Path(tmp) / "source.tar"
        archived = subprocess.run(
            ["git", "-C", str(source_repo), "archive", "--format=tar", args.source_sha],
            capture_output=True,
        )
        if archived.returncode != 0:
            fail(archived.stderr.decode("utf-8", "replace").strip() or "git archive failed")
        archive.write_bytes(archived.stdout)
        safe_extract(archive, out)

    validate_no_lfs_pointers(out)
    excluded = []
    for item in policy.get("excluded_paths", []):
        relative = str(item.get("path", ""))
        path = out / relative
        if not path.is_file():
            fail(f"excluded path not found: {relative}")
        path.unlink()
        excluded.append({"path": relative, "reason": str(item.get("reason", ""))})

    transformed = []
    transformed.extend(apply_image_omissions(out, policy.get("image_omissions", [])))
    transformed.extend(apply_notices(out, policy.get("notices", [])))
    validate_no_excluded_embeds(out, policy)
    validate_policy_paths(out, policy)
    links = {"checked": 0, "broken": []}
    if not args.skip_link_check:
        links = check_links(out)
        if links["broken"]:
            fail("broken relative Markdown links: " + ", ".join(item["path"] for item in links["broken"][:5]))

    files = git_inventory(out)
    inventory_hash = sha256_bytes(
        json.dumps(files, sort_keys=True, separators=(",", ":")).encode("utf-8")
    )
    result = {
        "schema": SCHEMA,
        "policy_version": policy["version"],
        "policy_sha256": sha256_path(policy_path),
        "source_commit": args.source_sha,
        "source_tree": source_tree,
        "source_ref": args.source_ref,
        "ledger_id": args.ledger_id,
        "excluded": sorted(excluded, key=lambda item: item["path"]),
        "transformed": sorted(transformed, key=lambda item: item["path"]),
        "files": files,
        "file_count": len(files),
        "tree_manifest_sha256": inventory_hash,
        "links": links,
        "notes": policy.get("notes", []),
    }
    report.parent.mkdir(parents=True, exist_ok=True)
    report.write_text(json.dumps(result, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    os.chmod(report, 0o600)
    print(f"EXPORT_DIR={out}")
    print(f"REPORT={report}")
    print(f"FILES={len(files)}")
    print(f"EXCLUDED={len(excluded)}")
    print(f"TRANSFORMED={len(transformed)}")
    print(f"TREE_MANIFEST_SHA256={inventory_hash}")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (KeyError, TypeError, ValueError) as error:
        print(f"ERROR: {error}", file=sys.stderr)
        raise SystemExit(1)
