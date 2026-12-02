#!/usr/bin/env bash
# Sign a candidate APK on the maintainer station and upload the signed artifact
# set to a self-hosted Git service homologation release.
#
# This script never stores a token. It reads the token from
# GITEA_TOKEN_FILE, GITEA_TOKEN or an interactive prompt. The Android Keystore
# and its passwords remain on the Mac and are requested by apksigner.
#
# Usage:
#   scripts/release/sign-and-upload.sh --candidate-dir DIR [options]
#   scripts/release/sign-and-upload.sh --run-id ID [options]
#
# First run signs and uploads; --resume-signed retries the upload after a
# successful local signing/promotion. --skip-upload is for disposable tests.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

die() { echo "ERROR: $*" >&2; exit 1; }
hash_file() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | awk '{print $1}'; else shasum -a 256 "$1" | awk '{print $1}'; fi
}

CANDIDATE_DIR=""
CANDIDATE_ARCHIVE=""
RUN_ID=""
ARTIFACT_NAME=""
VERSION=""
CHANNEL="alpha-internal"
GITEA_URL="${GITEA_URL:-https://gitea.example.com}"
GITEA_REPO="${GITEA_REPO:-your-org/livedock}"
TAG=""
EXPECTED_COMMIT=""
EXPECTED_VERSION_CODE=""
RESUME_SIGNED=0
SKIP_UPLOAD=0
KEEP_WORK=0
while [[ $# -gt 0 ]]; do
  case "$1" in
    --candidate-dir) CANDIDATE_DIR="$2"; shift 2 ;;
    --candidate-archive) CANDIDATE_ARCHIVE="$2"; shift 2 ;;
    --run-id) RUN_ID="$2"; shift 2 ;;
    --artifact-name) ARTIFACT_NAME="$2"; shift 2 ;;
    --version) VERSION="$2"; shift 2 ;;
    --channel) CHANNEL="$2"; shift 2 ;;
    --gitea-url) GITEA_URL="$2"; shift 2 ;;
    --repo) GITEA_REPO="$2"; shift 2 ;;
    --tag) TAG="$2"; shift 2 ;;
    --expected-commit) EXPECTED_COMMIT="$2"; shift 2 ;;
    --version-code) EXPECTED_VERSION_CODE="$2"; shift 2 ;;
    --resume-signed) RESUME_SIGNED=1; shift ;;
    --skip-upload) SKIP_UPLOAD=1; shift ;;
    --skip-gitea) SKIP_UPLOAD=1; shift ;;
    --keep-work) KEEP_WORK=1; shift ;;
    -*) die "unknown option: $1" ;;
    *) die "unexpected argument: $1" ;;
  esac
done
[[ -n "$CANDIDATE_DIR" || -n "$CANDIDATE_ARCHIVE" || -n "$RUN_ID" ]] \
  || die "provide --candidate-dir, --candidate-archive or --run-id"

TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-sign-upload.XXXXXX")"
CURLRC="$TMP/curlrc"
cleanup() {
  rm -f "$CURLRC"
  if [[ "$KEEP_WORK" == "1" ]]; then
    echo "WORK_DIR=$TMP" >&2
  else
    rm -rf "$TMP"
  fi
}
trap cleanup EXIT

TOKEN=""
load_token() {
  if [[ -n "$TOKEN" ]]; then return; fi
  if [[ -n "${GITEA_TOKEN_FILE:-}" ]]; then
    [[ -f "$GITEA_TOKEN_FILE" ]] || die "GITEA_TOKEN_FILE not found"
    TOKEN="$(tr -d '[:space:]' < "$GITEA_TOKEN_FILE")"
  elif [[ -n "${GITEA_TOKEN:-}" ]]; then
    TOKEN="$GITEA_TOKEN"
  else
    read -rsp "Homologation API token (write:repository, not stored): " TOKEN
    echo >&2
  fi
  [[ "$TOKEN" =~ ^[A-Za-z0-9._-]+$ ]] || die "Gitea token format is invalid"
  umask 077
  printf 'header = "Authorization: token %s"\nsilent\nshow-error\nfail\nlocation\nretry = 3\n' "$TOKEN" > "$CURLRC"
  chmod 600 "$CURLRC"
}

API="${GITEA_URL%/}/api/v1/repos/$GITEA_REPO"

