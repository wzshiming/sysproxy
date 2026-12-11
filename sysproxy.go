package sysproxy

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// ErrUnsupported is returned by every function on an operating system this
// package does not support, and on one where the setting cannot be changed:
// on Linux outside KDE Plasma without gsettings or the proxy settings of
// GNOME, or with the memory backend of gsettings, which keeps nothing, and
// for the FTP proxy on macOS. Test for it with errors.Is.
//
// On Linux the settings of GNOME are changed through dconf, which needs the
// session bus of the user: a program run outside the desktop session, such as
// a system service or one under sudo, fails without DBUS_SESSION_BUS_ADDRESS.
// KDE Plasma is told by XDG_CURRENT_DESKTOP, or where that is not set by
// KDE_FULL_SESSION, KDE_SESSION_VERSION or DESKTOP_SESSION.
var ErrUnsupported = errors.New("sysproxy: unsupported operating system")

// CommandTimeout is how long a tool of the system, such as gsettings,
// networksetup or reg, may run before it is stopped and the function that
// ran it fails. Zero means no limit.
var CommandTimeout = 30 * time.Second

// The kinds of proxy that are set by address. Each system implements
// onProxy, offProxy and getProxy for them.
const (
	protocolHTTP  = "http"
	protocolHTTPS = "https"
	protocolSOCKS = "socks"
	protocolFTP   = "ftp"
)

// onAddress sets the proxy of a kind to address once the address is known to
// be good, so that every system refuses the same addresses, and none of them
// is left with a setting its tool took without putting a proxy in effect.
func onAddress(protocol, address string) error {
	address, err := normalizeAddress(address)
	if err != nil {
		return err
	}
	return onProxy(protocol, address)
}

// normalizeAddress checks that address is the host:port of a proxy, with a
// host and a port that is a number up to 65535, and returns it with the port
// as a plain number.
func normalizeAddress(address string) (string, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return "", fmt.Errorf("sysproxy: invalid proxy address %q: %w", address, err)
	}
	if host == "" {
		return "", fmt.Errorf("sysproxy: invalid proxy address %q: no host", address)
	}
	// What separates the proxies in the settings of a system cannot be
	// part of a host.
	if strings.ContainsAny(host, " \t\r\n;=,/") {
		return "", fmt.Errorf("sysproxy: invalid proxy address %q: invalid host %q", address, host)
	}
	// Port 0 is let through: a desktop can hold it, and Set has to be able
	// to put back what Get read.
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return "", fmt.Errorf("sysproxy: invalid proxy address %q: port %q is not a number up to 65535", address, port)
	}
	return net.JoinHostPort(host, strconv.FormatUint(n, 10)), nil
}

// OnHTTP sets the HTTP proxy of the system to address, a host:port. An address
// without a host, or whose port is not a number up to 65535, is an error.
func OnHTTP(address string) error { return onAddress(protocolHTTP, address) }

// OffHTTP turns the HTTP proxy of the system off.
func OffHTTP() error { return offProxy(protocolHTTP) }

// GetHTTP returns the address of the HTTP proxy of the system, or "" when it
// is off.
func GetHTTP() (string, error) { return getProxy(protocolHTTP) }

// OnHTTPS sets the HTTPS proxy of the system to address, a host:port. An address
// without a host, or whose port is not a number up to 65535, is an error.
func OnHTTPS(address string) error { return onAddress(protocolHTTPS, address) }

// OffHTTPS turns the HTTPS proxy of the system off.
func OffHTTPS() error { return offProxy(protocolHTTPS) }

// GetHTTPS returns the address of the HTTPS proxy of the system, or "" when
// it is off.
func GetHTTPS() (string, error) { return getProxy(protocolHTTPS) }

// OnSOCKS sets the SOCKS proxy of the system to address, a host:port. An address
// without a host, or whose port is not a number up to 65535, is an error.
func OnSOCKS(address string) error { return onAddress(protocolSOCKS, address) }

// OffSOCKS turns the SOCKS proxy of the system off.
func OffSOCKS() error { return offProxy(protocolSOCKS) }

// GetSOCKS returns the address of the SOCKS proxy of the system, or "" when
// it is off.
func GetSOCKS() (string, error) { return getProxy(protocolSOCKS) }

// OnFTP sets the FTP proxy of the system to address, a host:port. An address
// without a host, or whose port is not a number up to 65535, is an error.
func OnFTP(address string) error { return onAddress(protocolFTP, address) }

// OffFTP turns the FTP proxy of the system off.
func OffFTP() error { return offProxy(protocolFTP) }

// GetFTP returns the address of the FTP proxy of the system, or "" when it is
// off.
func GetFTP() (string, error) { return getProxy(protocolFTP) }

// nonEmpty returns the entries of list that are not empty.
func nonEmpty(list []string) []string {
	out := make([]string, 0, len(list))
	for _, item := range list {
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

// OnAutoDetect turns on the automatic detection of the proxy, with which the
// system looks for a proxy auto-config file on the network (WPAD).
//
// On Linux the desktop has one mode at a time, so turning it on puts the
// HTTP, HTTPS, SOCKS and FTP proxies and the PAC out of effect, and turning
// one of them on puts it out of effect. Elsewhere they are used together.
func OnAutoDetect() error { return onAutoDetect() }

// OffAutoDetect turns the automatic detection of the proxy off.
func OffAutoDetect() error { return offAutoDetect() }

// GetAutoDetect reports whether the automatic detection of the proxy is on.
func GetAutoDetect() (bool, error) { return getAutoDetect() }
