package main

import (
	"bytes"
	"errors"
	"log"
	"reflect"
	"strings"
	"testing"

	"github.com/wzshiming/sysproxy"
)

// fakeSettings replaces the settings of the system with one in memory, named
// fake, for the length of the test, and returns it.
func fakeSettings(t *testing.T) *string {
	t.Helper()
	old := settings
	t.Cleanup(func() { settings = old })

	value := new(string)
	switched := false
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
		"switch": {
			noValue: true,
			on:      func(string) error { switched = true; return nil },
			off:     func() error { switched = false; return nil },
			get:     func() (string, error) { return onOff(switched), nil },
		},
		"broken": {
			on:  func(string) error { return errors.New("broken on") },
			off: func() error { return errors.New("broken off") },
			get: func() (string, error) { return "", errors.New("broken get") },
		},
	}
	return value
}

// fakeAll replaces Get and Set of every setting with settings in memory for
// the length of the test, and returns them.
func fakeAll(t *testing.T) *sysproxy.Settings {
	t.Helper()
	oldGet, oldSet := getAll, setAll
	t.Cleanup(func() { getAll, setAll = oldGet, oldSet })

	s := new(sysproxy.Settings)
	getAll = func() (sysproxy.Settings, error) { return *s, nil }
	setAll = func(n sysproxy.Settings) error { *s = n; return nil }
	return s
}

type result struct {
	code           int
	stdout, stderr string
}

func runArgs(args ...string) result {
	return runInput("", args...)
}

func runInput(stdin string, args ...string) result {
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(stdin), &stdout, &stderr, log.New(&stderr, "", 0))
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

// A setting such as autodetect is turned on without a value.
func TestRunNoValue(t *testing.T) {
	fakeSettings(t)

	if r := runArgs("switch", "on"); r.code != 0 || r.stderr != "" {
		t.Fatalf("on: %+v", r)
	}
	if r := runArgs("switch", "get"); r.code != 0 || r.stdout != "on\n" {
		t.Fatalf("get: %+v", r)
	}
	if r := runArgs("switch", "off"); r.code != 0 || r.stderr != "" {
		t.Fatalf("off: %+v", r)
	}
	if r := runArgs("switch", "get"); r.code != 0 || r.stdout != "off\n" {
		t.Fatalf("get after off: %+v", r)
	}
}

func TestRunFailures(t *testing.T) {
	fakeSettings(t)
	fakeAll(t)

	tests := []struct {
		name string
		args []string
		code int
		// The message logged, if any.
		message string
	}{
		{name: "unknown setting", args: []string{"nope", "get"}, code: exitUsage, message: `unknown setting "nope"`},
		{name: "no option", args: []string{"fake"}, code: exitUsage, message: "needs an option"},
		{name: "unknown option", args: []string{"fake", "toggle"}, code: exitUsage, message: `unknown option "toggle"`},
		{name: "on without a value", args: []string{"fake", "on"}, code: exitUsage, message: "needs a value"},
		{name: "on with two values", args: []string{"fake", "on", "a", "b"}, code: exitUsage, message: "too many arguments"},
		{name: "off with a value", args: []string{"fake", "off", "a"}, code: exitUsage, message: "too many arguments"},
		{name: "get with a value", args: []string{"fake", "get", "a"}, code: exitUsage, message: "too many arguments"},
		{name: "on with a value that takes none", args: []string{"switch", "on", "a"}, code: exitUsage, message: "too many arguments"},
		{name: "all without an option", args: []string{"all"}, code: exitUsage, message: "needs an option"},
		{name: "all with an unknown option", args: []string{"all", "on"}, code: exitUsage, message: `unknown option "on"`},
		{name: "all with too many arguments", args: []string{"all", "get", "x"}, code: exitUsage, message: "too many arguments"},
		{name: "help with an argument", args: []string{"help", "x"}, code: exitUsage, message: "no arguments"},
		{name: "bad value", args: []string{"fake", "on", "bad"}, code: exitFailure, message: "bad value"},
		{name: "on fails", args: []string{"broken", "on", "x"}, code: exitFailure, message: "broken on"},
		{name: "off fails", args: []string{"broken", "off"}, code: exitFailure, message: "broken off"},
		{name: "get fails", args: []string{"broken", "get"}, code: exitFailure, message: "broken get"},
	}
	for _, test := range tests {
		r := runArgs(test.args...)
		if r.code != test.code {
			t.Errorf("%s: exit status %d, want %d", test.name, r.code, test.code)
		}
		if r.stdout != "" {
			t.Errorf("%s: printed %q", test.name, r.stdout)
		}
		// A mistake of the command line points to the help, rather than
		// burying the message under all of it.
		if strings.Contains(r.stderr, "Usage:") {
			t.Errorf("%s: the whole usage in %q", test.name, r.stderr)
		}
		if test.code == exitUsage && !strings.Contains(r.stderr, " help' for usage") {
			t.Errorf("%s: no pointer to the help in %q", test.name, r.stderr)
		}
		if !strings.Contains(r.stderr, test.message) {
			t.Errorf("%s: %q does not say %q", test.name, r.stderr, test.message)
		}
	}
}

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"help", "-h", "-help", "--help"} {
		r := runArgs(arg)
		if r.code != 0 || !strings.Contains(r.stdout, "Usage:") || r.stderr != "" {
			t.Errorf("%s: %+v", arg, r)
		}
	}
	if r := runArgs(); r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "Usage:") {
		t.Errorf("no arguments: %+v", r)
	}
}

