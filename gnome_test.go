package sysproxy

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// fakeGsettings stands in for the gsettings tool. It holds the keys of the
// proxy schemas with their defaults and, like the real tool, refuses a value
// that is not valid GVariant text for the key.
type fakeGsettings struct {
	t      *testing.T
	values map[string]string
	calls  []string
}

var gsettingsDefaults = map[string]string{
	"org.gnome.system.proxy mode":           `'none'`,
	"org.gnome.system.proxy autoconfig-url": `''`,
	"org.gnome.system.proxy ignore-hosts":   `['localhost', '127.0.0.0/8', '::1']`,
	"org.gnome.system.proxy.http host":      `''`,
	"org.gnome.system.proxy.http port":      `8080`,
	"org.gnome.system.proxy.https host":     `''`,
	"org.gnome.system.proxy.https port":     `0`,
}

// What gsettings accepts for a string, without the leniency of this package's
// own parser.
const gvariantStringPattern = `'(?:[^'\\]|\\.)*'`

var gsettingsTypes = map[string]*regexp.Regexp{
	"mode":           regexp.MustCompile(`^'(none|manual|auto)'$`),
	"autoconfig-url": regexp.MustCompile(`^` + gvariantStringPattern + `$`),
	"ignore-hosts":   regexp.MustCompile(`^\[(` + gvariantStringPattern + `(, ` + gvariantStringPattern + `)*)?\]$`),
	"host":           regexp.MustCompile(`^` + gvariantStringPattern + `$`),
	"port":           regexp.MustCompile(`^[0-9]{1,5}$`),
}

func newFakeGsettings(t *testing.T) *fakeGsettings {
	return &fakeGsettings{t: t, values: map[string]string{}}
}

func (f *fakeGsettings) run(name string, arg ...string) (string, error) {
	f.calls = append(f.calls, strings.Join(arg, " "))
	if name != "gsettings" || len(arg) < 3 {
		f.t.Fatalf("unexpected command: %s %q", name, arg)
	}
	id := arg[1] + " " + arg[2]
	if _, ok := gsettingsDefaults[id]; !ok {
		return "", fmt.Errorf("gsettings: no such key %q", id)
	}
	switch {
	case arg[0] == "get" && len(arg) == 3:
		if value, ok := f.values[id]; ok {
			return value, nil
		}
		return gsettingsDefaults[id], nil
	case arg[0] == "set" && len(arg) == 4:
		if !gsettingsTypes[arg[2]].MatchString(arg[3]) {
			return "", fmt.Errorf("gsettings: %q is not a valid value for %s", arg[3], arg[2])
		}
		value := arg[3]
		if value == "[]" {
			// An empty array is printed with its type.
			value = "@as []"
		}
		f.values[id] = value
		return "", nil
	case arg[0] == "reset" && len(arg) == 3:
		delete(f.values, id)
		return "", nil
	}
	f.t.Fatalf("unexpected command: %s %q", name, arg)
	return "", nil
}

func TestGnome(t *testing.T) {
	testBackend(t, gnome{run: newFakeGsettings(t).run}, true)
}

// A kind without a host is not proxied, whatever its port holds.
func TestGnomeIgnoresPortWithoutHost(t *testing.T) {
	f := newFakeGsettings(t)
	g := gnome{run: f.run}

	if err := g.setProxy(kindHTTPS, "127.0.0.1", "8443"); err != nil {
		t.Fatal(err)
	}
	if got, err := g.getProxy(kindHTTP); err != nil || got != "" {
		t.Errorf("getProxy(http) = %q, %v, want none", got, err)
	}
}

