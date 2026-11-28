//go:build !windows

package configfile

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// Share the directory lock used by scripts/init-spire-config.sh. Closing releases it.
func LockDir(dir string) (*os.File, error) {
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

// An atomic rename replaces the inode. Retain the owner's and group's access.
func preserveOwner(tmp *os.File, original os.FileInfo) error {
	before := original.Sys().(*syscall.Stat_t)
	info, err := tmp.Stat()
	if err != nil {
		return err
	}
	after := info.Sys().(*syscall.Stat_t)
	if before.Uid == after.Uid && before.Gid == after.Gid {
		return nil
	}
	return tmp.Chown(int(before.Uid), int(before.Gid))
}
