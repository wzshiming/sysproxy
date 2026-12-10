package sysproxy

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// command runs a native tool and returns what it wrote to standard output,
// without the surrounding white space. Standard error is kept apart, so a
// warning from the tool never ends up in a value this package parses; it is
// reported only when the tool fails.
func command(name string, arg ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	c := exec.Command(name, arg...)
	c.Stdout = &stdout
	c.Stderr = &stderr
	hideWindow(c)
	if err := c.Run(); err != nil {
		line := strings.Join(append([]string{name}, arg...), " ")
		// Most tools explain a failure on standard error; networksetup uses
		// standard output.
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			return "", fmt.Errorf("sysproxy: %s: %w", line, err)
		}
		return "", fmt.Errorf("sysproxy: %s: %w: %s", line, err, msg)
	}
	return strings.TrimSpace(stdout.String()), nil
}
