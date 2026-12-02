package nativeops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"time"

	"github.com/livedock/livedock/server/internal/watchdog"
	"golang.org/x/sys/unix"
)

const checkpointManifest = "checkpoint.json"

type entry struct {
	Mode   os.FileMode `json:"mode"`
	UID    uint32      `json:"uid"`
	GID    uint32      `json:"gid"`
	Bytes  int64       `json:"size_bytes,omitempty"`
	SHA256 string      `json:"sha256,omitempty"`
}

type checkpoint struct {
	Format      int              `json:"format"`
	HostID      string           `json:"installation"`
	Created     time.Time        `json:"created_at"`
	Release     string           `json:"release"`
	Server      string           `json:"server"`
	Watchdog    string           `json:"watchdog"`
	MediaMTX    string           `json:"mediamtx"`
	ReleaseHash string           `json:"release_manifest_sha256,omitempty"`
	Schema      int              `json:"sqlite_schema"`
	Integrity   string           `json:"sqlite_integrity"`
	Contained   bool             `json:"contained"`
	Files       map[string]entry `json:"files"`
}

func CreateCheckpoint(ctx context.Context, root, version, supervisor, media, releaseManifest string) error {
	host, err := watchdog.HostID()
	if err != nil {
		return err
	}
	return createCheckpoint(ctx, root, version, supervisor, media, releaseManifest, host, 0)
}

func createCheckpoint(ctx context.Context, root, version, supervisor, media, releaseManifest, host string, markerOwner uint32) error {
	files, err := inventory(root)
	if err != nil {
		return err
	}
	for _, name := range []string{"data/livedock.db", "server-config/master.key", "server-config/server.env",
		"gateway-config/mediamtx.yml", "watchdog/installed", "watchdog/state.json"} {
		if f, ok := files[name]; !ok || f.SHA256 == "" {
			return errors.New("incomplete native checkpoint")
		}
	}
	_, marker := files["watchdog/containment"]
	_, lock := files["watchdog/containment-state.json"]
	if marker != lock {
		return errors.New("watchdog containment markers disagree")
	}
	for _, name := range []string{"installed", "containment", "containment-state.json"} {
		if file, ok := files["watchdog/"+name]; ok && (file.UID != markerOwner || file.Mode.Perm()&0o022 != 0 || file.SHA256 == "") {
			return errors.New("watchdog marker is not safe")
		}
	}
	cp := checkpoint{Format: 1, HostID: host, Created: time.Now().UTC(), Release: version, Server: version,
		Watchdog: supervisor, MediaMTX: media, Schema: Schema, Integrity: "ok", Contained: marker, Files: files}
	if releaseManifest != "" {
		_, cp.ReleaseHash, err = fingerprint(releaseManifest)
		if err != nil {
			return err
		}
	}
	if err := checkpointData(ctx, root); err != nil {
		return err
	}
	out, err := os.OpenFile(filepath.Join(root, checkpointManifest), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	return errors.Join(json.NewEncoder(out).Encode(cp), out.Sync(), out.Close())
}

func VerifyCheckpoint(ctx context.Context, root, liveData, releaseManifest string) (string, error) {
	host, err := watchdog.HostID()
	if err != nil {
		return "", err
	}
	return verifyCheckpoint(ctx, root, liveData, releaseManifest, host)
}

func verifyCheckpoint(ctx context.Context, root, liveData, releaseManifest, host string) (string, error) {
	name := filepath.Join(root, checkpointManifest)
	st, err := os.Lstat(name)
	if err != nil || !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > 8<<20 || st.Mode().Perm() != 0o600 {
		return "", errors.New("missing or invalid checkpoint manifest")
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}
	var cp checkpoint
	if err := json.Unmarshal(data, &cp); err != nil || cp.Format != 1 || cp.Schema != Schema || cp.Integrity != "ok" || cp.Created.IsZero() {
		return "", errors.New("unsupported checkpoint manifest")
	}
	if cp.HostID != host {
		return "", errors.New("checkpoint belongs to another installation")
	}
	files, err := inventory(root)
	if err != nil {
		return "", err
	}
	if !reflect.DeepEqual(files, cp.Files) {
		return "", errors.New("checkpoint inventory, checksum or ownership changed")
	}
	if err := checkpointData(ctx, root); err != nil {
		return "", err
	}
	if liveData != "" {
		same, err := sameDatabase(ctx, filepath.Join(liveData, "livedock.db"), filepath.Join(root, "data", "livedock.db"))
		if err != nil || !same {
			return "", errors.New("current authorizations and version history cannot be proven equal; do not start the checkpoint database")
		}
	}
	if releaseManifest != "" {
		_, hash, err := fingerprint(releaseManifest)
		if err != nil || hash == "" || hash != cp.ReleaseHash {
			return "", errors.New("signed release does not match the checkpoint")
		}
	}
	return cp.Release, nil
}

func checkpointData(ctx context.Context, root string) error {
	return CheckData(ctx, filepath.Join(root, "data"), filepath.Join(root, "server-config", "master.key"), true)
}

func inventory(root string) (map[string]entry, error) {
	result := map[string]entry{}
	err := filepath.WalkDir(root, func(name string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, name)
		if err != nil || strings.ContainsAny(rel, "\n\r\\") {
			return errors.New("invalid checkpoint path")
		}
		if rel == "." || rel == checkpointManifest {
			return nil
		}
		if len(result) >= 20000 {
			return errors.New("checkpoint exceeds file-count limit")
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		unixInfo, ok := info.Sys().(*syscall.Stat_t)
		if !ok || info.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 && !info.IsDir() {
			return errors.New("unsupported checkpoint file ownership or privileges")
		}
		item := entry{Mode: info.Mode(), UID: unixInfo.Uid, GID: unixInfo.Gid}
		if !info.IsDir() {
			st, hash, err := fingerprint(name)
			if err != nil {
				return err
			}
			item.SHA256, item.Bytes = hash, st.Size()
		}
		result[rel] = item
		return nil
	})
	return result, err
}

// CheckTrees rejects links and special files before copying stopped state.
func CheckTrees(roots []string) error {
	for _, root := range roots {
		st, err := os.Lstat(root)
		if err != nil {
			return err
		}
		fs := st.Sys().(*syscall.Stat_t).Dev
		err = filepath.WalkDir(root, func(name string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if info.Sys().(*syscall.Stat_t).Dev != fs {
				return errors.New("nested filesystem in checkpoint input")
			}
			if !info.IsDir() {
				return regular(name)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func regular(name string) error {
	info, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return fmt.Errorf("expected an unlinked regular file: %s", filepath.Base(name))
	}
	return nil
}

func fingerprint(name string) (os.FileInfo, string, error) {
	fd, err := unix.Open(name, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, "", err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return nil, "", errors.New("checkpoint member is not a standalone regular file")
	}
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil || n != info.Size() {
		return nil, "", errors.New("file changed during checkpoint inspection")
	}
	return info, hex.EncodeToString(h.Sum(nil)), nil
}
