package spireconfig

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Use a stable lock file because the config itself is replaced on each write.
func lockConfigDir(dir string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(dir, ".spire_config.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &windows.Overlapped{}); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
