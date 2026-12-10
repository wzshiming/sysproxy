// Package sysproxy reads and changes the proxy settings of the operating
// system: the HTTP proxy, the HTTPS proxy, the proxy auto-config (PAC) URL and
// the list of hosts that bypass the proxy.
//
// It drives the tools that ship with each system and needs nothing else:
//
//   - Linux: gsettings, so GNOME and the desktops that share its settings.
//   - macOS: networksetup, for the network service that is in use.
//   - Windows: reg.exe and WinINet, for the current user.
//
// On any other system every function returns ErrUnsupported.
//
// Turning one kind of proxy off leaves the others as they are. The one limit
// comes from GNOME, which has a single switch for "manual" and "automatic":
// there OnPAC takes over from the HTTP and HTTPS proxies and OnHTTP or OnHTTPS
// takes over from the PAC URL.
package sysproxy

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// ErrUnsupported is returned by every function on an operating system this
// package has no backend for.
var ErrUnsupported = errors.New("sysproxy: unsupported operating system")

// The kinds of manual proxy this package manages.
const (
	kindHTTP  = "http"
	kindHTTPS = "https"
)

// backend is what each operating system implements. The exported functions
// validate their arguments and then call impl, the backend for this system.
type backend interface {
	setProxy(kind, host, port string) error
	clearProxy(kind string) error
	// getProxy returns "" when no proxy of that kind is in effect.
	getProxy(kind string) (string, error)

	setPAC(url string) error
	clearPAC() error
	// getPAC returns "" when no PAC URL is in effect.
	getPAC() (string, error)

	// setNoProxy replaces the bypass list; an empty list clears it.
	setNoProxy(list []string) error
	getNoProxy() ([]string, error)
}

// runner runs a native command and returns its standard output. The backends
// take one so that tests can stand in for the real tools.
type runner func(name string, arg ...string) (string, error)

// OnHTTP makes address, a "host:port" pair, the system HTTP proxy.
func OnHTTP(address string) error {
	return on(kindHTTP, address)
}

// OffHTTP turns the system HTTP proxy off.
func OffHTTP() error {
	return impl.clearProxy(kindHTTP)
}

// GetHTTP returns the system HTTP proxy as "host:port", or "" if there is
// none in effect.
func GetHTTP() (string, error) {
	return impl.getProxy(kindHTTP)
}

// OnHTTPS makes address, a "host:port" pair, the system HTTPS proxy.
func OnHTTPS(address string) error {
	return on(kindHTTPS, address)
}

// OffHTTPS turns the system HTTPS proxy off.
func OffHTTPS() error {
	return impl.clearProxy(kindHTTPS)
}

// GetHTTPS returns the system HTTPS proxy as "host:port", or "" if there is
// none in effect.
func GetHTTPS() (string, error) {
	return impl.getProxy(kindHTTPS)
}

// OnPAC makes the system fetch its proxy configuration from the PAC file at
// url.
func OnPAC(url string) error {
	if strings.TrimSpace(url) == "" {
		return errors.New("sysproxy: empty PAC URL")
	}
	return impl.setPAC(url)
}

// OffPAC stops the system from using a PAC file.
func OffPAC() error {
	return impl.clearPAC()
}

// GetPAC returns the URL of the PAC file the system uses, or "" if there is
// none in effect.
func GetPAC() (string, error) {
	return impl.getPAC()
}

// OnNoProxy replaces the list of hosts that bypass the proxy. Empty entries
// are dropped; a list with nothing left in it clears the setting, like
// OffNoProxy. What an entry may look like (a domain, a wildcard, a network)
// is up to the operating system.
func OnNoProxy(list []string) error {
	return impl.setNoProxy(compact(list))
}

// OffNoProxy empties the list of hosts that bypass the proxy.
func OffNoProxy() error {
	return impl.setNoProxy(nil)
}

// GetNoProxy returns the list of hosts that bypass the proxy. It is empty,
// never nil, when there are none.
func GetNoProxy() ([]string, error) {
	list, err := impl.getNoProxy()
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []string{}
	}
	return list, nil
}

func on(kind, address string) error {
	host, port, err := splitAddress(address)
	if err != nil {
		return err
	}
	return impl.setProxy(kind, host, port)
}

// splitAddress checks that address is a usable "host:port" and splits it.
func splitAddress(address string) (host, port string, err error) {
	host, port, err = net.SplitHostPort(address)
	if err != nil {
		return "", "", fmt.Errorf("sysproxy: invalid proxy address %q: %w", address, err)
	}
	if host == "" {
		return "", "", fmt.Errorf("sysproxy: invalid proxy address %q: missing host", address)
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return "", "", fmt.Errorf("sysproxy: invalid proxy address %q: port must be a number from 1 to 65535", address)
	}
	return host, port, nil
}

// compact returns the entries of list that are not blank, trimmed.
func compact(list []string) []string {
	out := make([]string, 0, len(list))
	for _, item := range list {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}
