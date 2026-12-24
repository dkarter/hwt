package worktree

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// LockSession serializes session ownership changes with worktree removal.
func LockSession(gitDir string) (*os.File, error) {
	path := filepath.Join(gitDir, "hwt-session.lock")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX); err != nil {
		file.Close()
		return nil, err
	}
	// A waiter can acquire the old inode after remove deleted the metadata.
	locked, lockErr := file.Stat()
	current, pathErr := os.Stat(path)
	if lockErr != nil || pathErr != nil || !os.SameFile(locked, current) {
		file.Close()
		return nil, fmt.Errorf("worktree session lock changed at %s; retry", path)
	}
	return file, nil
}
