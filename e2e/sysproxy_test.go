package e2e

import (
	"errors"
	"reflect"
	"testing"

	"github.com/wzshiming/sysproxy"
)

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
	reset, err := sysproxy.GetPAC()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if reset == "" {
			sysproxy.OffPAC()
		} else {
			sysproxy.OnPAC(reset)
		}
	})

	pac := "http://127.0.0.1:1080"
	err = sysproxy.OnPAC(pac)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sysproxy.GetPAC()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(pac, got) {
		t.Fatalf("want %q, got %q", pac, got)
	}

	err = sysproxy.OffPAC()
	if err != nil {
		t.Fatal(err)
	}
	ori, err := sysproxy.GetPAC()
	if err != nil {
		t.Fatal(err)
	}
	if ori != "" {
		t.Fatalf("want empty, got %q", ori)
	}
}

func TestHTTP(t *testing.T) {
	reset, err := sysproxy.GetHTTP()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if reset == "" {
			sysproxy.OffHTTP()
		} else {
			sysproxy.OnHTTP(reset)
		}
	})

	address := "127.0.0.1:1080"
	err = sysproxy.OnHTTP(address)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sysproxy.GetHTTP()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(address, got) {
		t.Fatalf("want %q, got %q", address, got)
	}

	err = sysproxy.OffHTTP()
	if err != nil {
		t.Fatal(err)
	}
	ori, err := sysproxy.GetHTTP()
	if err != nil {
		t.Fatal(err)
	}
	if ori != "" {
		t.Fatalf("want empty, got %q", ori)
	}
}

func TestHTTPS(t *testing.T) {
	reset, err := sysproxy.GetHTTPS()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if reset == "" {
			sysproxy.OffHTTPS()
		} else {
			sysproxy.OnHTTPS(reset)
		}
	})

	address := "127.0.0.1:1080"
	err = sysproxy.OnHTTPS(address)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sysproxy.GetHTTPS()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(address, got) {
		t.Fatalf("want %q, got %q", address, got)
	}

	err = sysproxy.OffHTTPS()
	if err != nil {
		t.Fatal(err)
	}
	ori, err := sysproxy.GetHTTPS()
	if err != nil {
		t.Fatal(err)
	}
	if ori != "" {
		t.Fatalf("want empty, got %q", ori)
	}
}

func TestSOCKS(t *testing.T) {
	reset, err := sysproxy.GetSOCKS()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if reset == "" {
			sysproxy.OffSOCKS()
		} else {
			sysproxy.OnSOCKS(reset)
		}
	})

	address := "127.0.0.1:1080"
	err = sysproxy.OnSOCKS(address)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sysproxy.GetSOCKS()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(address, got) {
		t.Fatalf("want %q, got %q", address, got)
	}

	err = sysproxy.OffSOCKS()
	if err != nil {
		t.Fatal(err)
	}
	ori, err := sysproxy.GetSOCKS()
	if err != nil {
		t.Fatal(err)
	}
	if ori != "" {
		t.Fatalf("want empty, got %q", ori)
	}
}

// The SOCKS proxy and the HTTP proxy are turned on and off each by itself.
func TestSOCKSAndHTTP(t *testing.T) {
	resetHTTP, err := sysproxy.GetHTTP()
	if err != nil {
		t.Fatal(err)
	}
	resetSOCKS, err := sysproxy.GetSOCKS()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if resetHTTP == "" {
			sysproxy.OffHTTP()
		} else {
			sysproxy.OnHTTP(resetHTTP)
		}
		if resetSOCKS == "" {
			sysproxy.OffSOCKS()
		} else {
			sysproxy.OnSOCKS(resetSOCKS)
		}
	})

	want := func(name string, get func() (string, error), want string) {
		t.Helper()
		got, err := get()
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("%s: want %q, got %q", name, want, got)
		}
	}

	if err := sysproxy.OnSOCKS("127.0.0.1:1080"); err != nil {
		t.Fatal(err)
	}
	if err := sysproxy.OnHTTP("127.0.0.1:8080"); err != nil {
		t.Fatal(err)
	}
	want("GetSOCKS", sysproxy.GetSOCKS, "127.0.0.1:1080")
	want("GetHTTP", sysproxy.GetHTTP, "127.0.0.1:8080")

	if err := sysproxy.OffHTTP(); err != nil {
		t.Fatal(err)
	}
	want("GetSOCKS", sysproxy.GetSOCKS, "127.0.0.1:1080")
	want("GetHTTP", sysproxy.GetHTTP, "")

	if err := sysproxy.OnHTTP("127.0.0.1:8080"); err != nil {
		t.Fatal(err)
	}
	if err := sysproxy.OffSOCKS(); err != nil {
		t.Fatal(err)
	}
	want("GetSOCKS", sysproxy.GetSOCKS, "")
	want("GetHTTP", sysproxy.GetHTTP, "127.0.0.1:8080")
}

func TestFTP(t *testing.T) {
	reset, err := sysproxy.GetFTP()
	if errors.Is(err, sysproxy.ErrUnsupported) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if reset == "" {
			sysproxy.OffFTP()
		} else {
			sysproxy.OnFTP(reset)
		}
	})

	address := "127.0.0.1:2121"
	err = sysproxy.OnFTP(address)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sysproxy.GetFTP()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(address, got) {
		t.Fatalf("want %q, got %q", address, got)
	}

	err = sysproxy.OffFTP()
	if err != nil {
		t.Fatal(err)
	}
	ori, err := sysproxy.GetFTP()
	if err != nil {
		t.Fatal(err)
	}
	if ori != "" {
		t.Fatalf("want empty, got %q", ori)
	}
}

// The FTP proxy and the HTTP proxy are turned on and off each by itself.
func TestFTPAndHTTP(t *testing.T) {
	resetHTTP, err := sysproxy.GetHTTP()
	if err != nil {
		t.Fatal(err)
	}
	resetFTP, err := sysproxy.GetFTP()
	if errors.Is(err, sysproxy.ErrUnsupported) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if resetHTTP == "" {
			sysproxy.OffHTTP()
		} else {
			sysproxy.OnHTTP(resetHTTP)
		}
		if resetFTP == "" {
			sysproxy.OffFTP()
		} else {
			sysproxy.OnFTP(resetFTP)
		}
	})

	want := func(name string, get func() (string, error), want string) {
		t.Helper()
		got, err := get()
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("%s: want %q, got %q", name, want, got)
		}
	}

	if err := sysproxy.OnFTP("127.0.0.1:2121"); err != nil {
		t.Fatal(err)
	}
	if err := sysproxy.OnHTTP("127.0.0.1:8080"); err != nil {
		t.Fatal(err)
	}
	want("GetFTP", sysproxy.GetFTP, "127.0.0.1:2121")
	want("GetHTTP", sysproxy.GetHTTP, "127.0.0.1:8080")

	if err := sysproxy.OffHTTP(); err != nil {
		t.Fatal(err)
	}
	want("GetFTP", sysproxy.GetFTP, "127.0.0.1:2121")
	want("GetHTTP", sysproxy.GetHTTP, "")

	if err := sysproxy.OnHTTP("127.0.0.1:8080"); err != nil {
		t.Fatal(err)
	}
	if err := sysproxy.OffFTP(); err != nil {
		t.Fatal(err)
	}
	want("GetFTP", sysproxy.GetFTP, "")
	want("GetHTTP", sysproxy.GetHTTP, "127.0.0.1:8080")
}
