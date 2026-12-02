package watchdog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrStateMissing = errors.New("watchdog state is missing")
	ErrStateInvalid = errors.New("watchdog state is invalid")
	ErrNotInstalled = errors.New("watchdog is not installed")
)

type ContainmentLock struct {
	Schema        int       `json:"schema"`
	HostID        string    `json:"host_id"`
	Since         time.Time `json:"since"`
	RequestID     string    `json:"request_id,omitempty"`
	StopConfirmed bool      `json:"stop_confirmed"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PersistentState struct {
	Schema           int       `json:"schema"`
	HostID           string    `json:"host_id"`
	Mode             string    `json:"mode"`
	ToleranceSeconds int       `json:"tolerance_seconds"`
	Reason           string    `json:"reason,omitempty"`
	ContainmentSince time.Time `json:"containment_since,omitempty"`
	LastTrigger      time.Time `json:"last_trigger,omitempty"`
	TriggerOldest    time.Time `json:"trigger_oldest,omitempty"`
	EffectiveOldest  time.Time `json:"effective_oldest,omitempty"`
	MaxAgeSeconds    int64     `json:"max_age_seconds,omitempty"`
	StopConfirmed    bool      `json:"stop_confirmed,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (s PersistentState) validate(hostID string, tolerance time.Duration) error {
	if s.Schema != stateSchema {
		return fmt.Errorf("%w: unsupported schema", ErrStateInvalid)
	}
	if s.HostID == "" || s.HostID != hostID {
		return fmt.Errorf("%w: host identity mismatch", ErrStateInvalid)
	}
	if s.ToleranceSeconds < int(minTolerance/time.Second) ||
		s.ToleranceSeconds > int(maxTolerance/time.Second) {
		return fmt.Errorf("%w: tolerance outside bounds", ErrStateInvalid)
	}
	switch s.Mode {
	case "clear", "contained":
	default:
		return fmt.Errorf("%w: unknown mode", ErrStateInvalid)
	}
	if s.Mode == "contained" && s.ContainmentSince.IsZero() {
		return fmt.Errorf("%w: containment lacks a start time", ErrStateInvalid)
	}
	return nil
}

func HostID() (string, error) { return hostIdentity() }

func hostIdentity() (string, error) {
	var data []byte
	var err error
	for _, path := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
		data, err = os.ReadFile(path)
		if err == nil && strings.TrimSpace(string(data)) != "" {
			break
		}
	}
	if err != nil || strings.TrimSpace(string(data)) == "" {
		return "", errors.New("host machine identity is unavailable")
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(string(data)) + "\n" + Unit))
	return hex.EncodeToString(sum[:]), nil
}

func readJSONFile(path string, value any, limit int64) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("not a regular file")
	}
	if info.Size() > limit {
		return errors.New("file exceeds size limit")
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return errors.New("file changed while opening")
	}
	decoder := json.NewDecoder(io.LimitReader(file, limit+1))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("trailing data")
	}
	return nil
}

func (c Config) LoadState(hostID string, tolerance time.Duration) (PersistentState, error) {
	var state PersistentState
	if err := readJSONFile(c.StatePath(), &state, 64*1024); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return PersistentState{}, ErrStateMissing
		}
		return PersistentState{}, fmt.Errorf("%w: %v", ErrStateInvalid, err)
	}
	if err := state.validate(hostID, tolerance); err != nil {
		return PersistentState{}, err
	}
	return state, nil
}

func (c Config) SaveState(state PersistentState) error {
	state.Schema = stateSchema
	state.UpdatedAt = time.Now().UTC()
	if err := writeJSONAtomic(c.StatePath(), state, 0o644); err != nil {
		return err
	}
	return chownServiceUser(c.StatePath())
}

func (c Config) Installed() bool {
	info, err := os.Lstat(c.InstalledPath())
	return err == nil && info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0
}

func (c Config) ReadInstallMarker() (string, error) {
	info, err := os.Lstat(c.InstalledPath())
	if err != nil {
		return "", ErrNotInstalled
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() > 256 {
		return "", ErrNotInstalled
	}
	data, err := os.ReadFile(c.InstalledPath())
	if err != nil {
		return "", ErrNotInstalled
	}
	return strings.TrimSpace(string(data)), nil
}

func (c Config) WriteInstallMarker(version string) error {
	if c.Installed() {
		return errors.New("watchdog is already installed")
	}
	return writeFileAtomic(c.InstalledPath(), []byte(version+"\n"), 0o644)
}

func (c Config) LockPath() string { return filepath.Join(c.StateDir, "containment-state.json") }

func (c Config) LoadLock(hostID string) (ContainmentLock, error) {
	var lock ContainmentLock
	if err := readJSONFile(c.LockPath(), &lock, 64*1024); err != nil {
		return ContainmentLock{}, fmt.Errorf("read containment lock: %w", err)
	}
	if lock.Schema != stateSchema || lock.HostID != hostID || lock.Since.IsZero() {
		return ContainmentLock{}, errors.New("containment lock is invalid for this host")
	}
	return lock, nil
}

func (c Config) WriteLock(lock ContainmentLock) error {
	lock.Schema = stateSchema
	lock.UpdatedAt = time.Now().UTC()
	return writeJSONAtomic(c.LockPath(), lock, 0o644)
}

func (c Config) RemoveLock() error {
	if err := os.Remove(c.LockPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return c.RemoveMarker()
}

func (c Config) MarkerExists() bool {
	info, err := os.Lstat(c.MarkerPath())
	return err == nil && info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0
}

func (c Config) WriteMarker(state PersistentState) error {
	return c.WriteMarkerSince(state.ContainmentSince)
}

func (c Config) WriteMarkerSince(since time.Time) error {
	payload, err := json.Marshal(struct {
		Schema int    `json:"schema"`
		Since  string `json:"since"`
	}{Schema: stateSchema, Since: since.UTC().Format(time.RFC3339)})
	if err != nil {
		return err
	}
	return writeFileAtomic(c.MarkerPath(), append(payload, '\n'), 0o644)
}

func (c Config) RemoveMarker() error {
	err := os.Remove(c.MarkerPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func writeJSONAtomic(path string, value any, mode os.FileMode) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(payload, '\n'), mode)
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if err := temp.Chmod(mode); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	directory, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}

func chownServiceUser(path string) error {
	if os.Geteuid() != 0 {
		return nil
	}
	uid, gid, err := lookupServiceUser()
	if err != nil {
		return nil
	}
	return os.Chown(path, uid, gid)
}