func TestRunVersion(t *testing.T) {
	for _, arg := range []string{"version", "--version"} {
		r := runArgs(arg)
		if r.code != 0 || strings.TrimSpace(r.stdout) == "" || r.stderr != "" {
			t.Errorf("%s: %+v", arg, r)
		}
	}
}

func TestRunAll(t *testing.T) {
	s := fakeAll(t)
	*s = sysproxy.Settings{
		HTTP:    "127.0.0.1:8080",
		SOCKS:   "127.0.0.1:1080",
		NoProxy: []string{"localhost", "127.0.0.1"},
	}

	r := runArgs("all", "get")
	want := "autodetect=off\npac=\nhttp=127.0.0.1:8080\nhttps=\nsocks=127.0.0.1:1080\nftp=\nno_proxy=localhost,127.0.0.1\n"
	if r.code != 0 || r.stdout != want || r.stderr != "" {
		t.Fatalf("all get: %+v, want %q", r, want)
	}
	saved := *s

	if r := runArgs("all", "off"); r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("all off: %+v", r)
	}
	if !reflect.DeepEqual(*s, sysproxy.Settings{}) {
		t.Fatalf("all off left %+v", *s)
	}

	// What all get printed puts the settings back.
	if r := runInput(want, "all", "set"); r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("all set: %+v", r)
	}
	if !reflect.DeepEqual(*s, saved) {
		t.Fatalf("all set made %+v, want %+v", *s, saved)
	}
}

func TestParseSettings(t *testing.T) {
	got, err := parseSettings(strings.NewReader(`
# Saved settings.
autodetect = on
pac=http://a/proxy.pac?x=1
no_proxy= localhost , ,::1
`))
	want := sysproxy.Settings{
		AutoDetect: true,
		PAC:        "http://a/proxy.pac?x=1",
		NoProxy:    []string{"localhost", "::1"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}

	for _, bad := range []string{
		"http",
		"nope=1",
		"http=a:1\nhttp=b:2",
		"autodetect=yes",
	} {
		if s, err := parseSettings(strings.NewReader(bad)); err == nil {
			t.Errorf("%q: no error, read %+v", bad, s)
		}
	}
}

// "all set" changes nothing when its input is wrong.
func TestRunAllSetBadInput(t *testing.T) {
	s := fakeAll(t)
	*s = sysproxy.Settings{HTTP: "127.0.0.1:8080"}
	if r := runInput("nope=1\n", "all", "set"); r.code != exitFailure || !strings.Contains(r.stderr, "nope") {
		t.Fatalf("all set: %+v", r)
	}
	if s.HTTP != "127.0.0.1:8080" {
		t.Fatalf("all set changed the settings to %+v", *s)
	}
}

// Each setting is in the usage with each of its options, and is printed by
// all get.
func TestSettings(t *testing.T) {
	var usage bytes.Buffer
	printDefaults(&usage)
	all := formatSettings(sysproxy.Settings{})
	for scheme, s := range settings {
		if s.on == nil || s.off == nil || s.get == nil {
			t.Errorf("%s: missing a function", scheme)
		}
		for _, option := range []string{"on", "off", "get"} {
			if !strings.Contains(usage.String(), " "+scheme+" "+option) {
				t.Errorf("usage has no %s %s", scheme, option)
			}
		}
		if !strings.Contains(all, scheme+"=") {
			t.Errorf("all get has no %s", scheme)
		}
	}
}