if [[ -n "$CANDIDATE_DIR" ]]; then
  [[ -d "$CANDIDATE_DIR" ]] || die "candidate directory not found: $CANDIDATE_DIR"
  mkdir -p "$TMP/candidate"
  cp -a "$CANDIDATE_DIR/." "$TMP/candidate/"
elif [[ -n "$CANDIDATE_ARCHIVE" ]]; then
  [[ -f "$CANDIDATE_ARCHIVE" ]] || die "candidate archive not found: $CANDIDATE_ARCHIVE"
  mkdir -p "$TMP/candidate"
  case "$CANDIDATE_ARCHIVE" in
    *.zip) unzip -q "$CANDIDATE_ARCHIVE" -d "$TMP/candidate" ;;
    *.tar.gz|*.tgz) tar -xzf "$CANDIDATE_ARCHIVE" -C "$TMP/candidate" ;;
    *) die "candidate archive must be .zip, .tar.gz or .tgz" ;;
  esac
else
  [[ -n "$VERSION" ]] || die "--version is required with --run-id"
  load_token
  mkdir -p "$TMP/candidate"
  artifacts_json="$TMP/artifacts.json"
  curl --config "$CURLRC" "$API/actions/runs/$RUN_ID/artifacts" -o "$artifacts_json"
  name="${ARTIFACT_NAME:-livedock-candidate-$VERSION}"
  artifact_id="$(python3 - "$artifacts_json" "$name" <<'PY'
import json, sys
data = json.load(open(sys.argv[1]))
for item in data.get("artifacts", []):
    if item.get("name") == sys.argv[2] and not item.get("expired"):
        print(item["id"])
        break
PY
)"
  [[ -n "$artifact_id" ]] || die "artifact $name not found in run $RUN_ID"
  curl --config "$CURLRC" "$API/actions/artifacts/$artifact_id/zip" -o "$TMP/artifact.zip"
  unzip -q "$TMP/artifact.zip" -d "$TMP/candidate"
fi

MANIFEST="$(find "$TMP/candidate" -maxdepth 4 -type f -name release-manifest.json | head -1)"
[[ -n "$MANIFEST" ]] || die "release-manifest.json not found in the candidate"
SET="$(cd "$(dirname "$MANIFEST")" && pwd -P)"
MANIFEST="$SET/release-manifest.json"

python3 - "$MANIFEST" "$RESUME_SIGNED" <<'PY'
import json, sys
m = json.load(open(sys.argv[1]))
assert m["schema"] == "livedock.release-manifest/v1"
assert m["product"] == "LiveDock"
assert m["authentication"]["scheme"] == "ed25519"
if sys.argv[2] == "1":
    assert m["state"] == "signed-artifact", m["state"]
    assert m["android"]["signed"] is True
else:
    assert m["state"] == "release-candidate", m["state"]
    assert m["android"]["signed"] is False
    assert m["android"]["homologated"] is False
PY
VERSION="${VERSION:-$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["version"])' "$MANIFEST")}"
COMMIT="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["commit"])' "$MANIFEST")"
MANIFEST_CHANNEL="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["channel"])' "$MANIFEST")"
MANIFEST_VERSION_CODE="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["android"]["version_code"])' "$MANIFEST")"
[[ "$MANIFEST_CHANNEL" == "$CHANNEL" ]] || die "channel mismatch: manifest=$MANIFEST_CHANNEL requested=$CHANNEL"
DIST_PROFILE="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1])).get("distribution",{}).get("profile",""))' "$MANIFEST")"
case "$DIST_PROFILE" in
  native) VERIFY_SUBSET=native ;;
  full|"") VERIFY_SUBSET=all ;;
  *) die "unsupported distribution profile: $DIST_PROFILE" ;;
esac
if [[ -n "$EXPECTED_COMMIT" ]]; then
  [[ "$COMMIT" == "$EXPECTED_COMMIT" ]] || die "candidate commit $COMMIT does not match --expected-commit $EXPECTED_COMMIT"
else
  if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    HEAD_COMMIT="$(git rev-parse HEAD)"
    [[ "$COMMIT" == "$HEAD_COMMIT" ]] || die "candidate commit $COMMIT does not match current HEAD $HEAD_COMMIT; pass --expected-commit"
  else
    die "pass --expected-commit when running outside the repository"
  fi
