package sysproxy

import (
	"errors"
	"time"
)

// ErrUnsupported is returned by every function on an operating system this
// package does not support, and on one where the setting cannot be changed:
// on Linux without gsettings or the proxy settings of GNOME, and for the FTP
// proxy on macOS. Test for it with errors.Is.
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

// OnHTTP sets the HTTP proxy of the system to address, a host:port.
func OnHTTP(address string) error { return onProxy(protocolHTTP, address) }

// OffHTTP turns the HTTP proxy of the system off.
func OffHTTP() error { return offProxy(protocolHTTP) }

// GetHTTP returns the address of the HTTP proxy of the system, or "" when it
// is off.
func GetHTTP() (string, error) { return getProxy(protocolHTTP) }

// OnHTTPS sets the HTTPS proxy of the system to address, a host:port.
func OnHTTPS(address string) error { return onProxy(protocolHTTPS, address) }

// OffHTTPS turns the HTTPS proxy of the system off.
func OffHTTPS() error { return offProxy(protocolHTTPS) }

// GetHTTPS returns the address of the HTTPS proxy of the system, or "" when
// it is off.
func GetHTTPS() (string, error) { return getProxy(protocolHTTPS) }

// OnSOCKS sets the SOCKS proxy of the system to address, a host:port.
func OnSOCKS(address string) error { return onProxy(protocolSOCKS, address) }

// OffSOCKS turns the SOCKS proxy of the system off.
func OffSOCKS() error { return offProxy(protocolSOCKS) }

// GetSOCKS returns the address of the SOCKS proxy of the system, or "" when
// it is off.
func GetSOCKS() (string, error) { return getProxy(protocolSOCKS) }

// OnFTP sets the FTP proxy of the system to address, a host:port.
func OnFTP(address string) error { return onProxy(protocolFTP, address) }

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
