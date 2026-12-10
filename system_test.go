package sysproxy

import (
	"os"
	"reflect"
	"testing"
)

// The tests in this file change the proxy settings of the machine they run
// on, and put them back afterwards as well as the exported functions allow.
// They run only when asked to:
//
//	SYSPROXY_TEST_SYSTEM=1 go test ./...
func requireSystem(t *testing.T) {
	t.Helper()
	if os.Getenv("SYSPROXY_TEST_SYSTEM") == "" {
		t.Skip("changes the proxy settings of this machine; set SYSPROXY_TEST_SYSTEM=1 to run it")
	}
}

// keepProxy puts a proxy setting back to what it is now when the test ends.
func keepProxy(t *testing.T, name string, get func() (string, error), on func(string) error, off func() error) {
	t.Helper()
	old, err := get()
	if err != nil {
		t.Fatalf("Get%s: %v", name, err)
	}
	t.Cleanup(func() {
		var err error
		if old == "" {
			err = off()
		} else {
			err = on(old)
		}
		if err != nil {
			t.Errorf("restoring %s: %v", name, err)
		}
	})
}

func keepHTTP(t *testing.T)  { keepProxy(t, "HTTP", GetHTTP, OnHTTP, OffHTTP) }
func keepHTTPS(t *testing.T) { keepProxy(t, "HTTPS", GetHTTPS, OnHTTPS, OffHTTPS) }
func keepPAC(t *testing.T)   { keepProxy(t, "PAC", GetPAC, OnPAC, OffPAC) }

func wantProxy(t *testing.T, name string, get func() (string, error), want string) {
	t.Helper()
	got, err := get()
	if err != nil {
		t.Fatalf("Get%s: %v", name, err)
	}
	if got != want {
		t.Fatalf("Get%s() = %q, want %q", name, got, want)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestSystemHTTP(t *testing.T) {
	requireSystem(t)
	keepHTTP(t)

	must(t, OnHTTP("127.0.0.1:1080"))
	wantProxy(t, "HTTP", GetHTTP, "127.0.0.1:1080")
	must(t, OnHTTP("[::1]:1081"))
	wantProxy(t, "HTTP", GetHTTP, "[::1]:1081")
	must(t, OffHTTP())
	wantProxy(t, "HTTP", GetHTTP, "")
	// Off is not an error when it is off already.
	must(t, OffHTTP())
}

func TestSystemHTTPS(t *testing.T) {
	requireSystem(t)
	keepHTTPS(t)

	must(t, OnHTTPS("127.0.0.1:1080"))
	wantProxy(t, "HTTPS", GetHTTPS, "127.0.0.1:1080")
	must(t, OffHTTPS())
	wantProxy(t, "HTTPS", GetHTTPS, "")
	must(t, OffHTTPS())
}

// One kind of proxy is not the other: each is reported, and turned off, by
// itself.
func TestSystemHTTPAndHTTPS(t *testing.T) {
	requireSystem(t)
	keepHTTP(t)
	keepHTTPS(t)

	must(t, OffHTTP())
	must(t, OffHTTPS())

	must(t, OnHTTPS("127.0.0.1:1443"))
	wantProxy(t, "HTTP", GetHTTP, "")
	wantProxy(t, "HTTPS", GetHTTPS, "127.0.0.1:1443")

	must(t, OnHTTP("127.0.0.1:1080"))
	wantProxy(t, "HTTP", GetHTTP, "127.0.0.1:1080")
	wantProxy(t, "HTTPS", GetHTTPS, "127.0.0.1:1443")

	must(t, OffHTTPS())
	wantProxy(t, "HTTP", GetHTTP, "127.0.0.1:1080")
	wantProxy(t, "HTTPS", GetHTTPS, "")

	must(t, OffHTTP())
	wantProxy(t, "HTTP", GetHTTP, "")
	wantProxy(t, "HTTPS", GetHTTPS, "")
}

func TestSystemPAC(t *testing.T) {
	requireSystem(t)
	keepPAC(t)

	const pac = "http://127.0.0.1:1080/proxy.pac"
	must(t, OnPAC(pac))
	wantProxy(t, "PAC", GetPAC, pac)
	must(t, OffPAC())
	wantProxy(t, "PAC", GetPAC, "")
	must(t, OffPAC())
}

// Turning the PAC URL off leaves a manual proxy on, and the other way round.
func TestSystemPACAndHTTP(t *testing.T) {
	requireSystem(t)
	keepHTTP(t)
	keepPAC(t)

	const pac = "http://127.0.0.1:1080/proxy.pac"
	must(t, OffHTTP())
	must(t, OffPAC())

	must(t, OnPAC(pac))
	must(t, OnHTTP("127.0.0.1:1080"))
	must(t, OffPAC())
	wantProxy(t, "PAC", GetPAC, "")
	wantProxy(t, "HTTP", GetHTTP, "127.0.0.1:1080")

	must(t, OnPAC(pac))
	must(t, OffHTTP())
	wantProxy(t, "PAC", GetPAC, pac)
	wantProxy(t, "HTTP", GetHTTP, "")

	must(t, OffPAC())
	wantProxy(t, "PAC", GetPAC, "")
}

func TestSystemNoProxy(t *testing.T) {
	requireSystem(t)

	old, err := GetNoProxy()
	must(t, err)
	t.Cleanup(func() {
		if err := OnNoProxy(old); err != nil {
			t.Errorf("restoring NoProxy: %v", err)
		}
	})
	t.Logf("the bypass list of this machine: %q", old)

	list := []string{"localhost", "127.0.0.0/8", "*.example.com", "o'brien.test"}
	must(t, OnNoProxy(list))
	got, err := GetNoProxy()
	must(t, err)
	if !reflect.DeepEqual(got, list) {
		t.Fatalf("GetNoProxy() = %q, want %q", got, list)
	}

	must(t, OffNoProxy())
	got, err = GetNoProxy()
	must(t, err)
	if len(got) != 0 {
		t.Fatalf("GetNoProxy() = %q, want none", got)
	}

	// An empty list is the same as Off.
	must(t, OnNoProxy(list[:1]))
	must(t, OnNoProxy(nil))
	got, err = GetNoProxy()
	must(t, err)
	if len(got) != 0 {
		t.Fatalf("GetNoProxy() = %q, want none", got)
	}
}
