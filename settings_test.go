package sysproxy

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// fakeSystem stands for the proxy settings of a system, by the name of each
// part.
type fakeSystem struct {
	values      map[string]string
	unsupported map[string]bool
	failing     map[string]bool
	// calls lists what Set did, in order.
	calls []string
}

var errFake = errors.New("fake failure")

// install replaces parts with parts on the fake system for the length of
// the test.
func (f *fakeSystem) install(t *testing.T) {
	t.Helper()
	old := parts
	t.Cleanup(func() { parts = old })

	// field gives the field of Settings of each part, as a string.
	field := map[string]func(s *Settings) *string{
		"PAC":   func(s *Settings) *string { return &s.PAC },
		"HTTP":  func(s *Settings) *string { return &s.HTTP },
		"HTTPS": func(s *Settings) *string { return &s.HTTPS },
		"SOCKS": func(s *Settings) *string { return &s.SOCKS },
		"FTP":   func(s *Settings) *string { return &s.FTP },
	}
	parts = nil
	for _, p := range old {
		name := p.name
		fail := func() error {
			if f.unsupported[name] {
				return ErrUnsupported
			}
			if f.failing[name] {
				return errFake
			}
			return nil
		}
		value := func(s *Settings) string {
			if name == "NoProxy" {
				return strings.Join(s.NoProxy, ",")
			}
			return *field[name](s)
		}
		parts = append(parts, part{
			name: name,
			get: func(s *Settings) error {
				if err := fail(); err != nil {
					return err
				}
				v := f.values[name]
				if name == "NoProxy" {
					s.NoProxy = nil
					if v != "" {
						s.NoProxy = strings.Split(v, ",")
					}
				} else {
					*field[name](s) = v
				}
				return nil
			},
			isSet: p.isSet,
			on: func(s Settings) error {
				f.calls = append(f.calls, "on "+name)
				if err := fail(); err != nil {
					return err
				}
				f.values[name] = value(&s)
				return nil
			},
			off: func() error {
				f.calls = append(f.calls, "off "+name)
				if err := fail(); err != nil {
					return err
				}
				delete(f.values, name)
				return nil
			},
		})
	}
}

func TestGet(t *testing.T) {
	f := &fakeSystem{
		values: map[string]string{
			"HTTP":    "127.0.0.1:8080",
			"SOCKS":   "127.0.0.1:1080",
			"FTP":     "127.0.0.1:2121",
			"NoProxy": "localhost,127.0.0.1",
		},
		unsupported: map[string]bool{"FTP": true},
	}
	f.install(t)

	got, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	want := Settings{
		HTTP:    "127.0.0.1:8080",
		SOCKS:   "127.0.0.1:1080",
		NoProxy: []string{"localhost", "127.0.0.1"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Get() = %+v, want %+v", got, want)
	}

	f.failing = map[string]bool{"SOCKS": true}
	if _, err := Get(); !errors.Is(err, errFake) || !strings.HasPrefix(err.Error(), "SOCKS: ") {
		t.Fatalf("Get() with SOCKS failing: %v", err)
	}

	f.failing = nil
	f.unsupported = map[string]bool{}
	for _, p := range parts {
		f.unsupported[p.name] = true
	}
	if _, err := Get(); err != ErrUnsupported {
		t.Fatalf("Get() with nothing supported: %v", err)
	}
}

func TestSet(t *testing.T) {
	f := &fakeSystem{
		values: map[string]string{
			"PAC":   "http://127.0.0.1/proxy.pac",
			"HTTPS": "127.0.0.1:8443",
		},
		unsupported: map[string]bool{"FTP": true},
	}
	f.install(t)

	s := Settings{
		HTTP:    "127.0.0.1:8080",
		SOCKS:   "127.0.0.1:1080",
		NoProxy: []string{"localhost"},
	}
	if err := Set(s); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"HTTP":    "127.0.0.1:8080",
		"SOCKS":   "127.0.0.1:1080",
		"NoProxy": "localhost",
	}
	if !reflect.DeepEqual(f.values, want) {
		t.Fatalf("Set left %q, want %q", f.values, want)
	}
	// Every setting is turned off before any is turned on, and the
	// unsupported FTP proxy, which is empty, is no error.
	wantCalls := []string{"off PAC", "off HTTPS", "off FTP", "on HTTP", "on SOCKS", "on NoProxy"}
	if !reflect.DeepEqual(f.calls, wantCalls) {
		t.Fatalf("Set called %q, want %q", f.calls, wantCalls)
	}

	// What Get reads, Set writes back.
	got, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, s) {
		t.Fatalf("Get() = %+v after Set(%+v)", got, s)
	}
}

func TestSetFailures(t *testing.T) {
	f := &fakeSystem{
		values:      map[string]string{},
		unsupported: map[string]bool{"FTP": true},
		failing:     map[string]bool{"HTTP": true},
	}
	f.install(t)

	err := Set(Settings{
		HTTP:  "127.0.0.1:8080",
		HTTPS: "127.0.0.1:8443",
		FTP:   "127.0.0.1:2121",
	})
	if !errors.Is(err, errFake) || !strings.HasPrefix(err.Error(), "HTTP: ") {
		t.Fatalf("Set: %v, want the failure of HTTP", err)
	}
	// It went on past HTTP.
	if f.values["HTTPS"] != "127.0.0.1:8443" {
		t.Fatalf("Set stopped at HTTP: %q", f.values)
	}

	f.failing = nil
	err = Set(Settings{FTP: "127.0.0.1:2121"})
	if !errors.Is(err, ErrUnsupported) || !strings.HasPrefix(err.Error(), "FTP: ") {
		t.Fatalf("Set with FTP on an unsupported system: %v", err)
	}
}
