//go:build linux || darwin

// Package diskspace reads how much room is left on a disk.
package diskspace

import "syscall"

// Free returns the bytes an unprivileged process may still write on the
// file system that holds path.
func Free(path string) (uint64, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0, err
	}

	return uint64(stat.Bavail) * uint64(stat.Bsize), nil
}
