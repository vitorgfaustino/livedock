#!/usr/bin/env bash
set -euo pipefail
umask 077
export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
bundle="$(dirname -- "$(realpath -e -- "${BASH_SOURCE[0]}")")"
# shellcheck source=deploy/release-verify.sh
source "$bundle/release-verify.sh"
# shellcheck source=deploy/version-order.sh
source "$bundle/version-order.sh"

prefix=/opt/livedock
data=/var/lib/livedock
guard=/var/lib/livedock-watchdog
config=/etc/livedock
gateway=/etc/mediamtx
backups=/var/backups/livedock
units=/etc/systemd/system
run=/run/livedock-maintenance
journal="$prefix/.deployment"
restore_hold="$prefix/.restore-review"
server_unit=livedock-server.service
media_unit=mediamtx.service
watch_unit=livedock-watchdog.service
apply_path=livedock-watchdog-apply.path
apply_unit=livedock-watchdog-apply.service
active_transaction=no
stage_tmp=""
restore_recovery=""
last_checkpoint=""

die() { release_die "$@"; }
exists() { [[ -e "$1" || -L "$1" ]]; }
known_version() { [[ "$1" =~ ^[0-9][A-Za-z0-9.-]{0,63}$ ]]; }
is_active() { systemctl is-active --quiet "$1"; }
as() { runuser -u "$1" -- "${@:2}"; }
confirm() {
    local answer
    printf '%s Type YES to continue: ' "$1" >&2
    read -r answer && [[ "$answer" == YES ]] || die "Operation cancelled."
}

durable_record() {
    local target="$1" tmp
    shift
    tmp="$(mktemp "$prefix/.record.XXXXXXXX")"
    printf '%s\n' "$@" > "$tmp"
    sync -- "$tmp"
    mv -Tf -- "$tmp" "$target"
    sync -f -- "$prefix"
}

protected_dir() {
    local dir="$1" mode="${2:-0755}"
    release_protected "$(dirname -- "$dir")" || die "Unsafe directory parent."
    if ! exists "$dir"; then mkdir -m "$mode" -- "$dir"; fi
    [[ -d "$dir" ]] && release_protected "$dir" || die "Unsafe protected directory: $dir"
}

protected_file() {
    local src="$1" dest="$2" mode="${3:-0644}" tmp dir
    dir="$(dirname -- "$dest")"
    release_protected "$dir" || die "Unsafe configuration parent."
    if exists "$dest"; then
        [[ -f "$dest" ]] && release_protected "$dest" || die "Unsafe installed file: $dest"
        if cmp -s -- "$src" "$dest"; then return; fi
    fi
    tmp="$(mktemp "$dir/.livedock.XXXXXXXX")"
    install -m "$mode" -- "$src" "$tmp"
    sync -- "$tmp"
    mv -Tf -- "$tmp" "$dest"
    sync -f -- "$dir"
}

safe_link() {
    local tool="$1" target="$2" dest="$3" parent tmp
    parent="$(dirname -- "$dest")"
    release_protected "$parent" || die "Unsafe link parent."
    if exists "$dest"; then
        [[ "$(stat -c '%u' -- "$dest")" == 0 ]] || die "Non-root installation link: $dest"
        if [[ ! -L "$dest" ]]; then release_protected "$dest" && [[ -f "$dest" ]] || die "Unsafe link destination."; fi
    fi
    tmp="$(mktemp -d "$parent/.link.XXXXXXXX")"
    ln -s -- "$target" "$tmp/link"
    "$tool" native replace-link "$tmp/link" "$dest"
    rmdir -- "$tmp"
    sync -f -- "$parent"
}

current_version() {
    local resolved
    resolved="$(realpath -e -- "$prefix/current")" || return
    release_protected "$resolved" || return
    [[ "$(dirname -- "$resolved")" == "$prefix/releases" ]] && known_version "${resolved##*/}" || return 1
    printf '%s\n' "${resolved##*/}"
}

assert_current_identity() {
    local version="$1" executable running
    executable="$(realpath -e -- "$prefix/livedock-server")" || die "Installed Server executable not found."
    release_protected "$executable" && [[ -x "$executable" ]] || die "Unsafe installed Server executable."
    [[ "$("$executable" --version)" == "$version" ]] ||
        die "Server executable and current slot disagree. An offline adoption plan is required."
    if is_active "$server_unit"; then
        running="$(curl --noproxy '*' --fail --silent --max-time 3 http://127.0.0.1:8080/healthz)" ||
            die "Could not establish the installed Server identity."
        [[ "$running" == *"\"version\":\"$version\""* ]] ||
            die "Running Server and current slot disagree. Do not adopt this installation automatically."
    fi
}

trust_install() {
    [[ -d "$stage/trust" && ! -e "$config/trust" ]] || return 0
    local tmp
    tmp="$(mktemp -d "$config/.trust.XXXXXXXX")"
    cp -a -- "$stage/trust/." "$tmp/"
    sync -f -- "$tmp"
    mv -T -- "$tmp" "$config/trust"
    sync -f -- "$config"
}

