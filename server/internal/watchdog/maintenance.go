package watchdog

import (
	"errors"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// LockMaintenance serializes administrative resume with coordinated lifecycle
// operations. Automatic containment intentionally does not take this lock.
func LockMaintenance() (func(), error) {
	if os.Geteuid() != 0 {
		return nil, errors.New("manual resume requires root")
	}
	const lockDir = "/run/livedock-maintenance"
	if err := os.Mkdir(lockDir, 0o700); err != nil && !os.IsExist(err) {
		return nil, err
	}
	info, err := os.Lstat(lockDir)
	if err != nil || !info.IsDir() || info.Sys().(*syscall.Stat_t).Uid != 0 || info.Mode().Perm()&0o022 != 0 {
		return nil, errors.New("unsafe maintenance lock directory")
	}
	fd, err := unix.Open(lockDir+"/operation.lock", unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0o600)
	if err != nil {
		return nil, err
	}
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil || st.Mode&unix.S_IFMT != unix.S_IFREG ||
		st.Uid != 0 || st.Mode&0o022 != 0 || st.Nlink != 1 {
		unix.Close(fd)
		return nil, errors.New("unsafe maintenance lock file")
	}
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		unix.Close(fd)
		return nil, errors.New("another LiveDock maintenance operation is in progress")
	}
	release := func() { _ = unix.Close(fd) }
	for _, name := range []string{"/opt/livedock/.deployment", "/opt/livedock/.restore-review"} {
		if _, err := os.Lstat(name); !os.IsNotExist(err) {
			release()
			return nil, errors.New("deployment or restore review is pending; media resume refused")
		}
	}
	return release, nil
}
