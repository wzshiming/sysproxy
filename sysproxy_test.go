package sysproxy

import (
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// testBackend checks the behaviour every backend must have. The backends run
// against a fake of their tool, so this works on any system.
//
// exclusivePAC says that the PAC URL and the manual proxies cannot be in
// effect together, as in GNOME.
func testBackend(t *testing.T, b backend, exclusivePAC bool) {
	t.Helper()

	wantProxy := func(kind, want string) {
		t.Helper()
		got, err := b.getProxy(kind)
		if err != nil {
			t.Fatalf("getProxy(%q): %v", kind, err)
		}
		if got != want {
			t.Fatalf("getProxy(%q) = %q, want %q", kind, got, want)
		}
	}
	wantPAC := func(want string) {
		t.Helper()
		got, err := b.getPAC()
		if err != nil {
			t.Fatalf("getPAC: %v", err)
		}
		if got != want {
			t.Fatalf("getPAC() = %q, want %q", got, want)
		}
	}
	wantNoProxy := func(want ...string) {
		t.Helper()
		got, err := b.getNoProxy()
		if err != nil {
			t.Fatalf("getNoProxy: %v", err)
		}
		if len(got) != 0 || len(want) != 0 {
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("getNoProxy() = %q, want %q", got, want)
			}
		}
	}
	do := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	const pac = "http://127.0.0.1:1080/proxy.pac"

	// Nothing is in effect to begin with, and turning it off is not an error.
	wantProxy(kindHTTP, "")
	wantProxy(kindHTTPS, "")
	wantPAC("")
	do(b.clearProxy(kindHTTP))
	do(b.clearProxy(kindHTTPS))
	do(b.clearPAC())

	// One kind of proxy does not show up as the other.
	do(b.setProxy(kindHTTP, "127.0.0.1", "8080"))
	wantProxy(kindHTTP, "127.0.0.1:8080")
	wantProxy(kindHTTPS, "")
	do(b.clearProxy(kindHTTP))
	do(b.setProxy(kindHTTPS, "::1", "8443"))
	wantProxy(kindHTTP, "")
	wantProxy(kindHTTPS, "[::1]:8443")

	// Turning one off leaves the other on.
	do(b.setProxy(kindHTTP, "proxy.example.com", "3128"))
	wantProxy(kindHTTP, "proxy.example.com:3128")
	wantProxy(kindHTTPS, "[::1]:8443")
	do(b.clearProxy(kindHTTPS))
	wantProxy(kindHTTP, "proxy.example.com:3128")
	wantProxy(kindHTTPS, "")
	do(b.clearProxy(kindHTTP))
	wantProxy(kindHTTP, "")
	wantProxy(kindHTTPS, "")

	// The PAC URL on its own.
	do(b.setPAC(pac))
	wantPAC(pac)
	wantProxy(kindHTTP, "")
	do(b.clearPAC())
	wantPAC("")

	// Turning the PAC URL off leaves a manual proxy on.
	do(b.setPAC(pac))
	do(b.setProxy(kindHTTP, "127.0.0.1", "8080"))
	if exclusivePAC {
		wantPAC("")
	} else {
		wantPAC(pac)
	}
	do(b.clearPAC())
	wantPAC("")
	wantProxy(kindHTTP, "127.0.0.1:8080")

	// Turning a manual proxy off leaves the PAC URL on.
	do(b.setPAC(pac))
	if exclusivePAC {
		wantProxy(kindHTTP, "")
	} else {
		wantProxy(kindHTTP, "127.0.0.1:8080")
	}
	do(b.clearProxy(kindHTTP))
	wantPAC(pac)
	wantProxy(kindHTTP, "")
	do(b.clearPAC())
	wantPAC("")

	// The bypass list.
	hosts := []string{"localhost", "127.0.0.0/8", "*.example.com", "o'brien.test"}
	do(b.setNoProxy(hosts))
	wantNoProxy(hosts...)
	do(b.setNoProxy([]string{"only.example.com"}))
	wantNoProxy("only.example.com")
	do(b.setNoProxy(nil))
	wantNoProxy()
}

// recorder is a backend that records how it was called.
type recorder struct {
	calls   []string
	noProxy []string
}

func (r *recorder) call(format string, arg ...string) {
	r.calls = append(r.calls, format+"("+strings.Join(arg, ",")+")")
}

func (r *recorder) setProxy(kind, host, port string) error {
	r.call("setProxy", kind, host, port)
	return nil
}

func (r *recorder) clearProxy(kind string) error {
	r.call("clearProxy", kind)
	return nil
}

func (r *recorder) getProxy(kind string) (string, error) {
	r.call("getProxy", kind)
	return kind + ".example.com:1", nil
}