service_user() {
    local name="$1" homedir="$2"
    getent group "$name" >/dev/null || groupadd --system "$name"
    getent passwd "$name" >/dev/null ||
        useradd --system --gid "$name" --home-dir "$homedir" --shell /usr/sbin/nologin --no-create-home "$name"
    [[ "$(id -u "$name")" != 0 && "$(id -gn "$name")" == "$name" ]] ||
        die "Unsafe service account: $name"
}

owned() {
    local file="$1" kind="$2" owner="$3" group="$4" attrs actual mode
    [[ ! -L "$file" ]] || die "Symbolic link in installation state."
    case "$kind" in
        dir) [[ -d "$file" ]] || die "Missing installation directory: $file" ;;
        file) [[ -f "$file" && "$(stat -c '%h' -- "$file")" == 1 ]] || die "Missing or linked installation file: $file" ;;
    esac
    attrs="$(stat -c '%U:%G %a' -- "$file")"
    read -r actual mode <<< "$attrs"
    [[ "$actual" == "$owner:$group" && "$mode" =~ ^[0-7]+$ ]] && (( (8#$mode & 007) == 0 )) ||
        die "Unsafe ownership or mode: $file"
}

db_modes() {
    local file
    owned "$data" dir livedock livedock-db
    [[ "$(stat -c '%a' -- "$data")" == 2750 ]] || die "SQLite parent must be setgid and not group-writable."
    for file in "$data/livedock.db" "$data/livedock.db-wal" "$data/livedock.db-shm"; do
        if exists "$file"; then
            owned "$file" file livedock livedock-db
            [[ "$(stat -c '%a' -- "$file")" == 640 ]] || die "Unexpected SQLite file mode."
        fi
    done
}

state_modes() {
    release_protected "$config" && release_protected "$gateway" && release_protected "$config/server.env" ||
        die "Configuration directories are not protected."
    case "$(stat -c '%a:%G:%h' -- "$config/server.env")" in
        600:*:1|640:root:1|640:livedock:1) ;;
        *) die "Unsafe Server environment file mode." ;;
    esac
    [[ -f "$config/server.env" ]] || die "Server environment is not a standalone file."
    owned "$config/master.key" file livedock livedock
    [[ "$(stat -c '%a' -- "$config/master.key")" == 400 ]] || die "Master key mode must be 0400."
    owned "$gateway/mediamtx.yml" file root mediamtx
    [[ "$(stat -c '%a' -- "$gateway/mediamtx.yml")" == 640 ]] || die "Unexpected gateway configuration mode."
    [[ ! -L "$guard" && "$(stat -c '%a:%U:%G' -- "$guard")" == 1770:root:livedock-watchdog ]] ||
        die "Unsafe watchdog state directory."
    [[ -f "$guard/installed" && ! -L "$guard/installed" &&
       "$(stat -c '%u:%a:%h' -- "$guard/installed")" == 0:644:1 ]] ||
        die "Missing or unsafe watchdog install marker."
    db_modes
}

prepare_host() {
    service_user livedock "$data"
    service_user livedock-watchdog "$guard"
    service_user mediamtx /var/lib/mediamtx
    getent group livedock-db >/dev/null || groupadd --system livedock-db
    local user
    for user in livedock livedock-watchdog; do
        id -nG "$user" | tr ' ' '\n' | grep -Fxq livedock-db || usermod -aG livedock-db "$user"
    done
    if ! exists "$data"; then install -d -o livedock -g livedock-db -m 2750 "$data"; fi
    if ! exists "$config"; then install -d -o root -g livedock -m 0750 "$config"; fi
    if ! exists "$gateway"; then install -d -o root -g mediamtx -m 0750 "$gateway"; fi
    if ! exists "$guard"; then install -d -o root -g livedock-watchdog -m 1770 "$guard"; fi
    protected_dir /opt/mediamtx
    release_protected "$config" && release_protected "$gateway" || die "Unsafe configuration directories."
    if ! exists "$config/master.key"; then
        local key
        key="$(mktemp "$config/.master.XXXXXXXX")"
        openssl rand -base64 32 > "$key"
        chown livedock:livedock "$key"
        chmod 0400 "$key"
        mv -T -- "$key" "$config/master.key"
    fi
    if ! exists "$config/server.env"; then
        local envfile
        envfile="$(mktemp "$config/.server.XXXXXXXX")"
        {
            sed '/^LIVEDOCK_MEDIAMTX_PASSWORD=/d' "$bundle/server.env.example"
            printf 'LIVEDOCK_MEDIAMTX_PASSWORD=%s\n' "$(openssl rand -hex 32)"
        } > "$envfile"
        mv -T -- "$envfile" "$config/server.env"
    fi
    if ! exists "$gateway/mediamtx.yml"; then
        install -o root -g mediamtx -m 0640 "$bundle/mediamtx.yml" "$gateway/mediamtx.yml"
    fi
    trust_install
}

