package main

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"testing"
)

// fakeSettings replaces the settings of the system with one in memory, named
// fake, for the length of the test, and returns it.
func fakeSettings(t *testing.T) *string {
	t.Helper()
	old := settings
	t.Cleanup(func() { settings = old })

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
	}
	return value
}

type result struct {
	code           int
	stdout, stderr string
}

func runArgs(args ...string) result {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr, log.New(&stderr, "", 0))
	return result{code, stdout.String(), stderr.String()}
}

func TestRun(t *testing.T) {
	value := fakeSettings(t)

	if r := runArgs("fake", "on", "127.0.0.1:8080"); r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("on: %+v", r)
	}
	if *value != "127.0.0.1:8080" {
		t.Fatalf("on set %q", *value)
	}
	if r := runArgs("fake", "get"); r.code != 0 || r.stdout != "127.0.0.1:8080\n" || r.stderr != "" {
		t.Fatalf("get: %+v", r)
	}
	if r := runArgs("fake", "off"); r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("off: %+v", r)
	}
	if *value != "" {
		t.Fatalf("off left %q", *value)
	}
	if r := runArgs("fake", "get"); r.code != 0 || r.stdout != "\n" {
		t.Fatalf("get after off: %+v", r)
	}
}

func TestRunFailures(t *testing.T) {
	fakeSettings(t)

	tests := []struct {
		name string
		args []string
		// The message logged before the usage, if any.
		message string
	}{
		{name: "no arguments"},
		{name: "unknown scheme", args: []string{"nope", "get"}, message: `unsupport "nope"`},
		{name: "no option", args: []string{"fake"}},
		{name: "unknown option", args: []string{"fake", "toggle"}, message: `unsupport "toggle"`},
		{name: "on without a value", args: []string{"fake", "on"}},
		{name: "bad value", args: []string{"fake", "on", "bad"}, message: "bad value"},
		{name: "on fails", args: []string{"broken", "on", "x"}, message: "broken on"},
		{name: "off fails", args: []string{"broken", "off"}, message: "broken off"},
		{name: "get fails", args: []string{"broken", "get"}, message: "broken get"},
	}
	for _, test := range tests {
		r := runArgs(test.args...)
		if r.code == 0 {
			t.Errorf("%s: exit status 0", test.name)
		}
		if r.stdout != "" {
			t.Errorf("%s: printed %q", test.name, r.stdout)
		}
		if !strings.Contains(r.stderr, "Usage:") {
			t.Errorf("%s: no usage in %q", test.name, r.stderr)
		}
		if test.message != "" && !strings.Contains(r.stderr, test.message) {
			t.Errorf("%s: %q does not say %q", test.name, r.stderr, test.message)
		}
	}
}

// Each scheme of the usage is a setting, and each setting is in the usage.
func TestSettings(t *testing.T) {
	var usage bytes.Buffer
	printDefaults(&usage)
	for scheme, s := range settings {
		if s.on == nil || s.off == nil || s.get == nil {
			t.Errorf("%s: missing a function", scheme)
		}
		for _, option := range []string{"on", "off", "get"} {
			if !strings.Contains(usage.String(), " "+scheme+" "+option) {
				t.Errorf("usage has no %s %s", scheme, option)
			}
		}
	}
}
