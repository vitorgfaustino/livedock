package watchdog

import (
	"errors"
	"os"
	"os/user"
	"strconv"
	"time"
)

type Status struct {
	Schema           int        `json:"schema"`
	Watchdog         string     `json:"watchdog"`
	PID              int        `json:"pid"`
	HostID           string     `json:"host_id"`
	Mode             string     `json:"mode"`
	ToleranceSeconds int        `json:"tolerance_seconds"`
	CriticalPending  int        `json:"critical_pending"`
	RoutinePending   int        `json:"routine_pending"`
	OldestCritical   *time.Time `json:"oldest_critical,omitempty"`
	OldestAgeSeconds float64    `json:"oldest_age_seconds,omitempty"`
	LastCheck        time.Time  `json:"last_check"`
	LastTrigger      *time.Time `json:"last_trigger,omitempty"`
	ContainmentSince *time.Time `json:"containment_since,omitempty"`
	StopConfirmed    bool       `json:"stop_confirmed"`
	LockPresent      bool       `json:"lock_present"`
	LockValid        bool       `json:"lock_valid"`
	ManualResume     bool       `json:"manual_resume_required"`
	StateValid       bool       `json:"state_valid"`
	LastError        string     `json:"last_error,omitempty"`
	Reason           string     `json:"reason,omitempty"`
}

func (s Status) Stale(now time.Time) bool {
	return s.LastCheck.IsZero() || now.Before(s.LastCheck.Add(-5*time.Second)) ||
		now.Sub(s.LastCheck) > StatusStaleAfter
}

func (c Config) SaveStatus(status Status) error {
	status.Schema = statusSchema
	return writeJSONAtomic(c.StatusPath(), status, 0o644)
}

func (c Config) LoadStatus() (Status, error) {
	var status Status
	if err := readJSONFile(c.StatusPath(), &status, 64*1024); err != nil {
		return Status{}, err
	}
	if status.Schema != statusSchema || status.Watchdog != "running" {
		return Status{}, errors.New("invalid watchdog status")
	}
	if status.Mode != "clear" && status.Mode != "contained" {
		return Status{}, errors.New("invalid watchdog mode")
	}
	if status.ToleranceSeconds < int(minTolerance/time.Second) ||
		status.ToleranceSeconds > int(maxTolerance/time.Second) {
		return Status{}, errors.New("invalid watchdog tolerance")
	}
	return status, nil
}

func lookupServiceUser() (int, int, error) {
	account, err := user.Lookup("livedock-watchdog")
	if err != nil {
		return 0, 0, err
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return 0, 0, err
	}
	gid, err := strconv.Atoi(account.Gid)
	if err != nil {
		return 0, 0, err
	}
	return uid, gid, nil
}

func ensureLocalDirectory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("watchdog path is not a directory")
	}
	if info.Mode().Perm()&0o002 != 0 {
		return errors.New("watchdog directory is world-writable")
	}
	return nil
}
