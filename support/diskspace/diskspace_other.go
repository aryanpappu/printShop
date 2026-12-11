//go:build !linux && !darwin

package diskspace

import "errors"

// Free can't read free space on this platform, so callers skip the check.
func Free(string) (uint64, error) {
	return 0, errors.New("diskspace: not supported on this platform")
}
