package e2e

import (
	"errors"
	"reflect"
	"testing"

	"github.com/wzshiming/sysproxy"
)

// setting is a proxy setting of the system whose value is a string.
type setting struct {
	name string
	on   func(value string) error
	off  func() error
	get  func() (string, error)
}

var (
	httpProxy  = setting{"HTTP", sysproxy.OnHTTP, sysproxy.OffHTTP, sysproxy.GetHTTP}
	httpsProxy = setting{"HTTPS", sysproxy.OnHTTPS, sysproxy.OffHTTPS, sysproxy.GetHTTPS}
	socksProxy = setting{"SOCKS", sysproxy.OnSOCKS, sysproxy.OffSOCKS, sysproxy.GetSOCKS}
	ftpProxy   = setting{"FTP", sysproxy.OnFTP, sysproxy.OffFTP, sysproxy.GetFTP}
	pac        = setting{"PAC", sysproxy.OnPAC, sysproxy.OffPAC, sysproxy.GetPAC}
)

// restore puts the setting back to what it is now once the test ends. A
// setting the system does not support skips the test.
func (s setting) restore(t *testing.T) {
	t.Helper()
	reset, err := s.get()
	if errors.Is(err, sysproxy.ErrUnsupported) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if reset == "" {
			s.off()
		} else {
			s.on(reset)
		}
	})
}

func (s setting) turnOn(t *testing.T, value string) {
	t.Helper()
	if err := s.on(value); err != nil {
		t.Fatal(err)
	}
}

func (s setting) turnOff(t *testing.T) {
	t.Helper()
	if err := s.off(); err != nil {
		t.Fatal(err)
	}
}

func (s setting) want(t *testing.T, want string) {
	t.Helper()
	got, err := s.get()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("Get%s: want %q, got %q", s.name, want, got)
	}
}

// testOnOff turns the setting on with value and off again.
func testOnOff(t *testing.T, s setting, value string) {
	s.restore(t)

	s.turnOn(t, value)
	s.want(t, value)

	s.turnOff(t)
	s.want(t, "")
}

// testWithHTTP checks that the proxy and the HTTP proxy are turned on and off
// each by itself.
func testWithHTTP(t *testing.T, s setting, address string) {
	const httpAddress = "127.0.0.1:8080"
	// First the one that may skip the test, before anything is to be put
	// back.
	s.restore(t)
	httpProxy.restore(t)

	s.turnOn(t, address)
	httpProxy.turnOn(t, httpAddress)
	s.want(t, address)
	httpProxy.want(t, httpAddress)

	httpProxy.turnOff(t)
	s.want(t, address)
	httpProxy.want(t, "")

	httpProxy.turnOn(t, httpAddress)
	s.turnOff(t)
	s.want(t, "")
	httpProxy.want(t, httpAddress)
}

func TestNoProxy(t *testing.T) {
	reset, err := sysproxy.GetNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if len(reset) == 0 {
			sysproxy.OffNoProxy()
		} else {
			sysproxy.OnNoProxy(reset)
		}
	})

	list := []string{"a", "b", "c"}
	err = sysproxy.OnNoProxy(list)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sysproxy.GetNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(list, got) {
		t.Fatalf("want %q, got %q", list, got)
	}

	err = sysproxy.OffNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	empty, err := sysproxy.GetNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("want empty, got %q", empty)
	}
}

func TestPAC(t *testing.T) {
	testOnOff(t, pac, "http://127.0.0.1:1080")
}

// The quotes in a URL are part of it; gsettings prints a string that holds
// an apostrophe in double quotes.
func TestPACQuotes(t *testing.T) {
	testOnOff(t, pac, "http://127.0.0.1:1080/it's.pac")
}

func TestHTTP(t *testing.T) {
	testOnOff(t, httpProxy, "127.0.0.1:1080")
}

func TestHTTPS(t *testing.T) {
	testOnOff(t, httpsProxy, "127.0.0.1:1080")
}

func TestSOCKS(t *testing.T) {
	testOnOff(t, socksProxy, "127.0.0.1:1080")
}

func TestSOCKSAndHTTP(t *testing.T) {
	testWithHTTP(t, socksProxy, "127.0.0.1:1080")
}

func TestFTP(t *testing.T) {
	testOnOff(t, ftpProxy, "127.0.0.1:2121")
}

func TestFTPAndHTTP(t *testing.T) {
	testWithHTTP(t, ftpProxy, "127.0.0.1:2121")
}

// Empty entries, as a list split from "a,,b," holds, are left out on every
// system.
func TestNoProxyEmptyEntries(t *testing.T) {
	reset, err := sysproxy.GetNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if len(reset) == 0 {
			sysproxy.OffNoProxy()
		} else {
			sysproxy.OnNoProxy(reset)
		}
	})

	err = sysproxy.OnNoProxy([]string{"a", "", "b", ""})
	if err != nil {
		t.Fatal(err)
	}
	got, err := sysproxy.GetNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b"}; !reflect.DeepEqual(want, got) {
		t.Fatalf("want %q, got %q", want, got)
	}

	err = sysproxy.OnNoProxy([]string{""})
	if err != nil {
		t.Fatal(err)
	}
	empty, err := sysproxy.GetNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("want empty, got %q", empty)
	}
}
