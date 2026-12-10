package sysproxy

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps a console window from flashing up when a program without
// a console of its own runs the command.
func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
