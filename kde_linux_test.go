package sysproxy

import (
	"net"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// setenv sets an environment variable for the length of the test.
func setenv(t *testing.T, key, value string) {
	t.Helper()
	old, had := os.LookupEnv(key)
	t.Cleanup(func() {
		if had {
			os.Setenv(key, old)
		} else {
			os.Unsetenv(key)
		}
	})
	os.Setenv(key, value)
}

// fakeKDE makes the desktop KDE, with a kreadconfig6 and a kwriteconfig6
// that keep each key of the proxy settings in a file of its own, for the
// length of the test. It returns the directory of the files.
func fakeKDE(t *testing.T) string {
	t.Helper()
	bin, store := t.TempDir(), t.TempDir()
	write := `#!/bin/sh
while [ $# -gt 0 ]; do
	case "$1" in
	--file|--group) shift 2 ;;
	--key) key=$2; shift 2 ;;
	--delete) del=1; shift ;;
	*) value=$1; shift ;;
	esac
done
if [ -n "$del" ]; then rm -f "$KDE_STORE/$key"; else printf '%s' "$value" > "$KDE_STORE/$key"; fi
`
	read := `#!/bin/sh
while [ $# -gt 0 ]; do
	case "$1" in
	--key) key=$2; shift 2 ;;
	*) shift ;;
	esac
done
cat "$KDE_STORE/$key" 2>/dev/null
exit 0
`
	for name, script := range map[string]string{"kwriteconfig6": write, "kreadconfig6": read} {
		err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755)
		if err != nil {
			t.Fatal(err)
		}
	}
	setenv(t, "PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	setenv(t, "KDE_STORE", store)
	setenv(t, "XDG_CURRENT_DESKTOP", "KDE")
	return store
}

func readStore(t *testing.T, store string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(store)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(store, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		m[e.Name()] = string(b)
	}
	return m
}

func TestKDEDesktop(t *testing.T) {
	fakeKDE(t)
	if k, ok := kdeDesktop(); !ok || k.read != "kreadconfig6" || k.write != "kwriteconfig6" {
		t.Fatalf("kdeDesktop() = %+v, %v", k, ok)
	}
	setenv(t, "XDG_CURRENT_DESKTOP", "GNOME")
	if _, ok := kdeDesktop(); ok {
		t.Fatal("kdeDesktop() on GNOME")
	}
	// Without the tools, the settings of GNOME are used even on KDE.
	setenv(t, "XDG_CURRENT_DESKTOP", "KDE")
	setenv(t, "PATH", t.TempDir())
	if _, ok := kdeDesktop(); ok {
		t.Fatal("kdeDesktop() without kreadconfig")
	}
}

func TestIsKDE(t *testing.T) {
	for desktops, want := range map[string]bool{
		"":                false,
		"KDE":             true,
		"kde":             true,
		"ubuntu:KDE":      true,
		"GNOME":           false,
		"ubuntu:GNOME":    false,
		"KDEConnect:XFCE": false,
	} {
		if got := isKDE(desktops); got != want {
			t.Errorf("isKDE(%q) = %v, want %v", desktops, got, want)
		}
	}
}

func TestKDEProxyFormat(t *testing.T) {
	tests := []struct {
		protocol, address, value string
	}{
		{protocolHTTP, "127.0.0.1:8080", "http://127.0.0.1 8080"},
		{protocolHTTPS, "proxy.example:3128", "http://proxy.example 3128"},
		{protocolSOCKS, "127.0.0.1:1080", "socks://127.0.0.1 1080"},
		{protocolFTP, "[::1]:2121", "http://[::1] 2121"},
	}
	for _, test := range tests {
		host, port, _ := net.SplitHostPort(test.address)
		if got := formatKDEProxy(test.protocol, host, port); got != test.value {
			t.Errorf("formatKDEProxy(%s, %s) = %q, want %q", test.protocol, test.address, got, test.value)
		}
		if got := parseKDEProxy(test.value); got != test.address {
			t.Errorf("parseKDEProxy(%q) = %q, want %q", test.value, got, test.address)
		}
	}
	// Other ways of writing a proxy that KDE reads.
	for value, want := range map[string]string{
		"":                       "",
		"127.0.0.1:8080":         "127.0.0.1:8080",
		"http://127.0.0.1:8080":  "127.0.0.1:8080",
		"http://127.0.0.1:8080/": "127.0.0.1:8080",
		" http://host  8080 ":    "host:8080",
	} {
		if got := parseKDEProxy(value); got != want {
			t.Errorf("parseKDEProxy(%q) = %q, want %q", value, got, want)
		}
	}
}

func TestKDE(t *testing.T) {
	store := fakeKDE(t)

	if err := OnHTTP("127.0.0.1:8080"); err != nil {
		t.Fatal(err)
	}
	if err := OnSOCKS("[::1]:1080"); err != nil {
		t.Fatal(err)
	}
	if err := OnNoProxy([]string{"localhost", "", "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"ProxyType":  "1",
		"httpProxy":  "http://127.0.0.1 8080",
		"socksProxy": "socks://[::1] 1080",
		"NoProxyFor": "localhost,127.0.0.1",
	}
	if got := readStore(t, store); !reflect.DeepEqual(got, want) {
		t.Fatalf("kioslaverc holds %q, want %q", got, want)
	}
	if got, err := GetSOCKS(); err != nil || got != "[::1]:1080" {
		t.Fatalf("GetSOCKS() = %q, %v", got, err)
	}
	if got, err := GetNoProxy(); err != nil || !reflect.DeepEqual(got, []string{"localhost", "127.0.0.1"}) {
		t.Fatalf("GetNoProxy() = %q, %v", got, err)
	}

	// Turning one proxy off leaves the other in effect.
	if err := OffHTTP(); err != nil {
		t.Fatal(err)
	}
	if got, err := GetHTTP(); err != nil || got != "" {
		t.Fatalf("GetHTTP() = %q, %v after OffHTTP", got, err)
	}
	if got, err := GetSOCKS(); err != nil || got != "[::1]:1080" {
		t.Fatalf("GetSOCKS() = %q, %v after OffHTTP", got, err)
	}
	if err := OffSOCKS(); err != nil {
		t.Fatal(err)
	}
	if got := readStore(t, store)["ProxyType"]; got != "0" {
		t.Fatalf("ProxyType = %q with no proxy left", got)
	}

	// A PAC is a mode of its own.
	if err := OnPAC("http://127.0.0.1/proxy.pac"); err != nil {
		t.Fatal(err)
	}
	if got, err := GetPAC(); err != nil || got != "http://127.0.0.1/proxy.pac" {
		t.Fatalf("GetPAC() = %q, %v", got, err)
	}
	if err := OnHTTP("127.0.0.1:8080"); err != nil {
		t.Fatal(err)
	}
	if got, err := GetPAC(); err != nil || got != "" {
		t.Fatalf("GetPAC() = %q, %v in manual mode", got, err)
	}
	// Turning the PAC off when it is not in effect leaves the mode alone.
	if err := OffPAC(); err != nil {
		t.Fatal(err)
	}
	if got, err := GetHTTP(); err != nil || got != "127.0.0.1:8080" {
		t.Fatalf("GetHTTP() = %q, %v after OffPAC", got, err)
	}

	// So is the automatic detection.
	if err := OnAutoDetect(); err != nil {
		t.Fatal(err)
	}
	if on, err := GetAutoDetect(); err != nil || !on {
		t.Fatalf("GetAutoDetect() = %v, %v", on, err)
	}
	if got, err := GetHTTP(); err != nil || got != "" {
		t.Fatalf("GetHTTP() = %q, %v with the automatic detection", got, err)
	}
	if err := OffAutoDetect(); err != nil {
		t.Fatal(err)
	}
	if on, err := GetAutoDetect(); err != nil || on {
		t.Fatalf("GetAutoDetect() = %v, %v after OffAutoDetect", on, err)
	}

	// Coming back to manual mode forgets the proxies set before.
	if err := OnHTTPS("127.0.0.1:8443"); err != nil {
		t.Fatal(err)
	}
	if got, err := GetHTTP(); err != nil || got != "" {
		t.Fatalf("GetHTTP() = %q, %v: an old proxy came back", got, err)
	}

	if err := OffNoProxy(); err != nil {
		t.Fatal(err)
	}
	if got, err := GetNoProxy(); err != nil || len(got) != 0 {
		t.Fatalf("GetNoProxy() = %q, %v after OffNoProxy", got, err)
	}
}
