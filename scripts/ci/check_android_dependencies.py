#!/usr/bin/env python3
"""Check that Android dependencies and release signing policy stay pinned."""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
GRADLE = ROOT / "android/app/build.gradle.kts"
ROOT_GRADLE = ROOT / "android/build.gradle.kts"
ALLOWLIST = ROOT / "ci/android-dependencies.txt"
COORDINATE = re.compile(r'(?:implementation|testImplementation|androidTestImplementation)\("([^"]+)"\)')


def main() -> int:
    actual = set(COORDINATE.findall(GRADLE.read_text(encoding="utf-8")))
    expected = {
        line.strip()
        for line in ALLOWLIST.read_text(encoding="utf-8").splitlines()
        if line.strip() and not line.strip().startswith("#")
    }
    errors = []
    for coordinate in sorted(actual - expected):
        errors.append(f"undeclared dependency: {coordinate}")
    for coordinate in sorted(expected - actual):
        errors.append(f"allowlisted dependency is not declared: {coordinate}")
    if len(actual) != len(set(actual)):
        errors.append("duplicate dependency declaration")

    text = GRADLE.read_text(encoding="utf-8")
    if "signingConfig = null" not in text:
        errors.append("release build must set signingConfig = null")
    if re.search(r"signingConfigs\.getByName\(\"debug\"\)", text):
        errors.append("Android build still references the debug signing config")
    if 'applicationIdSuffix = ".debug"' not in text:
        errors.append("debug build must keep its separate applicationId suffix")

    root_text = ROOT_GRADLE.read_text(encoding="utf-8")
    if "maven {" in root_text or "mavenCentral" in root_text:
        errors.append("unexpected custom Maven repository in the Android root build")

    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    print(f"Android dependencies pinned: {len(actual)} coordinates")
    print("Android release signing policy: unsigned, no debug fallback")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