fi

UNSIGNED_REL="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["android"]["unsigned_apk"])' "$MANIFEST")"
METADATA_REL="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["android"]["metadata"])' "$MANIFEST")"
SBOM_REL="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["android"]["sbom"])' "$MANIFEST")"
UNSIGNED="$SET/$UNSIGNED_REL"
[[ -f "$UNSIGNED" ]] || die "unsigned APK not found: $UNSIGNED"
[[ -f "$SET/$METADATA_REL" ]] || die "Android metadata not found: $SET/$METADATA_REL"
[[ -f "$SET/$SBOM_REL" ]] || die "Android SBOM not found: $SET/$SBOM_REL"

if [[ "$RESUME_SIGNED" == "1" ]]; then
  echo "== resuming a signed candidate; validating signed APK =="
  scripts/release/verify-release.sh "$SET/android/livedock-app-$VERSION-release.apk" >/dev/null
else
  echo "== validating candidate manifest and files =="
  scripts/release/verify-server-release.sh \
    --manifest "$MANIFEST" \
    --root "$SET" \
    --allow-unsigned \
    --require-state release-candidate \
    --subset "$VERIFY_SUBSET" >/dev/null
fi

APK_SHA="$(hash_file "$UNSIGNED")"
if [[ "$RESUME_SIGNED" != "1" ]]; then
  METADATA_SHA="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["artifact"]["sha256"])' "$SET/$METADATA_REL")"
  [[ "$APK_SHA" == "$METADATA_SHA" ]] || die "unsigned APK hash does not match metadata"
  META_COMMIT="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["source"]["commit"])' "$SET/$METADATA_REL")"
  [[ "$META_COMMIT" == "$COMMIT" ]] || die "metadata commit does not match manifest"
  [[ "$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["source"]["worktree_dirty"])' "$SET/$METADATA_REL")" == "False" ]] \
    || die "metadata reports a dirty worktree"
fi

if [[ -z "${ANDROID_HOME:-}" ]]; then
  for candidate in "$HOME/Library/Android/sdk" "/opt/homebrew/share/android-commandlinetools"; do
    [[ -d "$candidate" ]] && { ANDROID_HOME="$candidate"; break; }
  done
fi
[[ -n "${ANDROID_HOME:-}" ]] || die "Android SDK not found"
BUILD_TOOLS=""
for candidate in "$ANDROID_HOME/build-tools/35.0.0" "$ANDROID_HOME"/build-tools/*; do
  if [[ -x "$candidate/aapt" && -x "$candidate/apksigner" ]]; then BUILD_TOOLS="$candidate"; break; fi
done
[[ -n "$BUILD_TOOLS" ]] || die "aapt/apksigner not found"
BADGING="$("$BUILD_TOOLS/aapt" dump badging "$UNSIGNED")"
PKG="$(printf '%s\n' "$BADGING" | sed -n "s/^package: name='\([^']*\)'.*/\1/p" | head -1)"
VER="$(printf '%s\n' "$BADGING" | sed -n "s/^package: .* versionName='\([^']*\)'.*/\1/p" | head -1)"
CODE="$(printf '%s\n' "$BADGING" | sed -n "s/^package: .* versionCode='\([^']*\)'.*/\1/p" | head -1)"
LABEL="$(printf '%s\n' "$BADGING" | sed -n "s/^application-label:'\([^']*\)'.*/\1/p" | head -1)"
[[ "$PKG" == "app.livedock.android" ]] || die "unexpected package: $PKG"
[[ "$VER" == "$VERSION" ]] || die "version mismatch: $VER != $VERSION"
[[ "$CODE" == "$MANIFEST_VERSION_CODE" ]] || die "versionCode $CODE does not match manifest version_code $MANIFEST_VERSION_CODE"
if [[ -n "$EXPECTED_VERSION_CODE" ]]; then
  [[ "$CODE" == "$EXPECTED_VERSION_CODE" ]] || die "versionCode $CODE does not match --version-code $EXPECTED_VERSION_CODE"
fi
[[ "$LABEL" == "LiveDock" ]] || die "unexpected label: $LABEL"
if "$BUILD_TOOLS/apksigner" verify "$UNSIGNED" >/dev/null 2>&1; then
  die "candidate APK is already signed"