func (r *recorder) setPAC(url string) error {
	r.call("setPAC", url)
	return nil
}

func (r *recorder) clearPAC() error {
	r.call("clearPAC")
	return nil
}

func (r *recorder) getPAC() (string, error) {
	r.call("getPAC")
	return "http://pac.example.com/", nil
}

func (r *recorder) setNoProxy(list []string) error {
	r.call("setNoProxy", list...)
	r.noProxy = list
	return nil
}

func (r *recorder) getNoProxy() ([]string, error) {
	r.call("getNoProxy")
	return r.noProxy, nil
}

// useBackend makes the exported functions work on b for the rest of the test.
func useBackend(t *testing.T, b backend) {
	old := impl
	impl = b
	t.Cleanup(func() { impl = old })
}

func TestAPI(t *testing.T) {
	r := &recorder{}
	useBackend(t, r)

	steps := []struct {
		name string
		do   func() error
		want string
	}{
		{"OnHTTP", func() error { return OnHTTP("127.0.0.1:8080") }, "setProxy(http,127.0.0.1,8080)"},
		{"OnHTTPS", func() error { return OnHTTPS("[::1]:8443") }, "setProxy(https,::1,8443)"},
		{"OffHTTP", OffHTTP, "clearProxy(http)"},
		{"OffHTTPS", OffHTTPS, "clearProxy(https)"},
		{"OnPAC", func() error { return OnPAC("http://pac.example.com/") }, "setPAC(http://pac.example.com/)"},
		{"OffPAC", OffPAC, "clearPAC()"},
		{"OnNoProxy", func() error { return OnNoProxy([]string{"a", "", " b ", " "}) }, "setNoProxy(a,b)"},
		{"OffNoProxy", OffNoProxy, "setNoProxy()"},
	}
	for _, step := range steps {
		r.calls = nil
		if err := step.do(); err != nil {
			t.Errorf("%s: %v", step.name, err)
		}
		if want := []string{step.want}; !reflect.DeepEqual(r.calls, want) {
			t.Errorf("%s called %q, want %q", step.name, r.calls, want)
		}
	}

	if got, err := GetHTTP(); err != nil || got != "http.example.com:1" {
		t.Errorf("GetHTTP() = %q, %v", got, err)
	}
	if got, err := GetHTTPS(); err != nil || got != "https.example.com:1" {
		t.Errorf("GetHTTPS() = %q, %v", got, err)
	}
	if got, err := GetPAC(); err != nil || got != "http://pac.example.com/" {
		t.Errorf("GetPAC() = %q, %v", got, err)
	}
	// An empty list is empty, not nil, whatever the backend returns.
	if got, err := GetNoProxy(); err != nil || got == nil || len(got) != 0 {
		t.Errorf("GetNoProxy() = %#v, %v, want an empty list", got, err)
	}
}

func TestAPIRejectsBadArguments(t *testing.T) {
	r := &recorder{}
	useBackend(t, r)

	for _, address := range []string{
		"",
		"127.0.0.1",
		":8080",
		"127.0.0.1:",
		"127.0.0.1:http",
		"127.0.0.1:0",
		"127.0.0.1:65536",
		"::1:8080",
		"http://127.0.0.1:8080",
	} {
		if err := OnHTTP(address); err == nil {
			t.Errorf("OnHTTP(%q) did not fail", address)
		}
		if err := OnHTTPS(address); err == nil {
			t.Errorf("OnHTTPS(%q) did not fail", address)
		}
	}
	if err := OnPAC(" "); err == nil {
		t.Error(`OnPAC(" ") did not fail`)
	}
	if len(r.calls) != 0 {
		t.Errorf("the backend was called with bad arguments: %q", r.calls)
	}
}

func TestCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}

	// What the tool writes to standard error is not part of its answer.
	out, err := command("sh", "-c", "echo warning >&2; echo ' answer '")
	if err != nil {
		t.Fatal(err)
	}
	if out != "answer" {
		t.Errorf("command returned %q, want %q", out, "answer")
	}

	// A failure carries what the tool said about it.
	_, err = command("sh", "-c", "echo broken >&2; exit 3")
	if err == nil || !strings.Contains(err.Error(), "broken") {
		t.Errorf("command failed with %v, want the message of the tool", err)
	}
	_, err = command("sh", "-c", "echo told on stdout; exit 3")
	if err == nil || !strings.Contains(err.Error(), "told on stdout") {
		t.Errorf("command failed with %v, want the message of the tool", err)
	}

	var exit interface{ ExitCode() int }
	if !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Errorf("command failed with %v, want the exit status to be kept", err)
	}
}
