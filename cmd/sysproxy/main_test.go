package main

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/wzshiming/sysproxy"
)

// fakeSettings replaces the settings of the system with ones in memory for
// the length of the test, and returns the value of the one named fake.
func fakeSettings(t *testing.T) *string {
	t.Helper()
	oldSettings, oldOrder := settings, order
	t.Cleanup(func() { settings, order = oldSettings, oldOrder })

	value := new(string)
	settings = map[string]setting{
		"fake": {
			on: func(v string) error {
				if v == "bad" {
					return errors.New("bad value")
				}
				*value = v
				return nil
			},
			off: func() error {
				*value = ""
				return nil
			},
			get: func() (string, error) { return *value, nil },
		},
		"broken": {
			on:  func(string) error { return errors.New("broken on") },
			off: func() error { return errors.New("broken off") },
			get: func() (string, error) { return "", errors.New("broken get") },
		},
		"unsupported": {
			on:  func(string) error { return sysproxy.ErrUnsupported },
			off: func() error { return sysproxy.ErrUnsupported },
			get: func() (string, error) { return "", sysproxy.ErrUnsupported },
		},
	}
	order = []string{"fake", "unsupported"}
	return value
}

type result struct {
	code           int
	stdout, stderr string
}

func (r result) String() string {
	return fmt.Sprintf("exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
}

func runArgs(args ...string) result {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return result{code, stdout.String(), stderr.String()}
}

func TestRun(t *testing.T) {
	value := fakeSettings(t)

	if r := runArgs("fake", "on", "127.0.0.1:8080"); r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("on: %v", r)
	}
	if *value != "127.0.0.1:8080" {
		t.Fatalf("on set %q", *value)
	}
	if r := runArgs("fake", "get"); r.code != 0 || r.stdout != "127.0.0.1:8080\n" || r.stderr != "" {
		t.Fatalf("get: %v", r)
	}
	if r := runArgs("status"); r.code != 0 || r.stdout != "fake:     127.0.0.1:8080\nunsupported: (unsupported)\n" || r.stderr != "" {
		t.Fatalf("status: %v", r)
	}
	if r := runArgs("fake", "off"); r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("off: %v", r)
	}
	if *value != "" {
		t.Fatalf("off left %q", *value)
	}
	if r := runArgs("fake", "get"); r.code != 0 || r.stdout != "\n" {
		t.Fatalf("get after off: %v", r)
	}
	if r := runArgs("status"); r.code != 0 || !strings.HasPrefix(r.stdout, "fake:     (off)\n") {
		t.Fatalf("status after off: %v", r)
	}
}

func TestHelpAndVersion(t *testing.T) {
	fakeSettings(t)

	for _, arg := range []string{"help", "-h", "-help", "--help"} {
		if r := runArgs(arg); r.code != 0 || !strings.Contains(r.stdout, "Usage:") || r.stderr != "" {
			t.Errorf("%s: %v", arg, r)
		}
	}
	for _, arg := range []string{"version", "-version", "--version"} {
		if r := runArgs(arg); r.code != 0 || !strings.HasPrefix(r.stdout, name+" ") || r.stderr != "" {
			t.Errorf("%s: %v", arg, r)
		}
	}
}

// A wrong command line is reported with the usage and exit status 2.
func TestUsageErrors(t *testing.T) {
	fakeSettings(t)

	tests := []struct {
		args    []string
		message string
	}{
		{nil, ""},
		{[]string{"nope", "get"}, `unknown setting "nope"`},
		{[]string{"fake"}, "fake needs on, off or get"},
		{[]string{"fake", "toggle"}, `unknown option "toggle" of fake`},
		{[]string{"fake", "on"}, "fake on needs one value"},
		{[]string{"fake", "on", "a", "b"}, "fake on needs one value"},
		{[]string{"fake", "off", "a"}, "fake off takes no value"},
		{[]string{"fake", "get", "a"}, "fake get takes no value"},
		{[]string{"status", "a"}, "status takes no argument"},
	}
	for _, test := range tests {
		r := runArgs(test.args...)
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "Usage:") {
			t.Errorf("%q: %v", test.args, r)
		}
		if test.message != "" && !strings.HasPrefix(r.stderr, name+": "+test.message+"\n") {
			t.Errorf("%q: %q does not start with %q", test.args, r.stderr, test.message)
		}
	}
}

// A setting that fails is reported in one line, without the usage, and with
// exit status 1.
func TestFailures(t *testing.T) {
	fakeSettings(t)

	tests := []struct {
		args    []string
		message string
	}{
		{[]string{"fake", "on", "bad"}, "bad value"},
		{[]string{"broken", "on", "x"}, "broken on"},
		{[]string{"broken", "off"}, "broken off"},
		{[]string{"broken", "get"}, "broken get"},
		{[]string{"unsupported", "get"}, sysproxy.ErrUnsupported.Error()},
	}
	for _, test := range tests {
		r := runArgs(test.args...)
		want := name + ": " + test.message + "\n"
		if r.code != exitError || r.stdout != "" || r.stderr != want {
			t.Errorf("%q: %v, want stderr %q", test.args, r, want)
		}
	}

	// status goes on past a setting that fails.
	order = []string{"broken", "fake"}
	r := runArgs("status")
	if r.code != exitError || r.stdout != "fake:     (off)\n" || r.stderr != name+": broken: broken get\n" {
		t.Errorf("status: %v", r)
	}
}

// Each setting is in the usage and in the order of status, and has its
// three functions.
func TestSettings(t *testing.T) {
	var usage bytes.Buffer
	printUsage(&usage)
	if len(order) != len(settings) {
		t.Errorf("order has %d settings, settings %d", len(order), len(settings))
	}
	for _, key := range order {
		s, ok := settings[key]
		if !ok {
			t.Errorf("%s: in order, not in settings", key)
			continue
		}
		if s.on == nil || s.off == nil || s.get == nil {
			t.Errorf("%s: missing a function", key)
		}
		if !strings.Contains(usage.String(), key) {
			t.Errorf("usage has no %s", key)
		}
	}
}