fi

SHORT="$(printf '%s' "$COMMIT" | cut -c1-12)"
TAG="${TAG:-candidate-v$VERSION-$SHORT}"
EXPECTED_CERT_FILE="${LIVEDOCK_EXPECTED_CERT_FILE:-$ROOT/docs/release/android-release-cert.sha256}"
SIGNED="$SET/android/livedock-app-$VERSION-release.apk"
SIGNED_METADATA="$SET/android/livedock-app-$VERSION-release.metadata.json"
SIGNED_SBOM="$SET/android/SBOM-signed.cdx.json"

if [[ "$RESUME_SIGNED" == "1" ]]; then
  [[ -f "$SIGNED" && -f "$SIGNED_METADATA" && -f "$SIGNED_SBOM" ]] \
    || die "--resume-signed requires the signed APK, metadata and SBOM"
  [[ "$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["state"])' "$MANIFEST")" == "signed-artifact" ]] \
    || die "--resume-signed requires manifest state signed-artifact"
  scripts/release/verify-release.sh "$SIGNED" >/dev/null
else
  [[ ! -e "$SIGNED" ]] || die "signed APK already exists; refusing to overwrite: $SIGNED"
  echo
  echo "Candidate: $VERSION ($PKG, versionCode $CODE)"
  echo "Profile:   ${DIST_PROFILE:-legacy}"
  echo "Commit:    $COMMIT"
  echo "APK SHA:   $APK_SHA"
  echo "Tag:       $TAG"
  echo "This signs a CANDIDATE, not an official release."
  read -r -p "Type SIGN to continue: " confirmation
  [[ "$confirmation" == "SIGN" ]] || die "signing not confirmed"

  echo "== owner signing (apksigner prompts for passwords) =="
  scripts/release/sign-release.sh "$UNSIGNED" "$SIGNED"
  scripts/release/verify-release.sh "$SIGNED" >/dev/null
  PACKAGE_DIR="$TMP/package"
  export LIVEDOCK_SOURCE_COMMIT="$COMMIT"
  LIVEDOCK_SOURCE_BRANCH="$(python3 -c 'import json,sys;m=json.load(open(sys.argv[1]))["source"];print((m.get("build_ref") or m["ref"]).removeprefix("refs/heads/"))' "$MANIFEST")"
  export LIVEDOCK_SOURCE_BRANCH
  export LIVEDOCK_SOURCE_DIRTY=0
  scripts/release/package-release.sh "$SIGNED" "$PACKAGE_DIR" >/dev/null
  cp "$PACKAGE_DIR/$(basename "${SIGNED%.apk}").metadata.json" "$SIGNED_METADATA"
  cp "$PACKAGE_DIR/SBOM.cdx.json" "$SIGNED_SBOM"
  python3 scripts/release/promote-release.py \
    --manifest "$MANIFEST" \
    --root "$SET" \
    --cert-pin "$EXPECTED_CERT_FILE" \
    --to signed-artifact \
    --signed-apk "android/$(basename "$SIGNED")" \
    --signed-metadata "android/$(basename "$SIGNED_METADATA")" \
    --signed-sbom "android/$(basename "$SIGNED_SBOM")" >/dev/null
fi

SIGNED_SHA="$(hash_file "$SIGNED")"
SIGNED_META_SHA="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["artifact"]["sha256"])' "$SIGNED_METADATA")"
[[ "$SIGNED_SHA" == "$SIGNED_META_SHA" ]] || die "signed APK hash does not match signed metadata"
SIGNED_META_COMMIT="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["source"]["commit"])' "$SIGNED_METADATA")"
[[ "$SIGNED_META_COMMIT" == "$COMMIT" ]] || die "signed metadata commit does not match manifest"
CERT_SHA="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["signing"].get("certificate_sha256",""))' "$SIGNED_METADATA")"
EXPECTED_CERT="$(tr -d '[:space:]' < "$EXPECTED_CERT_FILE")"
[[ "$CERT_SHA" == "$EXPECTED_CERT" ]] || die "signed APK certificate does not match the pinned fingerprint"
[[ "$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["state"])' "$MANIFEST")" == "signed-artifact" ]] \
  || die "manifest was not promoted to signed-artifact"

