package sysproxy

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func command(name string, arg ...string) (string, error) {
	out, _, err := commandStderr(name, arg...)
	return out, err
}

// commandStderr runs a tool like command, and also returns what it wrote to
// standard error when it succeeded, for a tool that reports some failures
// there without failing.
func commandStderr(name string, arg ...string) (string, string, error) {
	ctx := context.Background()
	if CommandTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, CommandTimeout)
		defer cancel()
	}
	c := exec.CommandContext(ctx, name, arg...)
	c.SysProcAttr = sysProcAttr()
	// Standard error is kept apart, so that a warning of the tool never ends
	// up in a value that is parsed.
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	err := c.Run()
	if err != nil {
		line := strings.Join(append([]string{name}, arg...), " ")
		if ctx.Err() == context.DeadlineExceeded {
			return "", "", fmt.Errorf("%q: timed out after %s", line, CommandTimeout)
		}
		// Most tools explain a failure on standard error, networksetup on
		// standard output.
		out := stderr.Bytes()
		if len(bytes.TrimSpace(out)) == 0 {
			out = stdout.Bytes()
		}
		return "", "", fmt.Errorf("%q: %w: %q", line, err, out)
	}
	return strings.TrimSpace(stdout.String()), stderr.String(), nil
}