// Hosts stay stored when the proxy is switched off in the settings of the
// desktop. Such a host must not come back into effect through this package.
func TestGnomeLeavesStoredHostOff(t *testing.T) {
	const mode = "org.gnome.system.proxy mode"

	t.Run("PAC", func(t *testing.T) {
		f := newFakeGsettings(t)
		f.values["org.gnome.system.proxy.http host"] = `'stale.example.com'`
		g := gnome{run: f.run}

		if err := g.setPAC("http://pac.example.com/"); err != nil {
			t.Fatal(err)
		}
		if err := g.clearPAC(); err != nil {
			t.Fatal(err)
		}
		if got, err := g.getProxy(kindHTTP); err != nil || got != "" {
			t.Errorf("getProxy(http) = %q, %v, want none", got, err)
		}
		if got, ok := f.values[mode]; ok {
			t.Errorf("mode is %s, want the default", got)
		}
	})

	t.Run("other kind", func(t *testing.T) {
		f := newFakeGsettings(t)
		f.values["org.gnome.system.proxy.https host"] = `'stale.example.com'`
		f.values["org.gnome.system.proxy.https port"] = `3128`
		g := gnome{run: f.run}

		if err := g.setProxy(kindHTTP, "127.0.0.1", "8080"); err != nil {
			t.Fatal(err)
		}
		if got, err := g.getProxy(kindHTTPS); err != nil || got != "" {
			t.Errorf("getProxy(https) = %q, %v, want none", got, err)
		}
		if err := g.clearProxy(kindHTTP); err != nil {
			t.Fatal(err)
		}
		if got, ok := f.values[mode]; ok {
			t.Errorf("mode is %s, want the default", got)
		}
	})

	// A proxy that is in effect is another matter: it stays.
	t.Run("in effect", func(t *testing.T) {
		f := newFakeGsettings(t)
		g := gnome{run: f.run}

		if err := g.setProxy(kindHTTPS, "127.0.0.1", "8443"); err != nil {
			t.Fatal(err)
		}
		if err := g.setProxy(kindHTTP, "127.0.0.1", "8080"); err != nil {
			t.Fatal(err)
		}
		if got, err := g.getProxy(kindHTTPS); err != nil || got != "127.0.0.1:8443" {
			t.Errorf("getProxy(https) = %q, %v, want 127.0.0.1:8443", got, err)
		}
	})
}

func TestGnomeNoProxy(t *testing.T) {
	f := newFakeGsettings(t)
	g := gnome{run: f.run}

	// The defaults of the schema.
	got, err := g.getNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"localhost", "127.0.0.0/8", "::1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("getNoProxy() = %q, want %q", got, want)
	}

	// Entries that need quoting.
	hosts := []string{`it's`, `back\slash`, `"quoted"`, `a, b`}
	if err := g.setNoProxy(hosts); err != nil {
		t.Fatal(err)
	}
	got, err = g.getNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, hosts) {
		t.Errorf("getNoProxy() = %q, want %q", got, hosts)
	}
}

func TestGvariantStrings(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{`@as []`, []string{}},
		{`[]`, []string{}},
		{`[ ]`, []string{}},
		{`['localhost', '127.0.0.0/8', '::1']`, []string{"localhost", "127.0.0.0/8", "::1"}},
		{`['a','b']`, []string{"a", "b"}},
		{"  ['a']\n", []string{"a"}},
		// gsettings quotes a string that holds an apostrophe with ".
		{`["it's", 'b\\c']`, []string{"it's", `b\c`}},
		{`['it\'s', "say \"hi\""]`, []string{"it's", `say "hi"`}},
		{`['a, b', 'c]']`, []string{"a, b", "c]"}},
		{`['tab\there', 'café', '\U0001f600']`, []string{"tab\there", "café", "\U0001f600"}},
	}
	for _, test := range tests {
		got, err := gvariantParseStrings(test.text)
		if err != nil {
			t.Errorf("gvariantParseStrings(%q): %v", test.text, err)
			continue
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("gvariantParseStrings(%q) = %q, want %q", test.text, got, test.want)
		}
	}

	for _, text := range []string{
		``,
		`'a'`,
		`['a'`,
		`['a' 'b']`,
		`['a`,
		`['a\`,
		`[a]`,
		`['\u12']`,
		`['\uzzzz']`,
	} {
		if got, err := gvariantParseStrings(text); err == nil {
			t.Errorf("gvariantParseStrings(%q) = %q, want an error", text, got)
		}
	}

	formats := []struct {
		list []string
		want string
	}{
		{nil, `[]`},
		{[]string{"a"}, `['a']`},
		{[]string{"a", "b"}, `['a', 'b']`},
		{[]string{"it's", `b\c`}, `['it\'s', 'b\\c']`},
	}
	for _, test := range formats {
		if got := gvariantFormatStrings(test.list); got != test.want {
			t.Errorf("gvariantFormatStrings(%q) = %s, want %s", test.list, got, test.want)
		}
	}
}

func TestGvariantUnquote(t *testing.T) {
	tests := []struct {
		text, want string
	}{
		{`'manual'`, "manual"},
		{`''`, ""},
		{`"it's"`, "it's"},
		{`'a\\b'`, `a\b`},
		{`8080`, "8080"},
		{` 'none' `, "none"},
		// Not one string literal: left alone.
		{`'a' 'b'`, `'a' 'b'`},
		{`'a`, `'a`},
	}
	for _, test := range tests {
		if got := gvariantUnquote(test.text); got != test.want {
			t.Errorf("gvariantUnquote(%q) = %q, want %q", test.text, got, test.want)
		}
	}
}