stage_release() {
    local dest="$prefix/releases/$version" saved="$prefix/sources/$version" need free
    protected_dir "$prefix/releases"
    protected_dir "$prefix/sources" 0700
    need="$(du -sB1 -- "$stage/staged" | awk '{print $1}')"
    free="$(df -PB1 -- "$prefix/releases" | awk 'NR==2 {print $4}')"
    [[ "$need" =~ ^[0-9]+$ && "$free" =~ ^[0-9]+$ && "$free" -ge "$((need + 32*1024*1024))" ]] ||
        die "Insufficient space for the protected release slot."
    if exists "$dest"; then
        release_protected "$dest" && diff -qr --no-dereference "$bundle" "$dest" >/dev/null ||
            die "Existing release slot differs from the signed payload. Do not overwrite it."
        local file
        while IFS= read -r -d '' file; do
            release_protected "$file" &&
                [[ "$(stat -c '%f' -- "$file")" == "$(stat -c '%f' -- "$bundle/${file#"$dest/"}")" ]] ||
                die "Existing release slot has unsafe ownership, type or modes."
        done < <(find "$dest" -mindepth 1 -print0)
    else
        stage_tmp="$(mktemp -d "$prefix/releases/.stage.XXXXXXXX")"
        cp -a -- "$bundle/." "$stage_tmp/"
        chmod 0755 "$stage_tmp"
        sync -f -- "$stage_tmp"
        mv -T -- "$stage_tmp" "$dest"
        stage_tmp=""
        sync -f -- "$prefix/releases"
    fi
    if exists "$saved"; then
        release_protected "$saved" &&
            diff -qr --no-dereference "$stage/staged/set" "$saved" >/dev/null ||
            die "Retained source differs from the verified release. Use a new version."
    else
        stage_tmp="$(mktemp -d "$prefix/sources/.source.XXXXXXXX")"
        cp -a -- "$stage/staged/set/." "$stage_tmp/"
        sync -f -- "$stage_tmp"
        mv -T -- "$stage_tmp" "$saved"
        stage_tmp=""
        sync -f -- "$prefix/sources"
    fi
}

gates() {
    protected_dir "$units/mediamtx.service.d"
    protected_dir "$units/livedock-server.service.d"
    protected_file "$bundle/units/mediamtx-gate.conf" "$units/mediamtx.service.d/00-livedock-gate.conf"
    protected_file "$bundle/units/server-lifecycle.conf" "$units/livedock-server.service.d/00-livedock-gate.conf"
}

apply_slot() {
    local slot="$1" unit
    for unit in "$server_unit" "$media_unit" "$watch_unit" "$apply_path" "$apply_unit"; do
        protected_file "$slot/units/$unit" "$units/$unit"
    done
    protected_file "$slot/units/livedock-server-db.conf" "$units/livedock-server.service.d/20-livedock-db.conf"
    protected_file "$slot/units/mediamtx-watchdog.conf" "$units/mediamtx.service.d/10-livedock-watchdog.conf"
    protected_file "$slot/units/mediamtx-lifecycle.conf" "$units/mediamtx.service.d/20-livedock-lifecycle.conf"
    protected_file "$slot/units/livedock-watchdog.tmpfiles.conf" /etc/tmpfiles.d/livedock-watchdog.conf
    protected_file "$slot/rotate/livedock" /etc/logrotate.d/livedock
    protected_file "$slot/rotate/mediamtx" /etc/logrotate.d/mediamtx
    systemd-tmpfiles --create /etc/tmpfiles.d/livedock-watchdog.conf
    local tool="$slot/bin/livedock-admin"
    safe_link "$tool" "releases/${slot##*/}" "$prefix/current"
    safe_link "$tool" current/bin/livedock-server "$prefix/livedock-server"
    safe_link "$tool" current/bin/livedock-watchdog "$prefix/livedock-watchdog"
    safe_link "$tool" "$prefix/current/bin/mediamtx" /opt/mediamtx/mediamtx
    local commands=/usr/local/sbin
    protected_dir "$commands"
    safe_link "$tool" "$prefix/current/update-release.sh" "$commands/livedock-update"
    safe_link "$tool" "$prefix/current/update-release.sh" "$commands/livedock-backup"
    systemctl daemon-reload
    systemctl enable "$server_unit" "$watch_unit" "$apply_path" >/dev/null
}

config_check() {
    local slot="$1" mode="$2"
    systemd-run --quiet --wait --pipe --collect --uid=livedock \
        --property="EnvironmentFile=$config/server.env" "$slot/bin/livedock-server" "--native-$mode-check"
}

component_versions() {
    local slot="$1" want="$2" media
    [[ "$(as livedock "$slot/bin/livedock-server" --version)" == "$want" &&
       "$(as livedock "$slot/bin/livedock-watchdog" version)" == "$want" ]] ||
        die "Server and watchdog executable versions do not match the signed release."
    media="$(as mediamtx "$slot/bin/mediamtx" --version)"
    [[ "$media" == v1.21.4 || "$media" == 1.21.4 ]] || die "MediaMTX executable is not the pinned version."
}

gateway_check() {
    local slot="$1"
    # Restrict the canonical native profile; existing alternate profiles are
    # not silently changed or adopted.
    awk '
      /^[[:space:]]*apiAddress[[:space:]]*:/ { a++; if ($0 ~ /^apiAddress:[[:space:]]+127\.0\.0\.1:9997([[:space:]]*(#.*)?)?$/) ao++ }
      /^[[:space:]]*authMethod[[:space:]]*:/ { m++; if ($0 ~ /^authMethod:[[:space:]]+http([[:space:]]*(#.*)?)?$/) mo++ }
      /^[[:space:]]*authHTTPAddress[[:space:]]*:/ { h++; if ($0 ~ /^authHTTPAddress:[[:space:]]+http:\/\/127\.0\.0\.1:8080\/internal\/mediamtx\/auth([[:space:]]*(#.*)?)?$/) ho++ }
      END { exit !(a == 1 && ao == 1 && m == 1 && mo == 1 && h == 1 && ho == 1) }
    ' "$gateway/mediamtx.yml" || die "Gateway Control API and HTTP authorization must use the native loopback profile."
    if exists "$gateway/mediamtx.env"; then
        release_protected "$gateway/mediamtx.env" || die "Unsafe MediaMTX environment."
        if grep -Eq '^[[:space:]]*MTX_(API|AUTH)' "$gateway/mediamtx.env"; then
            die "MediaMTX authorization or API environment overrides require offline review."
        fi
    fi
    as mediamtx "$slot/bin/mediamtx" "--validate-conf=$gateway/mediamtx.yml" >/dev/null 2>&1 ||
        die "MediaMTX configuration validation failed."
}

free_for_checkpoint() {
    local need free
    need="$(du -sB1 -- "$data" "$guard" "$config" "$gateway" | awk '{sum+=$1} END {printf "%.0f\n", sum+32*1024*1024}')"
    free="$(df -PB1 -- "$backups" | awk 'NR==2 {print $4}')"
    [[ "$free" =~ ^[0-9]+$ && "$need" =~ ^[0-9]+$ && "$free" -ge "$need" ]] ||
        die "Insufficient space for a recoverable checkpoint."
    printf 'CHECKPOINT_SPACE_NEEDED_BYTES=%s\n' "$need"
}

backup_name() {
    [[ "$1" =~ ^checkpoint\.[A-Za-z0-9]{8}$ ]] || die "Invalid checkpoint name."
    release_protected "$backups/$1" && [[ "$(stat -c '%a' -- "$backups/$1")" == 700 ]] ||
        die "Checkpoint does not exist or is not private."
    printf '%s\n' "$backups/$1"
}

take_checkpoint() {
    local admin="$1" old="$2" dest name path release_manifest="" supervisor
    free_for_checkpoint
    as livedock "$admin" native seal-db "$data/livedock.db"
    "$admin" native check-trees "$data" "$guard" "$config" "$gateway"
    dest="$(mktemp -d "$backups/.pending.XXXXXXXX")"
    name="checkpoint.${dest##*.}"
    cp -a -- "$data" "$dest/data"
    cp -a -- "$guard" "$dest/watchdog"
    cp -a -- "$gateway" "$dest/gateway-config"
    mkdir -m 0700 "$dest/server-config" "$dest/system"
    for path in "$config/"* "$config/".[^.]*; do
        if ! exists "$path" || [[ "$path" == "$config/trust" || "${path##*/}" == .restore.* ]]; then continue; fi
        cp -a -- "$path" "$dest/server-config/"
    done
    for path in "$units/"{livedock-server.service,livedock-watchdog.service,livedock-watchdog-apply.path,livedock-watchdog-apply.service,mediamtx.service} \
        "$units/"{livedock-server.service.d,livedock-watchdog.service.d,livedock-watchdog-apply.path.d,livedock-watchdog-apply.service.d,mediamtx.service.d} \
        /etc/tmpfiles.d/livedock-watchdog.conf /etc/logrotate.d/livedock /etc/logrotate.d/mediamtx; do
        if exists "$path"; then
            "$admin" native check-trees "$path"
            release_snapshot_path "$path" "$dest/system"
        fi
    done
    if [[ -f "$prefix/sources/$old/release-manifest.json" ]]; then
        release_manifest="$prefix/sources/$old/release-manifest.json"
        cp -a -- "$release_manifest" "$prefix/sources/$old/release-manifest.json.ed25519.sig" "$dest/"
    fi
    supervisor="$("$prefix/livedock-watchdog" version)"
    "$admin" native checkpoint-create "$dest" "$old" "$supervisor" 1.21.4 "$release_manifest"
    "$admin" native checkpoint-verify "$dest" "" "$release_manifest" >/dev/null
    sync -f -- "$dest"
    mv -T -- "$dest" "$backups/$name"
    sync -f -- "$backups"
    last_checkpoint="$name"
    printf 'CHECKPOINT=%s\n' "$name"
}

stop_services() {
    systemctl stop "$media_unit"
    systemctl stop "$server_unit" "$watch_unit"
    systemctl stop "$apply_path" "$apply_unit"
}

begin_transaction() {
    active_transaction=yes
    rm -f -- "$run/media-check"
    durable_record "$journal" "$1" "$2" "$3" "$4"
    systemctl daemon-reload
}

finish_transaction() {
    rm -f -- "$journal"
    sync -f -- "$prefix"
    rm -f -- "$run/media-check"
    active_transaction=no
}

cleanup() {
    local status=$?
    if [[ -n "$stage_tmp" ]]; then rm -rf -- "$stage_tmp"; fi
    if [[ "$active_transaction" == yes ]]; then
        rm -f -- "$run/media-check"
        systemctl stop "$media_unit" || :
        if [[ -n "$restore_recovery" ]]; then
            durable_record "$restore_hold" "$restore_recovery" no
            stop_services || :
            printf 'Restore recovery: sudo livedock-backup restore %s\n' "$restore_recovery" >&2
        fi
        printf '%s\n' "Operation incomplete. Deployment journal retained. Do not clear containment or restore an old database." >&2
    fi
    exit "$status"
}

start_checked() {
    local slot="$1" media="$2"
    # One explicitly confirmed maintenance start, independent of the
    # automatic restart budget. The normal systemd limits remain in force.
    # Clearing a failed state is best effort: a condition-failed media unit can
    # be absent from the manager's loaded set (systemd 261), and the start
    # below reports a real failure.
    systemctl reset-failed "$server_unit" "$watch_unit" "$media_unit" 2>/dev/null || :
    systemctl start "$server_unit"
    is_active "$server_unit" || die "LiveDock Server did not become active."
    systemctl start "$apply_path" "$watch_unit"
    if exists "$guard/containment" || exists "$guard/containment-state.json"; then
        "$slot/bin/livedock-watchdog" ready contained
        [[ "$(systemctl show -p ActiveState --value "$media_unit")" == inactive ||
           "$(systemctl show -p ActiveState --value "$media_unit")" == failed ]] ||
            die "Media still active during containment."
        media=contained
    else
        "$slot/bin/livedock-watchdog" ready clear
    fi
    state_modes
    as livedock "$slot/bin/livedock-admin" native check-db "$data" "$config/master.key"
    if [[ "$media" == on ]]; then
        # Volatile permit allows the supervised readiness trial while the
        # persistent boot gate stays closed if power fails before commit.
        : > "$run/media-check"
        systemctl start "$media_unit"
        is_active "$media_unit" || die "MediaMTX did not become active."
        config_check "$slot" control
        local response api_listeners
        response="$(curl --noproxy '*' --silent --show-error --max-time 3 --output /dev/null --write-out '%{http_code}' http://127.0.0.1:9997/v3/info)"
        [[ "$response" == 401 || "$response" == 403 ]] || die "The Control API accepts unauthenticated requests."
        api_listeners="$(ss -H -ltn 'sport = :9997' | awk '{print $4}')"
        [[ "$api_listeners" == 127.0.0.1:9997 ]] || die "MediaMTX Control API is not loopback-only."
        "$slot/bin/livedock-watchdog" ready clear
        printf 'MEDIAMTX=active CONTROL_API=authenticated WATCHDOG=clear\n'
    else
        printf 'MEDIAMTX=stopped WATCHDOG=%s\n' "$media"
    fi
}

apply_checkpoint() {
    local checkpoint="$1" slot="$2" admin="$3" stage_data stage_config stage_gateway file
    stage_data="$(mktemp -d /var/lib/.livedock-restore.XXXXXXXX)"
    stage_config="$(mktemp -d "$config/.restore.XXXXXXXX")"
    stage_gateway="$(mktemp -d /etc/.livedock-gateway.XXXXXXXX)"
    printf 'RESTORE_PREVIOUS=%s,%s,%s\n' "$stage_data" "$stage_config" "$stage_gateway"
    mkdir -m 0700 "$stage_config/new" "$stage_config/previous"
    cp -a -- "$checkpoint/data" "$stage_data/new"
    cp -a -- "$checkpoint/server-config/." "$stage_config/new/"
    cp -a -- "$checkpoint/gateway-config" "$stage_gateway/new"
    sync -f -- "$stage_data"
    sync -f -- "$stage_gateway"
    if exists "$data"; then mv -T -- "$data" "$stage_data/previous"; fi
    mv -T -- "$stage_data/new" "$data"
    for file in "$config/"* "$config/".[^.]*; do
        if ! exists "$file" || [[ "${file##*/}" == trust || "${file##*/}" == .restore.* ]]; then continue; fi
        mv -T -- "$file" "$stage_config/previous/${file##*/}"
    done
    for file in "$stage_config/new/"* "$stage_config/new/".[^.]*; do
        if ! exists "$file" || [[ "${file##*/}" == trust ||
            "${file##*/}" == .restore.* ]]; then continue; fi
        mv -T -- "$file" "$config/${file##*/}"
    done
    if exists "$gateway"; then mv -T -- "$gateway" "$stage_gateway/previous"; fi
    mv -T -- "$stage_gateway/new" "$gateway"
    sync -f -- "$config"
    sync -f -- /var/lib
    state_modes
    config_check "$slot" config
    gateway_check "$slot"
    as livedock "$admin" native check-db "$data" "$config/master.key"
}

sha256_file() {
    command -v sha256sum >/dev/null || die "sha256sum is required for restore recovery."
    sha256sum -- "$1" | awk '{print $1}'
}

restore_equivalence() {
    local checkpoint="$1" current="$2" admin="$3"
    local ref="$prefix/sources/$current/release-manifest.json"
    as livedock "$admin" native seal-db "$data/livedock.db" &&
        "$admin" native checkpoint-verify "$checkpoint" "$data" "$ref" >/dev/null &&
        diff -qr --no-dereference --exclude=trust --exclude='.restore.*' "$checkpoint/server-config" "$config" >/dev/null &&
        diff -qr --no-dereference "$checkpoint/gateway-config" "$gateway" >/dev/null
}

record_restore() {
    local saved="$1" safe="$2" media="$3" current="$4" phase=offline-review digest
    if [[ "$safe" == yes ]]; then phase=verified; fi
    digest="$(sha256_file "$backups/$saved/checkpoint.json")"
    rm -f -- "$run/media-check"
    durable_record "$journal" restore "$current" "$current" "$phase" "$saved" "$digest" "$media"
    restore_recovery="$saved"
    active_transaction=yes
    durable_record "$restore_hold" "$saved" "$([[ "$phase" == verified ]] && printf yes || printf no)"
    systemctl daemon-reload
}

restore_checkpoint() {
    local checkpoint="$1" slot="$2" admin="$3" media="$4" safe="$5"
    apply_checkpoint "$checkpoint" "$slot" "$admin"
    if [[ "$safe" != yes ]]; then
        printf '%s\n' "Both Server and media remain stopped. Review later authorizations and VersionCode history before recovering the recorded pre-restore checkpoint."
        return 2
    fi
    rm -f -- "$restore_hold"
    sync -f -- "$prefix"
    start_checked "$slot" "$media"
}

recover_restore() {
    local checkpoint="$1" slot="$2" admin="$3" current="$4" record digest expected media phase
    release_protected "$journal" && [[ -f "$journal" && -f "$prefix/.active" && "$(cat "$prefix/.active")" == "$current" ]] ||
        die "No protected restore journal for this release."
    record="$(release_restore_record "$journal" "$current" "${checkpoint##*/}")" ||
        die "Use the pre-restore checkpoint recorded in the restore journal."
    read -r expected media phase <<< "$record"
    digest="$(sha256_file "$checkpoint/checkpoint.json")"
    [[ "$digest" == "$expected" ]] || die "Pre-restore checkpoint manifest changed."
    local ref="$prefix/sources/$current/release-manifest.json"
    [[ "$("$admin" native checkpoint-verify "$checkpoint" "" "$ref")" == "$current" ]] ||
        die "Pre-restore checkpoint does not match the active signed release."
    if [[ "$phase" == offline-review ]]; then
        confirm "Discard the held database and recover the verified pre-restore state after offline review?"
    else
        confirm "Recover the verified pre-restore state from the interrupted restore?"
    fi
    restore_recovery="${checkpoint##*/}"
    active_transaction=yes
    durable_record "$restore_hold" "$restore_recovery" no
    rm -f -- "$run/media-check"
    stop_services
    apply_checkpoint "$checkpoint" "$slot" "$admin"
    rm -f -- "$restore_hold"
    sync -f -- "$prefix"
    start_checked "$slot" "$media"
    finish_transaction
    printf 'RESTORE_RECOVERED=%s\n' "$restore_recovery"
}

maintenance() {
    local action="${1:-}" old slot admin media=off cp="" quarantine="" saved safe
    old="$(current_version)" || die "No coordinated release."
    slot="$prefix/releases/$old"
    admin="$slot/bin/livedock-admin"
    release_protected "$admin" && [[ -f "$slot/NATIVE.json" ]] || die "A coordinated native release is required."
    if [[ "$action" == verify ]]; then
        [[ $# == 2 ]] || die "Usage: livedock-backup verify CHECKPOINT."
        cp="$(backup_name "$2")"
        "$admin" native checkpoint-verify "$cp" "" ""
        printf 'CHECKPOINT_VERIFIED=yes\n'
        return
    fi
    if exists "$journal" || exists "$restore_hold"; then
        [[ "$action" == restore && $# == 2 ]] || die "Resolve pending deployment or restore first."
        recover_restore "$(backup_name "$2")" "$slot" "$admin" "$old"
        return
    fi
    assert_current_identity "$old"
    case "$action" in
        create) [[ $# == 1 ]] || die "Usage: livedock-backup create." ;;
        restore)
            [[ $# == 2 ]] || die "Usage: livedock-backup restore CHECKPOINT."
            cp="$(backup_name "$2")"
            [[ "$("$admin" native checkpoint-verify "$cp" "" "$prefix/sources/$old/release-manifest.json")" == "$old" ]] ||
                die "Checkpoint does not match the active signed release."
            ;;
        apk-diagnose|apk-quarantine) [[ $# == 1 ]] || die "Unexpected APK maintenance argument." ;;
        *) die "Usage: livedock-backup create | verify CHECKPOINT | restore CHECKPOINT | apk-diagnose | apk-quarantine" ;;
    esac
    state_modes
    free_for_checkpoint
    if is_active "$media_unit"; then media=on; fi
    confirm "This operation stops LiveDock services. Active requests may be interrupted."
    if [[ "$action" == restore ]]; then
        # Record a verified safety checkpoint before the restore journal. An
        # interruption while it is created leaves no gate and no data change.
        stop_services
        take_checkpoint "$admin" "$old"
        saved="$last_checkpoint"
        safe=no
        if restore_equivalence "$cp" "$old" "$admin"; then safe=yes; fi
        record_restore "$saved" "$safe" "$media" "$old"
        restore_checkpoint "$cp" "$slot" "$admin" "$media" "$safe"
        finish_transaction
        return
    fi
    begin_transaction "$action" "$old" "$old" stopped
    stop_services
    case "$action" in
        create) take_checkpoint "$admin" "$old" ;;
        apk-diagnose|apk-quarantine)
            "$admin" native apk-inspect "$data" ""
            if [[ "$action" == apk-quarantine ]] && confirm_quarantine; then
                protected_dir /var/lib/.livedock-apk-quarantine 0700
                quarantine="$(mktemp -d /var/lib/.livedock-apk-quarantine/run.XXXXXXXX)"
                "$admin" native apk-inspect "$data" "$quarantine"
                printf 'APK_QUARANTINE=%s\n' "${quarantine##*/}"
            fi
            ;;
    esac
    start_checked "$slot" "$media"
    finish_transaction
}

confirm_quarantine() {
    local answer
    printf 'Quarantine only the unreferenced files above? Type YES to continue: ' >&2
    if read -r answer && [[ "$answer" == YES ]]; then return 0; fi
    printf 'Quarantine cancelled; restarting services.\n'
    return 1
}

release_linux "$bundle/native.sh"
[[ "/proc/$$/fd/9" -ef "$run/operation.lock" ]] || die "Use the independently trusted release or backup command."
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP
action="${1:-}"
if [[ "$action" == backup ]]; then shift; maintenance "$@"; exit; fi
if [[ "$action" == uninstall && $# == 1 && "$bundle" == "$prefix/releases/"* && -f "$bundle/NATIVE.json" ]]; then
    [[ ! -e "$journal" && ! -e "$restore_hold" ]] || die "Resolve pending deployment or restore first."
    confirm "Stop and disable the coordinated services, leaving files, backups and containment in place?"
    stop_services
    systemctl disable "$media_unit" "$server_unit" "$watch_unit" "$apply_path"
    printf 'Services disabled. No data or configuration removed.\n'
    exit
fi
[[ $# == 3 ]] || die "Missing verified native staging input."
stage="$2"
target="$3"
[[ "$stage" == /var/lib/.livedock-stage.* && "$bundle" == "$stage/staged/payload" &&
    -f "$stage/staged/set/release-manifest.json.ed25519.sig" ]] || die "Use the verified release bootstrap."
version="$(cat "$bundle/BUNDLE_VERSION")"
known_version "$version" || die "Invalid bundle version."
[[ -z "$target" || "$target" == "$version" ]] || die "Retained release version mismatch."
old=""
fresh=no
if exists "$prefix/current"; then old="$(current_version)" || die "Unsafe current release."; fi
if [[ -z "$old" ]]; then fresh=yes; fi
if [[ "$action" == check ]]; then
    printf 'AVAILABLE=%s\n' "$version"
    if [[ -n "$old" ]]; then
        if ! exists "$journal"; then assert_current_identity "$old"; fi
        if [[ "$old" == "$version" ]]; then printf 'COMPATIBILITY=reinstall-same-version\n'
        elif version_order_ok "$old" "$version"; then printf 'COMPATIBILITY=upgrade-version\n'
        else die "Downgrade rejected; use rollback with a retained release."; fi
        state_modes
        printf 'WATCHDOG_STATUS:\n'
        "$prefix/livedock-watchdog" status -json=false | sed -E 's/ error=.*//'
        free_for_checkpoint
        # The reader never migrates the database. Execute as the service user
        # from a previously verified slot, not from the incoming package.
        if [[ -f "$prefix/releases/$old/NATIVE.json" ]]; then
            as livedock "$prefix/releases/$old/bin/livedock-admin" native check-db "$data" "$config/master.key"
            printf 'MIGRATION=none-required SCHEMA_CHECK=ok\n'
        else
            printf 'MIGRATION=legacy-schema-9-only SCHEMA_CHECK=required-at-adoption\n'
        fi
    else
        printf 'WATCHDOG=not-installed\nMIGRATION=initialize-schema-9\n'
    fi
    if exists "$journal"; then
        printf 'DEPLOYMENT=incomplete\n'
        if [[ "$(sed -n '1p' "$journal")" == restore ]]; then
            printf 'RESTORE_RECOVERY_CHECKPOINT=%s\n' "$(sed -n '5p' "$journal")"
        fi
    fi
    if exists "$restore_hold"; then printf 'RESTORE_REVIEW=required\n'; fi
    exit
fi

[[ ! -e "$restore_hold" && ! -L "$restore_hold" ]] || die "Offline restore review is required before activation."
operation="$action"
prior="${old:-none}"
next="$version"
case "$action" in
    recover)
        [[ -f "$journal" ]] && release_protected "$journal" || die "No protected interrupted deployment journal."
        operation="$(sed -n '1p' "$journal")"
        case "$operation" in
            restore) die "Interrupted restore needs offline review and recovery of retained directories." ;;
        esac
        prior="$(sed -n '2p' "$journal")"
        next="$(sed -n '3p' "$journal")"
        [[ "$prior" == none ]] || known_version "$prior" || die "Invalid prior version in deployment journal."
        known_version "$next" || die "Invalid target version in deployment journal."
        [[ "$version" == "$next" || "$version" == "$prior" ]] || die "Version is not in the deployment journal."
        if [[ "$prior" == none ]] && ! exists "$data/livedock.db"; then fresh=yes; fi
        ;;
    first|install|rollback)
        [[ ! -e "$journal" && ! -L "$journal" ]] || die "Interrupted deployment; use livedock-update recover."
        if [[ "$action" == first ]]; then
            [[ -z "$old" || "$old" == "$version" ]] || die "Use livedock-update install on an existing installation."
        elif [[ "$action" == rollback ]]; then
            [[ -n "$old" && "$old" != "$version" && -f "$prefix/.previous" &&
                "$(cat "$prefix/.previous")" == "$version" ]] || die "Not an eligible previous release."
        elif [[ -n "$old" && "$old" != "$version" ]]; then
            version_order_ok "$old" "$version" || die "Unapproved downgrade; use explicit rollback."
        fi
        ;;
    *) die "Unsupported deployment action." ;;
esac

if [[ "$fresh" == no ]]; then
    [[ -f "$prefix/.alpha-install" ]] && release_protected "$prefix/.alpha-install" || die "Unmanaged installation."
    if [[ "$action" != recover ]]; then assert_current_identity "$old"; fi
    state_modes
elif [[ "$action" != recover ]]; then
    for path in "$prefix" "$data" "$config" "$gateway" "$guard" /opt/mediamtx "$units/$server_unit" "$units/$media_unit"; do
        if exists "$path"; then die "An incomplete or unmanaged installation exists: $path"; fi
    done
fi

confirm "Apply signed native release $version (SQLite schema 9 only; current authorizations will be retained)?"
for command in openssl logrotate systemctl systemd-run systemd-tmpfiles ss curl flock getent useradd groupadd usermod runuser; do
    command -v "$command" >/dev/null || die "Missing native dependency: $command"
done
protected_dir "$prefix"
protected_dir "$backups" 0700
[[ "$(stat -c '%a' -- "$backups")" == 700 ]] || die "Backup directory must be private."
stage_release
slot="$prefix/releases/$version"
admin="$slot/bin/livedock-admin"
if [[ "$fresh" == no ]]; then
    component_versions "$slot" "$version"
    config_check "$slot" config
    gateway_check "$slot"
    as livedock "$admin" native check-db "$data" "$config/master.key"
    free_for_checkpoint
fi
gates
begin_transaction "$operation" "$prior" "$next" prepared
if [[ "$fresh" == no ]]; then
    stop_services
    if [[ "$action" != recover ]]; then take_checkpoint "$admin" "$old"; fi
else
    prepare_host
    component_versions "$slot" "$version"
fi
if [[ "$fresh" == no ]]; then trust_install; fi
durable_record "$journal" "$operation" "$prior" "$next" activating
apply_slot "$slot"
if [[ "$fresh" == yes ]] && ! exists "$guard/installed"; then
    for path in "$guard/state.json" "$guard/containment" "$guard/containment-state.json"; do
        if exists "$path"; then die "Watchdog state already exists; initialization would be unsafe."; fi
    done
    "$slot/bin/livedock-watchdog" init
fi
if [[ ! -e "$prefix/.alpha-install" ]]; then durable_record "$prefix/.alpha-install" coordinated; fi
state_modes
config_check "$slot" config
gateway_check "$slot"
start_checked "$slot" on
systemctl enable "$media_unit" >/dev/null
if [[ "$operation" == install && "$version" == "$next" && "$prior" != "$version" &&
      "$prior" != none && -d "$prefix/sources/$prior" ]]; then
    durable_record "$prefix/.previous" "$prior"
fi
durable_record "$prefix/.active" "$version"
finish_transaction
printf 'DEPLOYED=%s\n' "$version"
