package sysproxy

import (
	"reflect"
	"strings"
	"testing"
)

func TestNonEmpty(t *testing.T) {
	tests := []struct {
		list, want []string
	}{
		{nil, []string{}},
		{[]string{""}, []string{}},
		{[]string{"a", "", "b", ""}, []string{"a", "b"}},
		{[]string{"<local>"}, []string{"<local>"}},
	}
	for _, test := range tests {
		if got := nonEmpty(test.list); !reflect.DeepEqual(got, test.want) {
			t.Errorf("nonEmpty(%q) = %q, want %q", test.list, got, test.want)
		}
	}
}

func TestNormalizeAddress(t *testing.T) {
	tests := []struct {
		address, want string
	}{
		{"127.0.0.1:8080", "127.0.0.1:8080"},
		{"proxy.example.com:1", "proxy.example.com:1"},
		{"localhost:65535", "localhost:65535"},
		{"[::1]:8080", "[::1]:8080"},
		{"[fe80::1%eth0]:8080", "[fe80::1%eth0]:8080"},
		// A desktop can hold a proxy without a port.
		{"127.0.0.1:0", "127.0.0.1:0"},
		// The port is a plain number on every system.
		{"127.0.0.1:080", "127.0.0.1:80"},
	}
	for _, test := range tests {
		got, err := normalizeAddress(test.address)
		if err != nil {
			t.Errorf("normalizeAddress(%q): %v", test.address, err)
			continue
		}
		if got != test.want {
			t.Errorf("normalizeAddress(%q) = %q, want %q", test.address, got, test.want)
		}
	}

	for _, address := range invalidAddresses {
		got, err := normalizeAddress(address)
		if err == nil {
			t.Errorf("normalizeAddress(%q) = %q, want an error", address, got)
			continue
		}
		if !strings.Contains(err.Error(), "invalid proxy address") {
			t.Errorf("normalizeAddress(%q): %v", address, err)
		}
	}
}

var invalidAddresses = []string{
	"",
	"127.0.0.1",
	// GNOME took an address without a host and put no proxy in effect.
	":8080",
	"127.0.0.1:",
	"127.0.0.1:http",
	"127.0.0.1:65536",
	"127.0.0.1:99999",
	"127.0.0.1:-1",
	"127.0.0.1:+80",
	"::1:8080",
	"http://127.0.0.1:8080",
	"127.0.0.1:8080/",
	"127.0.0.1 :8080",
	// What separates the proxies in the registry of Windows.
	"a;socks=b:8080",
}

// A bad address is refused before the system is asked for anything, so this
// changes no setting of the machine.
func TestOnInvalidAddress(t *testing.T) {
	on := map[string]func(string) error{
		"OnHTTP":  OnHTTP,
		"OnHTTPS": OnHTTPS,
		"OnSOCKS": OnSOCKS,
		"OnFTP":   OnFTP,
	}
	for name, f := range on {
		for _, address := range invalidAddresses {
			err := f(address)
			if err == nil || !strings.Contains(err.Error(), "invalid proxy address") {
				t.Errorf("%s(%q): %v, want an invalid address", name, address, err)
			}
		}
	}
}
