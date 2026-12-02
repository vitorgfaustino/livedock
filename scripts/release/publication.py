#!/usr/bin/env python3
"""Canonical publication metadata rules for LiveDock releases.

`promote-release.py` and `check-distribution-boundary.py` use these rules so an
official release promoted by the pipeline is the same release the native
installer accepts. The Go installer implements the same checks in
`server/internal/releaseauth/bootstrap.go`; the promotion, distribution and
native fixtures cover each side.

Experimental candidates stop at `homologated-artifact`. Only stable X.Y.Z and
numbered X.Y.Z-beta.N versions can reach `official-release`.
"""

from __future__ import annotations

import re
from datetime import datetime

OFFICIAL_VERSION = re.compile(
    r"^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-beta\.[1-9][0-9]*)?$"
)
RFC3339 = re.compile(
    r"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}"
    r"(?:\.[0-9]+)?(?:Z|[+-][0-9]{2}:[0-9]{2})$"
)
COMMIT = re.compile(r"^[0-9a-f]{40}$")
CANDIDATE_ATTEMPT = re.compile(r"[0-9]{2,}")
PUBLIC_REPOSITORY = re.compile(r"^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")


def rfc3339(value: str) -> bool:
    if not RFC3339.fullmatch(value or ""):
        return False
    try:
        datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError:
        return False
    return True


def is_official_version(version: str) -> bool:
    return len(version) <= 64 and bool(OFFICIAL_VERSION.fullmatch(version))


def channel_for(version: str) -> str:
    return "beta" if "-beta." in version else "stable"


def release_tag(version: str) -> str:
    return "v" + version


def release_url(public_repository: str, version: str) -> str:
    return f"https://github.com/{public_repository}/releases/tag/{release_tag(version)}"


def authorized_build_ref(ref: str, version: str) -> bool:
    if ref in ("", "refs/heads/main"):
        return True
    prefix = f"refs/heads/release/candidates/{version}/attempt-"
    if not ref.startswith(prefix):
        return False
    return bool(CANDIDATE_ATTEMPT.fullmatch(ref[len(prefix):]))


def publication_errors(manifest: dict, public_repository: str, expected_version: str = "") -> list[str]:
    errors: list[str] = []
    version = str(manifest.get("version", ""))
    source = manifest.get("source") or {}
    publication = manifest.get("publication") or {}
    if manifest.get("state") != "official-release":
        errors.append("manifest is not an official release")
    if not PUBLIC_REPOSITORY.fullmatch(public_repository or ""):
        errors.append("authorized public repository is missing or invalid")
    if not is_official_version(version):
        errors.append("official release version must be X.Y.Z or X.Y.Z-beta.N")
    if expected_version and version != expected_version:
        errors.append("manifest version does not match the expected distribution version")
    channel = channel_for(version)
    if manifest.get("channel") != channel:
        errors.append("official release channel must match the version channel")
    if not COMMIT.fullmatch(str(manifest.get("commit", ""))):
        errors.append("manifest commit is not a full commit SHA")
    if public_repository and source.get("repository") != public_repository:
        errors.append("manifest source.repository does not match the authorized public repository")
    if source.get("ref") != "refs/heads/main":
        errors.append("manifest source.ref is not refs/heads/main")
    if not authorized_build_ref(str(source.get("build_ref", "")), version):
        errors.append("manifest source.build_ref is not authorized for this version")
    if publication.get("channel") != channel:
        errors.append("publication channel does not match the version channel")
    if publication.get("tag") != release_tag(version):
        errors.append("publication tag does not match the release version")
    if public_repository and publication.get("release_url") != release_url(public_repository, version):
        errors.append("publication release URL does not match the authorized repository and tag")
    if not str(publication.get("authorized_by", "")).strip():
        errors.append("publication authorization owner is missing")
    if not rfc3339(str(publication.get("authorized_at", ""))):
        errors.append("publication authorization time is not RFC 3339")
    return errors
