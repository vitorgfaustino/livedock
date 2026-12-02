# Alpha.3F clean Linux homologation

Status: **executed**. The plan below records the procedure. The Alpha.3F
homologation run used an Ubuntu 26.10 AMD64 LXC with systemd, 2 vCPU, 2 GB of
RAM and 7.8 GB of total storage, not the disposable Debian/Ubuntu virtual
machine originally proposed. Section 0 records the summarized environment and
measurements. The full sanitized command transcript is not part of this
repository.

The plan below records disposable inputs, an experimental release set and a
synthetic camera source. It does not authorize the official signing key, an
official release or the private distribution repository.

## 0. Execution record

### 0.1 Environment

| Resource | Observed |
| --- | --- |
| Distribution | Ubuntu 26.10 |
| Architecture | AMD64 |
| Runtime | LXC guest with systemd |
| vCPU | 2 |
| RAM | 2 GB |
| Total disk | 7.8 GB |
| Source | One synthetic H.264/AAC origin |
| Playback | HLS |

### 0.2 Measurements

| Item | Observed |
| --- | --- |
| LiveDock Server | approximately 45 MB PSS while serving the sample |
| MediaMTX | approximately 50 MB PSS while serving the sample |
| Media Watchdog | approximately 10.5 MB PSS |
| Three services together | approximately 105.5 MB PSS |
| Server CPU during playback | approximately 0.1% |
| MediaMTX CPU during playback | approximately 0–1% |
| Watchdog CPU during playback | approximately 0% |
| Bootstrap directory | approximately 11 MB on disk |
| Experimental release set | approximately 44 MB on disk |
| First installation under `/opt/livedock` | approximately 136 MB on disk |
| Three retained releases | approximately 406 MB on disk |
| Four checkpoints | approximately 1.6 MB on disk |

### 0.3 Scope and limitations

- These are samples from one environment, one source and one playback pattern.
  They are not guaranteed maxima and not a capacity homologation for other
  hardware.
- PSS is a per-process proportional measurement. The 105.5 MB total excludes the
  operating system, page cache, kernel buffers, the browser and the camera
  source. It is not RSS and is not total system memory.
- The Alpha.3F summary does not enumerate every acceptance step in section 6.
  Do not read it as completion of the full plan. In particular, an Ubuntu 24.04
  virtual machine remains **NOT TESTED** and no physical ARM64 server was
  homologated.
- The plan targeted Debian 12 or Ubuntu 24.04 in a disposable VM. The executed
  run used Ubuntu 26.10 in LXC. The difference is recorded rather than
  normalized.
- Only the summarized values are reproduced in this repository. The full
  sanitized command transcript is not part of it.

The consolidated public requirements and preliminary sizing are in
[REQUIREMENTS.md](../REQUIREMENTS.md).

## 1. Preconditions and authorization

- Explicit authorization to create one disposable VM and its network.
- A workstation with Go 1.26.11, Python 3.12.7, OpenSSL, `sha256sum`, `ssh` and
  a local HTTPS server. The target VM must not need Git, Go, Java, Docker,
  Node.js or a compiler.
- Disposable Ed25519 test key material, generated for this homologation only.
  Never use `livedock-server-release-2026` or any official private key.
- A reviewed checkout at the homologation commit. Record the commit and the
  `SHA256SUMS` digest in the evidence.
- A synthetic H.264 (and, if in scope, H.265) RTSP source on the test network.
  Do not use a real camera, real credentials, private addresses or production
  hostnames.

## 2. Proposed test environment

These are plan targets, not homologated minimums.

| Resource | Target |
| --- | --- |
| Image | Debian 12 or Ubuntu 24.04, AMD64, systemd |
| vCPU | 2 |
| RAM | 2 GiB |
| Disk | 20 GiB, one filesystem or separate `/opt`, `/var/lib`, `/var/backups` |
| Network | Isolated test network; SSH from the workstation |
| Snapshot | Clean snapshot before the first privileged command |

Record the actual image version, kernel, systemd version, CPU model, RAM and
disk layout. Take a VM snapshot before each destructive step so a failed run can
be repeated from a clean state.

## 3. Build the disposable inputs

On the workstation, from the sanitized export or the reviewed private checkout:

```bash
server/scripts/build.sh amd64 0.1.0-beta.1-homologation
server/scripts/build.sh arm64 0.1.0-beta.1-homologation   # compile check
scripts/release/prepare-native-bootstrap.sh amd64 /path/to/bootstrap-amd64
scripts/release/prepare-native-bootstrap.sh arm64 /path/to/bootstrap-arm64
```

`server/scripts/build.sh` refuses a Go toolchain that differs from the pin in
`ci/tool-versions.env`. Record the printed `SHA256SUMS` digest for each
architecture and copy it to the VM through an independent channel.

Build the experimental native release set on a disposable branch or an exported
tree. Sign the manifest with the disposable key and promote it to
`official-release` with the canonical public repository, tag, channel, URL and
RFC 3339 authorization. This exercises the same metadata rules as the real
release without signing official artifacts. Serve it from a controlled HTTPS
mirror whose certificate is trusted by the VM, or provide it as a local set.

The GitHub API public-download path and its asset redirect are out of scope
here; they require a real published release.

## 4. Clean-host procedure

1. Confirm the VM has no Git, Go, Java, Docker, Node.js or LiveDock packages:

   ```bash
   command -v git go java docker node || true
   dpkg -l | grep -i livedock || true
   ```

2. Authenticate the bootstrap before any privileged run. Run the checks as the
   receiving account, not as root:

   ```bash
   cd /home/<admin>/bootstrap-amd64
   printf '%s  SHA256SUMS\n' "$BOOTSTRAP_SHA256" | sha256sum --check --strict
   sha256sum --check --strict SHA256SUMS
   ```

