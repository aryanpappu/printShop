//go:build unix

package office

import (
	"os/exec"
	"syscall"
)

// isolate starts LibreOffice in a process group of its own and, when the
// conversion is cancelled or times out, kills the whole group: soffice
// starts a second process (soffice.bin) that would otherwise keep running.
func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}

		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
