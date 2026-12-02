#!/usr/bin/env bash
# Ensure the repository's pinned tools still match ci/tool-versions.env.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
# shellcheck source=/dev/null
source ci/tool-versions.env

fail() { echo "ERROR: $*" >&2; exit 1; }

go_version="$(sed -n 's/^go \([0-9][0-9.]*\)$/\1/p' server/go.mod | head -1)"
[[ "$go_version" == "$GO_LANGUAGE_VERSION" ]] \
  || fail "server/go.mod uses Go language $go_version, expected $GO_LANGUAGE_VERSION"

gradle_url="$(sed -n 's/^distributionUrl=.*gradle-\([0-9.]*\)-bin\.zip$/\1/p' android/gradle/wrapper/gradle-wrapper.properties)"
[[ "$gradle_url" == "$GRADLE_VERSION" ]] \
  || fail "Gradle wrapper uses $gradle_url, expected $GRADLE_VERSION"
gradle_sha="$(sed -n 's/^distributionSha256Sum=//p' android/gradle/wrapper/gradle-wrapper.properties)"
[[ "$gradle_sha" == "$GRADLE_DISTRIBUTION_SHA256" ]] \
  || fail "Gradle wrapper checksum does not match the pinned distribution"

agp="$(sed -n 's/.*com.android.application.*version "\([^"]*\)".*/\1/p' android/build.gradle.kts | head -1)"
kotlin="$(sed -n 's/.*org.jetbrains.kotlin.android.*version "\([^"]*\)".*/\1/p' android/build.gradle.kts | head -1)"
[[ "$agp" == "$AGP_VERSION" ]] || fail "AGP $agp != $AGP_VERSION"
[[ "$kotlin" == "$KOTLIN_VERSION" ]] || fail "Kotlin $kotlin != $KOTLIN_VERSION"
compile_sdk="$(sed -n 's/^[[:space:]]*compileSdk = \([0-9]*\).*/\1/p' android/app/build.gradle.kts | head -1)"
[[ "$compile_sdk" == "$ANDROID_COMPILE_SDK" ]] \
  || fail "compileSdk $compile_sdk != $ANDROID_COMPILE_SDK"

# MediaMTX tarball hashes are duplicated in deploy/package.sh because the
# installer must verify them without reading the CI configuration.
mediamtx_hashes="$(grep -oE '[0-9a-f]{64}' deploy/package.sh | sort -u)"
printf '%s\n' "$mediamtx_hashes" | grep -qx "$MEDIAMTX_AMD64_SHA256" \
  || fail "deploy/package.sh does not contain the pinned MediaMTX AMD64 hash"
printf '%s\n' "$mediamtx_hashes" | grep -qx "$MEDIAMTX_ARM64_SHA256" \
  || fail "deploy/package.sh does not contain the pinned MediaMTX ARM64 hash"

python3 - "$GO_VERSION" "$GO_LANGUAGE_VERSION" "$AGP_VERSION" "$KOTLIN_VERSION" "$GRADLE_VERSION" \
  "$ANDROID_COMPILE_SDK" "$MEDIAMTX_VERSION" "$GITLEAKS_VERSION" \
  "$GOVULNCHECK_VERSION" "$ACTIONLINT_VERSION" "$SHELLCHECK_VERSION" <<'PY'
import json
import re
import sys
from pathlib import Path

(go, go_language, agp, kotlin, gradle, compile_sdk, mediamtx, gitleaks,
 govulncheck, actionlint, shellcheck) = sys.argv[1:]
data = json.loads(Path("ci/critical-dependencies.json").read_text(encoding="utf-8"))
gradle_text = Path("android/app/build.gradle.kts").read_text(encoding="utf-8")
version_name = re.search(r'versionName = "([^"]+)"', gradle_text).group(1)
version_code = int(re.search(r"versionCode = ([0-9]+)", gradle_text).group(1))
errors = []
checks = [
    (data["server"]["go"], go, "server Go toolchain"),
    (data["server"]["go_language"], go_language, "server Go language"),
    (data["android"]["agp"], agp, "AGP"),
    (data["android"]["kotlin"], kotlin, "Kotlin"),
    (data["android"]["gradle"], gradle, "Gradle"),
    (str(data["android"]["compile_sdk"]), compile_sdk, "compileSdk"),
    (data["gateway"]["mediamtx"], mediamtx, "MediaMTX"),
    (data["verification"]["gitleaks"], gitleaks, "Gitleaks"),
    (data["verification"]["govulncheck"], govulncheck, "govulncheck"),
    (data["verification"]["actionlint"], actionlint, "actionlint"),
    (data["verification"]["shellcheck"], shellcheck, "shellcheck"),
    (data["android"]["version_name"], version_name, "Android versionName"),
    (str(data["android"]["version_code"]), str(version_code), "Android versionCode"),
]
for actual, expected, name in checks:
    if str(actual) != str(expected):
        errors.append(f"{name}: critical-dependencies.json={actual} tool-versions={expected}")
if errors:
    print("\n".join(errors), file=sys.stderr)
    raise SystemExit(1)
PY

for workflow in .gitea/workflows/*.yml .github/workflows/*.yml; do
  [[ -f "$workflow" ]] || continue
  if grep -q 'actions/setup-go@' "$workflow"; then
    grep -q "go-version: '$GO_VERSION'" "$workflow" \
      || fail "$workflow does not pin Go $GO_VERSION"
  fi
  if grep -q 'actions/setup-node@' "$workflow"; then
    grep -q "node-version: '$NODE_VERSION'" "$workflow" \
      || fail "$workflow does not pin Node $NODE_VERSION"
  fi
  if grep -q 'actions/setup-python@' "$workflow"; then
    grep -q "python-version: '$PYTHON_VERSION'" "$workflow" \
      || fail "$workflow does not pin Python $PYTHON_VERSION"
  fi
  if grep -q 'actions/setup-java@' "$workflow"; then
    grep -q "java-version: '$JAVA_VERSION'" "$workflow" \
      || fail "$workflow does not pin Java $JAVA_VERSION"
  fi
done

echo "Pinned tool versions match ci/tool-versions.env"