3. Provision the protected directory:

   ```bash
   sudo mkdir -m 0755 /usr/local/lib/livedock-bootstrap
   sudo cp -RP -- livedock-install livedock-verify-release \
     install-release.sh release-verify.sh trust SHA256SUMS \
     /usr/local/lib/livedock-bootstrap/
   sudo chown -R root:root /usr/local/lib/livedock-bootstrap
   sudo chmod -R go-w /usr/local/lib/livedock-bootstrap
   sudo find /usr/local/lib/livedock-bootstrap -xdev \
     \( ! -user root -o -perm /022 \) -print
   sudo find /usr/local/lib/livedock-bootstrap -xdev -type f ! -links 1 -print
   ```

4. Run the host preflight:

   ```bash
   sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
   ```

   Expected: `HOST_CHECK=ready INSTALLATION=clean`.

5. Verify the local set and print the plan:

   ```bash
   sudo /usr/local/lib/livedock-bootstrap/livedock-install \
     --local /media/livedock-set --dry-run
   ```

   Expected: signature verification, `PLAN=install ...`, `DRY_RUN=verified`, and
   no product state change.

6. Install:

   ```bash
   sudo /usr/local/lib/livedock-bootstrap/livedock-install \
     --local /media/livedock-set
   ```

   Review the signed version and type `YES`. Expected: `DEPLOYED=<version>`,
   the tunnel/setup guidance and the maintenance commands.

7. Verify exposure and services:

   ```bash
   sudo ss -ltnp | grep -E ':(8080|8888|8889|9997)[[:space:]]'
   sudo ss -ltnup | grep -E ':(8554|8189)[[:space:]]'
   systemctl status livedock-server mediamtx livedock-watchdog
   curl -fsS http://127.0.0.1:8080/healthz
   ```

   The first group must be loopback-only. Record the actual bindings.

8. First access from the workstation:

   ```bash
   ssh -o StrictHostKeyChecking=yes -o ExitOnForwardFailure=yes \
     -N -L 127.0.0.1:8080:127.0.0.1:8080 <admin>@<vm>
   ```

   On the VM, in a separate privileged terminal:

   ```bash
   sudo cat /var/lib/livedock/setup-token
   ```

   Open `http://127.0.0.1:8080/setup` in Chromium, enter the token and a unique
   password. Confirm the session cookie is `Secure`, CSRF is enforced and the
   token file is removed after the administrator is created.

9. Register the synthetic RTSP source in **Cameras**, select it in
   **Monitoramento** and verify Web playback. Record the codec, resolution,
   latency and any browser console errors.

10. Verify the watchdog:

    ```bash
    sudo systemctl stop mediamtx
    sudo systemctl status livedock-watchdog
    ```

    Confirm the supervised restart and the documented backoff. Do not disable
    containment to make the test pass.

11. Create and verify a checkpoint:

    ```bash
    sudo livedock-backup create
    sudo livedock-backup verify <checkpoint>
    ```

12. Build a second experimental version, then exercise the signed update and
    rollback:

    ```bash
    sudo livedock-update check /media/livedock-set-2
    sudo livedock-update install /media/livedock-set-2
    sudo livedock-update rollback
    ```

    Confirm the database and access changes survive the rollback.

13. Exercise recovery with a controlled interrupted deployment. Do not delete
    `/opt/livedock/.deployment`; follow `livedock-update recover` and the
    [native lifecycle runbook](../administration/NATIVE-LIFECYCLE.md).

14. Reboot the VM:

    ```bash
    sudo reboot
    ```

    After boot, confirm the three services, the exposure and playback.

15. Re-run the bootstrap over the existing installation:

    ```bash
    sudo /usr/local/lib/livedock-bootstrap/livedock-install \
      --local /media/livedock-set
    ```

    Expected: refusal with guidance to `livedock-update`; no product state
    change and no second administrator.

16. Exercise the experimental HTTPS path through the controlled mirror:

    ```bash
    sudo /usr/local/lib/livedock-bootstrap/livedock-install \
      --release 0.1.0-beta.1 \
      --mirror https://<mirror-host>/livedock/ \
      --private --dry-run
    ```

    Use a read-only test token created for the mirror. Confirm the token is not
    echoed, not present in the process arguments, not logged and not sent to a
    redirect target. This validates the transport and authorization rules, not
    the GitHub API.

## 5. Measurements

Capture idle and playback samples after a five-minute stabilization:

```bash
free -m
df -h /opt /var/lib /var/backups
du -sh /opt/livedock /var/lib/livedock /var/backups/livedock
systemd-cgtop -m --iterations=3 --delay=2
pidstat -r -u -p "$(systemctl show -p MainPID --value livedock-server)" 1 5
```

Record CPU percentage, resident memory, disk usage before/after install, after
backup and after update. Do not present these samples as a capacity homologation
for other hardware.

## 6. Evidence and acceptance

Record in a new audit entry:

- image, kernel, systemd, CPU, RAM and disk;
- the source commit, bootstrap `SHA256SUMS` digest, release version and key ID;
- every command and its result, redacted of tokens, passwords and private
  addresses;
- service states, exposure, playback result, watchdog behavior, backup,
  update, rollback, recovery and reboot;
- measurements and any caveat.

Acceptance requires all scenarios to complete without weakening Secure cookies,
CSRF, TLS, systemd hardening, containment or the trust chain. A failed step is
recorded honestly; it is not replaced by a fixture.

## 7. Cleanup

Remove the disposable VM, the test mirror, the synthetic source and the
disposable keys after the evidence is recorded. The VM snapshot and the test
keys are not part of any release. No official key, release, tag or public
repository is created by this plan.