if [[ "$SKIP_UPLOAD" == "1" ]]; then
  echo "SIGNED_APK=$SIGNED"
  echo "SIGNED_APK_SHA256=$SIGNED_SHA"
  echo "SIGNED_METADATA=$SIGNED_METADATA"
  echo "MANIFEST=$MANIFEST"
  echo "TAG=$TAG"
  echo "UPLOAD=skipped"
  exit 0
fi

load_token
echo "== checking Gitea release tag =="
status="$(curl --config "$CURLRC" -o /dev/null -w '%{http_code}' "$API/releases/tags/$TAG" 2>/dev/null || true)"
if [[ "$status" == "200" ]]; then
  die "Gitea release tag already exists: $TAG (choose a new --tag; no silent overwrite)"
fi
[[ "$status" == "404" ]] || die "unexpected Gitea release lookup status: $status"

cat > "$TMP/release.json" <<EOF
{
  "tag_name": "$TAG",
  "target_commitish": "$COMMIT",
  "name": "[CANDIDATO NÃO OFICIAL] LiveDock $VERSION $SHORT",
  "body": "Candidato de homologação, não oficial. Commit $COMMIT. APK SHA-256 $SIGNED_SHA. Certificado $CERT_SHA. Não distribuir. Homologar em livedock-dev e no Android antes de qualquer promoção.",
  "draft": false,
  "prerelease": true
}
EOF
release_json="$(curl --config "$CURLRC" -H 'Content-Type: application/json' --data-binary "@$TMP/release.json" "$API/releases")"
RELEASE_ID="$(printf '%s' "$release_json" | python3 -c 'import json,sys;print(json.load(sys.stdin)["id"])')"
RELEASE_URL="$(printf '%s' "$release_json" | python3 -c 'import json,sys;print(json.load(sys.stdin)["html_url"])')"
[[ -n "$RELEASE_ID" ]] || die "could not create Gitea release"

cat > "$TMP/CANDIDATE-README.txt" <<EOF
LiveDock candidate $VERSION ($SHORT)
This is NOT an official release. It is a self-hosted Git service homologation candidate.
Commit: $COMMIT
APK SHA-256: $SIGNED_SHA
Certificate SHA-256: $CERT_SHA
Verify the APK, metadata, SBOM, manifest and SHA256SUMS before installing.
EOF

assets=("$SIGNED" "$SIGNED_METADATA" "$SIGNED_SBOM" "$MANIFEST" "$SET/SHA256SUMS" "$TMP/CANDIDATE-README.txt")
for asset in "${assets[@]}"; do
  name="$(basename "$asset")"
  encoded="$(python3 -c 'import sys,urllib.parse;print(urllib.parse.quote(sys.argv[1]))' "$name")"
  echo "uploading $name"
  curl --config "$CURLRC" -F "attachment=@$asset" "$API/releases/$RELEASE_ID/assets?name=$encoded" >/dev/null
done

echo "== verifying uploaded assets =="
assets_json="$(curl --config "$CURLRC" "$API/releases/$RELEASE_ID/assets")"
python3 - "$assets_json" "$TMP/expected.tsv" <<'PY'
import json, sys
data = json.loads(sys.argv[1])
for item in data:
    print(item["name"], item["id"], item["browser_download_url"], sep="\t")
PY
for asset in "${assets[@]}"; do
  name="$(basename "$asset")"
  expected="$(hash_file "$asset")"
  found="$(python3 - "$assets_json" "$name" <<'PY'
import json, sys
for item in json.loads(sys.argv[1]):
    if item["name"] == sys.argv[2]:
        print(item["browser_download_url"])
        break
PY
)"
  [[ -n "$found" ]] || die "uploaded asset not found: $name"
  case "$found" in
    http*) ;;
    /*) found="$GITEA_URL$found" ;;
    *) found="$GITEA_URL/$found" ;;
  esac
  curl --config "$CURLRC" "$found" -o "$TMP/download.bin"
  actual="$(hash_file "$TMP/download.bin")"
  [[ "$actual" == "$expected" ]] || die "uploaded checksum mismatch for $name"
  echo "verified $name"
done

echo "RELEASE_URL=$RELEASE_URL"
echo "TAG=$TAG"
echo "SIGNED_APK_SHA256=$SIGNED_SHA"
echo "UPLOAD_VERIFIED=yes"
