//go:build !windows
// +build !windows

package sysproxy

import (
	"strings"
	"testing"
	"time"
)

func TestCommandTimeout(t *testing.T) {
	old := CommandTimeout
	t.Cleanup(func() { CommandTimeout = old })

	CommandTimeout = 100 * time.Millisecond
	start := time.Now()
	_, err := command("sleep", "5")
	if err == nil || !strings.Contains(err.Error(), "timed out after 100ms") {
		t.Fatalf("command failed with %v, want a timeout", err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("command returned after %s", d)
	}

	// A command that ends in time is not affected.
	out, err := command("echo", "done")
	if err != nil || out != "done" {
		t.Fatalf("command() = %q, %v", out, err)
	}

	// Zero means no limit.
	CommandTimeout = 0
	out, err = command("sh", "-c", "sleep 0.2; echo done")
	if err != nil || out != "done" {
		t.Fatalf("command() = %q, %v", out, err)
	}
}
