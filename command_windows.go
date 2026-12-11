package sysproxy

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

func command(name string, arg ...string) (string, error) {
	c := exec.Command(name, arg...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	// Standard error is kept apart, so that a warning of the tool never ends
	// up in a value that is parsed.
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	err := c.Run()
	if err != nil {
		// Most tools explain a failure on standard error, networksetup on
		// standard output.
		out := stderr.Bytes()
		if len(bytes.TrimSpace(out)) == 0 {
			out = stdout.Bytes()
		}
		return "", fmt.Errorf("%q: %w: %q", strings.Join(append([]string{name}, arg...), " "), err, out)
	}
	return strings.TrimSpace(stdout.String()), nil
}
