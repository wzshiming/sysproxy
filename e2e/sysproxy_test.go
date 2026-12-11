package e2e

import (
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
