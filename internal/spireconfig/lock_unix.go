//go:build !windows

package spireconfig

import (
	"os"

	"golang.org/x/sys/unix"
)

// Share the directory lock used by scripts/init-spire-config.sh. Closing releases it.
func lockConfigDir(dir string) (*os.File, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	for {
		err = unix.Flock(int(f.Fd()), unix.LOCK_EX)
		if err != unix.EINTR {
			break
		}
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
