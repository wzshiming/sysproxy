package main

import (
	"bytes"
	"strings"
	"testing"
)

// These calls all stop before any setting of the system is read or changed.
func TestRun(t *testing.T) {
	const usageLine = "Usage:"
	tests := []struct {
		args string
		exit int
		// stdout and stderr are texts the outputs must contain; "" means
		// the output must be empty.
		stdout string
		stderr string
		// quiet says that the usage text must not be printed.
		quiet bool
	}{
		{args: "", exit: exitUsage, stderr: usageLine},
		{args: "-h", exit: exitOK, stdout: usageLine},
		{args: "--help", exit: exitOK, stdout: usageLine},
		{args: "help", exit: exitOK, stdout: "sysproxy no_proxy on 127.0.0.1,[::]"},
		{args: "socks get", exit: exitUsage, stderr: `unsupported setting "socks"`},
		{args: "http", exit: exitUsage, stderr: "http needs one of on, off and get"},
		{args: "http frob", exit: exitUsage, stderr: `unsupported option "frob"`},
		{args: "http on", exit: exitUsage, stderr: "http on needs one value"},
		{args: "http on a:1 b:2", exit: exitUsage, stderr: "http on needs one value"},
		{args: "pac off now", exit: exitUsage, stderr: "pac off takes no value"},
		{args: "pac get it", exit: exitUsage, stderr: "pac get takes no value"},
		// A failure of the setting itself is reported without the usage text.
		{args: "http on not-an-address", exit: exitFailed, stderr: "invalid proxy address", quiet: true},
		{args: "https on 127.0.0.1:0", exit: exitFailed, stderr: "invalid proxy address", quiet: true},
	}
	for _, test := range tests {
		var stdout, stderr bytes.Buffer
		exit := run("sysproxy", strings.Fields(test.args), &stdout, &stderr)
		if exit != test.exit {
			t.Errorf("sysproxy %s: exit status %d, want %d", test.args, exit, test.exit)
		}
		for name, output := range map[string][2]string{
			"stdout": {stdout.String(), test.stdout},
			"stderr": {stderr.String(), test.stderr},
		} {
			got, want := output[0], output[1]
			if want == "" && got != "" {
				t.Errorf("sysproxy %s: unexpected %s:\n%s", test.args, name, got)
			}
			if !strings.Contains(got, want) {
				t.Errorf("sysproxy %s: %s lacks %q:\n%s", test.args, name, want, got)
			}
		}
		if test.quiet && strings.Contains(stderr.String(), usageLine) {
			t.Errorf("sysproxy %s: printed the usage text:\n%s", test.args, stderr.String())
		}
	}
}
