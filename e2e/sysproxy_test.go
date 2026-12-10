package e2e

import (
	"reflect"
	"testing"

	"github.com/wzshiming/sysproxy"
)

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

func keepHTTP(t *testing.T) {
	keepProxy(t, "HTTP", sysproxy.GetHTTP, sysproxy.OnHTTP, sysproxy.OffHTTP)
}

func keepHTTPS(t *testing.T) {
	keepProxy(t, "HTTPS", sysproxy.GetHTTPS, sysproxy.OnHTTPS, sysproxy.OffHTTPS)
}

func keepPAC(t *testing.T) {
	keepProxy(t, "PAC", sysproxy.GetPAC, sysproxy.OnPAC, sysproxy.OffPAC)
}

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

func TestHTTP(t *testing.T) {
	keepHTTP(t)

	must(t, sysproxy.OnHTTP("127.0.0.1:1080"))
	wantProxy(t, "HTTP", sysproxy.GetHTTP, "127.0.0.1:1080")
	must(t, sysproxy.OnHTTP("[::1]:1081"))
	wantProxy(t, "HTTP", sysproxy.GetHTTP, "[::1]:1081")
	must(t, sysproxy.OffHTTP())
	wantProxy(t, "HTTP", sysproxy.GetHTTP, "")
	// Off is not an error when it is off already.
	must(t, sysproxy.OffHTTP())
}

func TestHTTPS(t *testing.T) {
	keepHTTPS(t)

	must(t, sysproxy.OnHTTPS("127.0.0.1:1080"))
	wantProxy(t, "HTTPS", sysproxy.GetHTTPS, "127.0.0.1:1080")
	must(t, sysproxy.OffHTTPS())
	wantProxy(t, "HTTPS", sysproxy.GetHTTPS, "")
	must(t, sysproxy.OffHTTPS())
}

// One kind of proxy is not the other: each is reported, and turned off, by
// itself.
func TestHTTPAndHTTPS(t *testing.T) {
	keepHTTP(t)
	keepHTTPS(t)

	must(t, sysproxy.OffHTTP())
	must(t, sysproxy.OffHTTPS())

	must(t, sysproxy.OnHTTPS("127.0.0.1:1443"))
	wantProxy(t, "HTTP", sysproxy.GetHTTP, "")
	wantProxy(t, "HTTPS", sysproxy.GetHTTPS, "127.0.0.1:1443")

	must(t, sysproxy.OnHTTP("127.0.0.1:1080"))
	wantProxy(t, "HTTP", sysproxy.GetHTTP, "127.0.0.1:1080")
	wantProxy(t, "HTTPS", sysproxy.GetHTTPS, "127.0.0.1:1443")

	must(t, sysproxy.OffHTTPS())
	wantProxy(t, "HTTP", sysproxy.GetHTTP, "127.0.0.1:1080")
	wantProxy(t, "HTTPS", sysproxy.GetHTTPS, "")

	must(t, sysproxy.OffHTTP())
	wantProxy(t, "HTTP", sysproxy.GetHTTP, "")
	wantProxy(t, "HTTPS", sysproxy.GetHTTPS, "")
}

func TestPAC(t *testing.T) {
	keepPAC(t)

	const pac = "http://127.0.0.1:1080/proxy.pac"
	must(t, sysproxy.OnPAC(pac))
	wantProxy(t, "PAC", sysproxy.GetPAC, pac)
	must(t, sysproxy.OffPAC())
	wantProxy(t, "PAC", sysproxy.GetPAC, "")
	must(t, sysproxy.OffPAC())
}

// Turning the PAC URL off leaves a manual proxy on, and the other way round.
func TestPACAndHTTP(t *testing.T) {
	keepHTTP(t)
	keepPAC(t)

	const pac = "http://127.0.0.1:1080/proxy.pac"
	must(t, sysproxy.OffHTTP())
	must(t, sysproxy.OffPAC())

	must(t, sysproxy.OnPAC(pac))
	must(t, sysproxy.OnHTTP("127.0.0.1:1080"))
	must(t, sysproxy.OffPAC())
	wantProxy(t, "PAC", sysproxy.GetPAC, "")
	wantProxy(t, "HTTP", sysproxy.GetHTTP, "127.0.0.1:1080")

	must(t, sysproxy.OnPAC(pac))
	must(t, sysproxy.OffHTTP())
	wantProxy(t, "PAC", sysproxy.GetPAC, pac)
	wantProxy(t, "HTTP", sysproxy.GetHTTP, "")

	must(t, sysproxy.OffPAC())
	wantProxy(t, "PAC", sysproxy.GetPAC, "")
}

func TestNoProxy(t *testing.T) {
	old, err := sysproxy.GetNoProxy()
	must(t, err)
	t.Cleanup(func() {
		if err := sysproxy.OnNoProxy(old); err != nil {
			t.Errorf("restoring NoProxy: %v", err)
		}
	})
	t.Logf("the bypass list of this machine: %q", old)

	list := []string{"localhost", "127.0.0.0/8", "*.example.com", "o'brien.test"}
	must(t, sysproxy.OnNoProxy(list))
	got, err := sysproxy.GetNoProxy()
	must(t, err)
	if !reflect.DeepEqual(got, list) {
		t.Fatalf("GetNoProxy() = %q, want %q", got, list)
	}

	must(t, sysproxy.OffNoProxy())
	got, err = sysproxy.GetNoProxy()
	must(t, err)
	if len(got) != 0 {
		t.Fatalf("GetNoProxy() = %q, want none", got)
	}

	// An empty list is the same as Off.
	must(t, sysproxy.OnNoProxy(list[:1]))
	must(t, sysproxy.OnNoProxy(nil))
	got, err = sysproxy.GetNoProxy()
	must(t, err)
	if len(got) != 0 {
		t.Fatalf("GetNoProxy() = %q, want none", got)
	}
}
