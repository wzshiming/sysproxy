package sysproxy

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseStrings(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{`@as []`, []string{}},
		{`[]`, []string{}},
		{`['localhost', '127.0.0.0/8', '::1']`, []string{"localhost", "127.0.0.0/8", "::1"}},
		{`['a','b']`, []string{"a", "b"}},
		// gsettings quotes a string that holds an apostrophe with ".
		{`["it's", 'b\\c']`, []string{"it's", `b\c`}},
		{`['it\'s', "say \"hi\""]`, []string{"it's", `say "hi"`}},
		{`['a, b', 'c]']`, []string{"a, b", "c]"}},
		{`['tab\there', 'café']`, []string{"tab\there", "café"}},
	}
	for _, test := range tests {
		got, err := parseStrings(test.text)
		if err != nil {
			t.Errorf("parseStrings(%q): %v", test.text, err)
			continue
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("parseStrings(%q) = %q, want %q", test.text, got, test.want)
		}
	}

	for _, text := range []string{``, `'a'`, `['a'`, `['a' 'b']`, `['a`, `[a]`, `['\uzzzz']`} {
		if got, err := parseStrings(text); err == nil {
			t.Errorf("parseStrings(%q) = %q, want an error", text, got)
		}
	}
}

func TestFormatStrings(t *testing.T) {
	tests := []struct {
		list []string
		want string
	}{
		{nil, `[]`},
		{[]string{""}, `[]`},
		{[]string{"a"}, `['a']`},
		// An empty entry used to leave a comma that gsettings refuses.
		{[]string{"a", ""}, `['a']`},
		{[]string{"a", "", "b"}, `['a', 'b']`},
		{[]string{"it's", `b\c`}, `['it\'s', 'b\\c']`},
	}
	for _, test := range tests {
		got := formatStrings(test.list)
		if got != test.want {
			t.Errorf("formatStrings(%q) = %s, want %s", test.list, got, test.want)
		}
		// What is written reads back the same, without the empty entries.
		back, err := parseStrings(got)
		if err != nil {
			t.Errorf("parseStrings(%s): %v", got, err)
		}
		var want []string
		for _, item := range test.list {
			if item != "" {
				want = append(want, item)
			}
		}
		if len(back) != 0 || len(want) != 0 {
			if !reflect.DeepEqual(back, want) {
				t.Errorf("parseStrings(%s) = %q, want %q", got, back, want)
			}
		}
	}
}

// fakeGsettings puts a gsettings that runs script, a shell script, first in
// PATH for the length of the test. With an empty script there is no
// gsettings at all.
func fakeGsettings(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if script != "" {
		err := os.WriteFile(filepath.Join(dir, "gsettings"), []byte("#!/bin/sh\n"+script), 0o755)
		if err != nil {
			t.Fatal(err)
		}
	}
	old := os.Getenv("PATH")
	t.Cleanup(func() { os.Setenv("PATH", old) })
	// Only the directory, so that a gsettings of the machine is not found.
	// The fake one needs nothing but the builtins of the shell.
	os.Setenv("PATH", dir)
}

func TestUnsupported(t *testing.T) {
	tests := []struct {
		name        string
		script      string
		unsupported bool
	}{
		{
			name:        "no gsettings",
			unsupported: true,
		},
		{
			name: "no schema",
			script: `if [ "$1" = list-schemas ]; then echo org.gnome.desktop.interface; exit 0; fi
echo "No such schema “org.gnome.system.proxy”" >&2; exit 1
`,
			unsupported: true,
		},
		{
			// The message does not matter, only the list of schemas.
			name: "no schema, in another language",
			script: `if [ "$1" = list-schemas ]; then exit 0; fi
echo "没有该方案" >&2; exit 1
`,
			unsupported: true,
		},
		{
			name: "other failure",
			script: `if [ "$1" = list-schemas ]; then echo org.gnome.system.proxy; echo org.gnome.system.proxy.http; exit 0; fi
echo "something else" >&2; exit 1
`,
		},
		{
			// When the schemas cannot be listed either, the first error is
			// kept as it is.
			name:   "broken gsettings",
			script: "echo broken >&2; exit 1\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fakeGsettings(t, test.script)
			_, err := GetHTTP()
			if err == nil {
				t.Fatal("GetHTTP did not fail")
			}
			if got := errors.Is(err, ErrUnsupported); got != test.unsupported {
				t.Errorf("errors.Is(%v, ErrUnsupported) = %v, want %v", err, got, test.unsupported)
			}
			if err := OnHTTP("127.0.0.1:8080"); errors.Is(err, ErrUnsupported) != test.unsupported {
				t.Errorf("OnHTTP: %v", err)
			}
		})
	}
}

func TestSupported(t *testing.T) {
	fakeGsettings(t, `case "$1" in
get) echo "'none'" ;;
*) echo "unexpected $*" >&2; exit 1 ;;
esac
`)
	got, err := GetHTTP()
	if err != nil || got != "" {
		t.Fatalf("GetHTTP() = %q, %v", got, err)
	}
}

func TestParseValue(t *testing.T) {
	tests := []struct {
		text, want string
	}{
		{`'manual'`, "manual"},
		{`''`, ""},
		{`8080`, "8080"},
		{`'127.0.0.1'`, "127.0.0.1"},
		// gsettings quotes a string that holds an apostrophe with ".
		{`"http://127.0.0.1/it's.pac"`, "http://127.0.0.1/it's.pac"},
		{`'http://127.0.0.1/it\'s "a".pac'`, `http://127.0.0.1/it's "a".pac`},
		{`'http://127.0.0.1/a\\b.pac'`, `http://127.0.0.1/a\b.pac`},
		// An apostrophe at an end of the value is part of it.
		{`"'a'"`, "'a'"},
	}
	for _, test := range tests {
		got, err := parseValue(test.text)
		if err != nil {
			t.Errorf("parseValue(%q): %v", test.text, err)
			continue
		}
		if got != test.want {
			t.Errorf("parseValue(%q) = %q, want %q", test.text, got, test.want)
		}
		// What is written reads back the same.
		if !strings.HasPrefix(test.text, "'") && !strings.HasPrefix(test.text, `"`) {
			continue
		}
		back, err := parseValue(formatString(got))
		if err != nil || back != got {
			t.Errorf("parseValue(%s) = %q, %v, want %q", formatString(got), back, err, got)
		}
	}

	for _, text := range []string{`'a`, `'a' 'b'`, `'a'b`, `"a`, `'\uzzzz'`} {
		if got, err := parseValue(text); err == nil {
			t.Errorf("parseValue(%q) = %q, want an error", text, got)
		}
	}
}

// A string is written quoted, and read back as gsettings quotes it.
func TestGnomeStrings(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log")
	setenv(t, "GSETTINGS_LOG", log)
	fakeGsettings(t, `case "$1 $3" in
"get mode") echo "'auto'" ;;
"get autoconfig-url") echo "\"http://127.0.0.1/it's.pac\"" ;;
set*) shift; echo "$*" >> "$GSETTINGS_LOG" ;;
*) echo "unexpected $*" >&2; exit 1 ;;
esac
`)
	const url = "http://127.0.0.1/it's.pac"
	got, err := GetPAC()
	if err != nil || got != url {
		t.Fatalf("GetPAC() = %q, %v, want %q", got, err, url)
	}

	if err := OnPAC(url); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := `org.gnome.system.proxy autoconfig-url 'http://127.0.0.1/it\'s.pac'
org.gnome.system.proxy mode 'auto'
`
	if string(data) != want {
		t.Fatalf("OnPAC ran gsettings set with:\n%swant:\n%s", data, want)
	}
}
