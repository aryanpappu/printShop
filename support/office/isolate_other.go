//go:build !unix

package office

import "os/exec"

// isolate kills only the started process where process groups don't exist.
func isolate(*exec.Cmd) {}
