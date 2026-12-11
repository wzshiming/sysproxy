package sysproxy

import (
	"errors"
	"fmt"
)

// Settings holds every proxy setting of the system this package knows. An
// empty field, or a false one, is a setting that is off.
//
// Get and Set read and write all of them at once, which makes it easy to put
// the settings back as they were:
//
//	saved, err := sysproxy.Get()
//	if err != nil {
//		return err
//	}
//	defer sysproxy.Set(saved)
type Settings struct {
	// HTTP, HTTPS, SOCKS and FTP are the host:port of each proxy.
	HTTP  string
	HTTPS string
	SOCKS string
	FTP   string
	// PAC is the URL of the proxy auto-config file.
	PAC string
	// NoProxy lists the hosts that bypass the proxies.
	NoProxy []string
	// AutoDetect is whether the automatic detection of the proxy is on.
	AutoDetect bool
}

// part is one setting of Settings and the functions of the system for it.
type part struct {
	name  string
	get   func(s *Settings) error
	isSet func(s Settings) bool
	on    func(s Settings) error
	off   func() error
}

// parts are the settings in the order Set turns them on. On Linux the
// desktop has one of the automatic detection, a PAC and the proxies in
// effect; Get never reports two of them there, and when s has more than one,
// Set leaves the one that comes last in effect.
var parts = []part{
	{
		name:  "AutoDetect",
		get:   func(s *Settings) (err error) { s.AutoDetect, err = GetAutoDetect(); return err },
		isSet: func(s Settings) bool { return s.AutoDetect },
		on:    func(s Settings) error { return OnAutoDetect() },
		off:   OffAutoDetect,
	},
	{
		name:  "PAC",
		get:   func(s *Settings) (err error) { s.PAC, err = GetPAC(); return err },
		isSet: func(s Settings) bool { return s.PAC != "" },
		on:    func(s Settings) error { return OnPAC(s.PAC) },
		off:   OffPAC,
	},
	{
		name:  "HTTP",
		get:   func(s *Settings) (err error) { s.HTTP, err = GetHTTP(); return err },
		isSet: func(s Settings) bool { return s.HTTP != "" },
		on:    func(s Settings) error { return OnHTTP(s.HTTP) },
		off:   OffHTTP,
	},
	{
		name:  "HTTPS",
		get:   func(s *Settings) (err error) { s.HTTPS, err = GetHTTPS(); return err },
		isSet: func(s Settings) bool { return s.HTTPS != "" },
		on:    func(s Settings) error { return OnHTTPS(s.HTTPS) },
		off:   OffHTTPS,
	},
	{
		name:  "SOCKS",
		get:   func(s *Settings) (err error) { s.SOCKS, err = GetSOCKS(); return err },
		isSet: func(s Settings) bool { return s.SOCKS != "" },
		on:    func(s Settings) error { return OnSOCKS(s.SOCKS) },
		off:   OffSOCKS,
	},
	{
		name:  "FTP",
		get:   func(s *Settings) (err error) { s.FTP, err = GetFTP(); return err },
		isSet: func(s Settings) bool { return s.FTP != "" },
		on:    func(s Settings) error { return OnFTP(s.FTP) },
		off:   OffFTP,
	},
	{
		name: "NoProxy",
		get: func(s *Settings) error {
			list, err := GetNoProxy()
			// So that Get reads Settings{} when every setting is off.
			if len(list) != 0 {
				s.NoProxy = list
			}
			return err
		},
		isSet: func(s Settings) bool { return len(s.NoProxy) != 0 },
		on:    func(s Settings) error { return OnNoProxy(s.NoProxy) },
		off:   OffNoProxy,
	},
}

// Get reads every proxy setting of the system. A setting the system does not
// support, such as the FTP proxy on macOS, is left off; when it supports
// none of them, Get returns ErrUnsupported.
func Get() (Settings, error) {
	var s Settings
	supported := false
	for _, p := range parts {
		err := p.get(&s)
		if errors.Is(err, ErrUnsupported) {
			continue
		}
		if err != nil {
			return Settings{}, fmt.Errorf("%s: %w", p.name, err)
		}
		supported = true
	}
	if !supported {
		return Settings{}, ErrUnsupported
	}
	return s, nil
}

// Set makes the proxy settings of the system those of s: it turns off each
// setting that is off in s, then turns on the others. A setting the system
// does not support is an error only when it is on in s. Set goes on past a
// setting that fails, so as to change as much as it can, and returns the
// first error.
func Set(s Settings) error {
	var first error
	keep := func(name string, err error) {
		if err != nil && first == nil {
			first = fmt.Errorf("%s: %w", name, err)
		}
	}
	for _, p := range parts {
		if p.isSet(s) {
			continue
		}
		err := p.off()
		if errors.Is(err, ErrUnsupported) {
			continue
		}
		keep(p.name, err)
	}
	for _, p := range parts {
		if p.isSet(s) {
			keep(p.name, p.on(s))
		}
	}
	return first
}
