package e2e

import (
	"reflect"
	"testing"

	"github.com/wzshiming/sysproxy"
)

// Set writes what Get reads back, and Get and Set together put the settings
// back as they were.
func TestSettings(t *testing.T) {
	saved, err := sysproxy.Get()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := sysproxy.Set(saved); err != nil {
			t.Error(err)
		}
		got, err := sysproxy.Get()
		if err != nil {
			t.Error(err)
		} else if !reflect.DeepEqual(got, saved) {
			t.Errorf("Get() = %+v after putting back %+v", got, saved)
		}
	})

	tests := []sysproxy.Settings{
		{
			HTTP:    "127.0.0.1:8080",
			HTTPS:   "127.0.0.1:8443",
			SOCKS:   "127.0.0.1:1080",
			NoProxy: []string{"localhost", "127.0.0.1"},
		},
		{PAC: "http://127.0.0.1:1080/proxy.pac"},
		{SOCKS: "127.0.0.1:1081"},
		{AutoDetect: true},
		// The proxies take the place of the automatic detection.
		{HTTP: "127.0.0.1:8080"},
		{AutoDetect: true, NoProxy: []string{"localhost"}},
		// Every setting off.
		{},
	}
	for _, want := range tests {
		if err := sysproxy.Set(want); err != nil {
			t.Fatalf("Set(%+v): %v", want, err)
		}
		got, err := sysproxy.Get()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Get() = %+v after Set(%+v)", got, want)
		}
	}
}
