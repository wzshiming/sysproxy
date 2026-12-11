package e2e

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/wzshiming/sysproxy"
)

// enabledServices lists the enabled network services, straight from
// networksetup.
func enabledServices(t *testing.T) []string {
	t.Helper()
	out, err := exec.Command("networksetup", "-listnetworkserviceorder").Output()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	name := regexp.MustCompile(`^\((\d+)\)\s*(.*)$`)
	for _, line := range strings.Split(string(out), "\n") {
		if m := name.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			names = append(names, m[2])
		}
	}
	if len(names) == 0 {
		t.Fatalf("no enabled network service in:\n%s", out)
	}
	return names
}

func webProxy(t *testing.T, service string) string {
	t.Helper()
	out, err := exec.Command("networksetup", "-getwebproxy", service).Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// The proxy is set on every enabled network service, so that it holds
// whichever network the machine is on.
func TestAllServices(t *testing.T) {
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

	services := enabledServices(t)
	t.Logf("enabled network services: %q", services)

	if err := sysproxy.OnHTTP("127.0.0.1:8080"); err != nil {
		t.Fatal(err)
	}
	for _, s := range services {
		out := webProxy(t, s)
		if !strings.Contains(out, "Enabled: Yes") || !strings.Contains(out, "Server: 127.0.0.1") || !strings.Contains(out, "Port: 8080") {
			t.Errorf("%s after OnHTTP:\n%s", s, out)
		}
	}

	if err := sysproxy.OffHTTP(); err != nil {
		t.Fatal(err)
	}
	for _, s := range services {
		if out := webProxy(t, s); !strings.Contains(out, "Enabled: No") {
			t.Errorf("%s after OffHTTP:\n%s", s, out)
		}
	}
}
