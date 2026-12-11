package e2e

import (
	"testing"
)

// An address that is no host:port is refused on every system, and changes
// nothing. GNOME used to take one without a host and leave no proxy in
// effect.
func TestInvalidAddress(t *testing.T) {
	for _, s := range []setting{httpProxy, httpsProxy, socksProxy} {
		s.restore(t)
		s.turnOn(t, "127.0.0.1:1080")
		for _, address := range []string{":8080", "127.0.0.1", "127.0.0.1:http", "127.0.0.1:99999", "http://127.0.0.1:8080"} {
			if err := s.on(address); err == nil {
				t.Errorf("On%s(%q) did not fail", s.name, address)
			}
			s.want(t, "127.0.0.1:1080")
		}
		s.turnOff(t)
	}
}
