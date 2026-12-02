# Publication privacy audit

Status: **documentation sanitized; Git history not rewritten**. This record
lists the categories reviewed before public distribution. It intentionally
contains no private values.

## 1. Scope

Reviewed:

- `README.md`, `README.pt-BR.md`, `ROADMAP.md`, `CHANGELOG.md`, `SECURITY.md`,
  `NOTICE`, `AGENTS.md`, `AI-START.md`, `CONTRIBUTING.md`;
- technical, installation, administration and development documentation;
- historical audit, security and benchmark reports;
- screenshots and configuration examples;
- scripts, comments and test fixtures.

Private operational runbooks belong in a separate private operations vault and
are not part of this repository.

## 2. Removed or generalized

The following categories were removed or replaced with placeholders:

- private Git URLs, repository owners and pull-request URLs;
- personal absolute paths and checkout locations;
- private hostnames and development domains;
- backup directory timestamps and migration checkpoint identifiers;
- password-manager product names and personal signing-directory conventions;
- virtualization, reverse-proxy and network-segmentation product names in
  active instructions;
- personal device model names in active documentation;
- private repository migration details in public-facing instructions.

Examples use reserved documentation domains such as `example.com` and generic
paths such as `/var/lib/livedock`, `/etc/livedock` and `$HOME/src/livedock`.

## 3. Remaining historical references

These are preserved for traceability and require review before public release:

| Location | Reference type | Action |
|---|---|---|
| `docs/audits/` | commit hashes, PR numbers and historical phase names | Keep as historical evidence; confirm no private URL is attached |
| `docs/security/` | historical review context and synthetic test values | Keep; confirm no real host or credential |
| `docs/history/homepanel-lite/` | legacy product names, device classes and hardware notes | Review before publication; keep only if it does not identify a private environment |
| `reports/` | sanitized benchmark metrics and historical artifact hashes | Keep; do not add raw captures or logs |
| `docs/audits/assets/` | screenshots with synthetic camera names and historical branding | Reviewed; no private IPs or camera names found |
| test fixtures | RFC1918 addresses such as `192.168.x.x` used as synthetic data | Not production configuration; optionally replace with TEST-NET ranges in a future test cleanup |
| scripts | configurable defaults for a Gitea-compatible service and signing paths | Override with environment variables/CLI flags in real use; review before public release |
| ignored `artifacts/` | candidate manifests may retain the pre-publication repository name | Regenerate the manifest with `GITHUB_REPOSITORY`/`--repository` before signing; never publish the ignored artifact as-is |
| Git history | pre-publication commits, branches and messages | Not rewritten in this activity; scan before publishing |

No private key, password, token, keystore, real camera URL or personal account
data is intentionally present in the tracked tree.

## 4. Screenshots

Reviewed screenshots use synthetic camera labels and placeholder endpoints.
They may show historical product branding and the author credit. Do not add new
screenshots containing real camera names, IP addresses, hostnames, account
names or stream imagery.

## 5. Before public release

Run this checklist in an authorized publication activity:

1. Scan the tracked tree for private domains, IP addresses, absolute paths,
   account names, tokens and backup identifiers.
2. Run Gitleaks over the full history, not only the current tree.
3. Review Git history, tags, branches, stashes and release assets.
4. Review GitHub/Gitea issues, pull requests, comments and CI logs.
5. Review screenshots and benchmark evidence.
6. Confirm the license, NOTICE, copyright holder and third-party notices.
7. Confirm the public repository owner, security advisory channel and release
   environment.
8. Confirm that the official Android and Server keys are not in the repository,
   CI, containers, issues or release assets.
9. Do not rewrite history without explicit approval and a tested backup.

## 6. Reporting

If a private reference is found, do not reproduce the value in an issue. Report
it privately to the maintainers with the file path and the nature of the
reference. Rotate any exposed credential at its source.

## 7. Validation executed

Executed on 2026-11-27 for this documentation standardization:

| Check | Result |
|---|---|
| Private-pattern scan over tracked files | 0 matches for the private domain, personal absolute paths, private repository owner and backup timestamps |
| Gitleaks 8.30.1 (`scripts/ci/check-secrets.sh`) | `no leaks found`; ~32 MB scanned |
| Relative Markdown link check | 116 Markdown files; 0 missing relative links |
| Go test suite (`go test ./...`) | PASS |
| Workflow policy (`check-workflows.sh`) | PASS, 5 workflow files |
| Script validation (`check-scripts.sh`) | PASS; shellcheck available in CI |
| Shellcheck on changed shell scripts | PASS |
| Release policy (`check-release-policy.sh`) | PASS; official Alpha APK and certificate pin preserved |
| `git diff --check` | PASS |

The Gitea name still appears in historical records, in the optional
Gitea-compatible homologation helper and in negative statements such as "does
not require Gitea". It is not a public installation requirement. No APK,
private key, signature or runtime artifact was generated or modified by this
documentation activity.

## 8. Known residual items

- Git history has not been rewritten. A full-history scan is required before
  publishing the repository.
- The ignored candidate artifacts under `artifacts/` are not part of the public
  tree, but their manifests must be regenerated with the public repository name
  before signing.
- Historical reports may retain commit hashes, PR numbers and sanitized
  benchmark values. Review them only if a specific value could identify a
  private environment.
- The screenshots retain historical branding and the author credit. Do not add
  new screenshots with real camera names or network data.
- The commercial tablet brand remains in an Android UI example string and in
  historical package identifiers such as `com.teclast.update`; these are not
  private network references. Changing the Android string is out of scope for a
  documentation-only activity.

## 9. Distribution boundary

Prompt 39D adds a versioned export policy and a boundary gate for the independent
distribution history. The export is built from a reviewed commit, not from the
worktree, and records source and tree hashes only in a private ledger and report.

The independent history removes private ancestry from `main`; it does not replace
the audit of the exported tree. Before BETA.1:

- classify the six historical Gitleaks detections individually — done, see
  section 10;
- confirm the suspicious example in `docs/server/API.md` — done, documentation
  placeholder;
- rotate or revoke any credential confirmed as real — not required, no real
  credential was found;
- review the generated assets and their provider terms — excluded from the
  distribution, status unchanged;
- approve the public author identity and email;
- run the exporter, boundary gate and full-history Gitleaks on the exact
  distribution candidate.

The current tree has no Gitleaks finding. Historical commits still contain
detections and are not made public by the distribution branch.

## 10. Historical Gitleaks classification (BETA.1)

The full-history scan (`gitleaks git . --log-opts='--all --full-history
--diff-merges=separate'`) reports six detections in four commits and two paths.
Each was inspected individually. No matched value is reproduced here, and no
credential was tested against any service.

| Path | Rule | Commits | Finding | Classification |
|---|---|---|---|---|
| `docs/server/API.md` | `generic-api-key` | 2 | `password` field in the documented `POST /api/v1/users` request body | Placeholder confirmed |
| `gateway/tests/README.md` | `curl-auth-user` | 2 (two lines each) | `curl -u 'viewer-a:<password>'` examples | Placeholder confirmed |

Evidence:

- **`docs/server/API.md`.** The value is a demonstration password that contains
  the Portuguese word `senha` and is used with the example user `viewer`. A scan
  of every blob in the object database finds it only in historical versions of
  that one document. It never appears in source code, tests, configuration,
  deployment files or scripts. The current document contains prose instead of a
  literal value.
- **`gateway/tests/README.md`.** The matched text is the literal angle-bracket
  placeholder `<password>`, not a secret. The current document uses
  `${VIEWER_PASSWORD}` from the documented test environment.

Both paths are documentation. Neither detection represents an operational
credential, so no revocation or rotation is required. The public distribution
history starts at an independent root and does not include these commits; the
historical commits remain private.
