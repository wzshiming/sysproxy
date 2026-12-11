package sysproxy

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	scheme = "org.gnome.system.proxy"
)

// On KDE Plasma the proxy settings are those of KDE, in kde_linux.go, and
// elsewhere those of GNOME, which gsettings reads and writes.

// protocols are the kinds of proxy of manual mode, each with a schema of its
// own under scheme.
var protocols = []string{protocolHTTP, protocolHTTPS, protocolSOCKS, protocolFTP}

func OnNoProxy(list []string) error {
	if k, ok := kdeDesktop(); ok {
		return k.onNoProxy(list)
	}
	return set("", "ignore-hosts", formatStrings(list))
}

func OffNoProxy() error {
	return OnNoProxy(nil)
}

func GetNoProxy() ([]string, error) {
	if k, ok := kdeDesktop(); ok {
		return k.getNoProxy()
	}
	data, err := get("", "ignore-hosts")
	if err != nil {
		return nil, err
	}
	return parseStrings(data)
}

// formatStrings returns list, without its empty entries, as a GVariant array
// of strings.
func formatStrings(list []string) string {
	quoted := make([]string, 0, len(list))
	for _, item := range list {
		if item == "" {
			continue
		}
		var b strings.Builder
		b.WriteByte('\'')
		for _, r := range item {
			switch r {
			case '\'', '\\':
				b.WriteByte('\\')
				b.WriteRune(r)
			case '\n':
				b.WriteString(`\n`)
			case '\t':
				b.WriteString(`\t`)
			default:
				b.WriteRune(r)
			}
		}
		b.WriteByte('\'')
		quoted = append(quoted, b.String())
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// parseStrings reads a GVariant array of strings, as gsettings prints it:
// ['a', 'b'], or @as [] when it is empty.
func parseStrings(s string) ([]string, error) {
	text := strings.TrimSpace(s)
	text = strings.TrimSpace(strings.TrimPrefix(text, "@as"))
	if len(text) < 2 || text[0] != '[' || text[len(text)-1] != ']' {
		return nil, fmt.Errorf("unexpected list from gsettings: %q", s)
	}
	text = strings.TrimSpace(text[1 : len(text)-1])
	list := []string{}
	for text != "" {
		item, rest, err := scanString(text)
		if err != nil {
			return nil, fmt.Errorf("unexpected list from gsettings: %q: %w", s, err)
		}
		list = append(list, item)
		rest = strings.TrimSpace(rest)
		if rest != "" {
			if rest[0] != ',' {
				return nil, fmt.Errorf("unexpected list from gsettings: %q", s)
			}
			rest = strings.TrimSpace(rest[1:])
		}
		text = rest
	}
	return list, nil
}

// scanString reads the GVariant string literal at the start of s, which is
// quoted with ' or " and uses backslash escapes, and returns its value and
// what follows it.
func scanString(s string) (value, rest string, err error) {
	if s == "" || (s[0] != '\'' && s[0] != '"') {
		return "", "", fmt.Errorf("no string literal at %q", s)
	}
	quote := s[0]
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		c := s[i]
		switch {
		case c == quote:
			return b.String(), s[i+1:], nil
		case c != '\\':
			b.WriteByte(c)
		default:
			i++
			if i == len(s) {
				return "", "", fmt.Errorf("unfinished escape in %q", s)
			}
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'a':
				b.WriteByte('\a')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'v':
				b.WriteByte('\v')
			case 'u', 'U':
				digits := 4
				if s[i] == 'U' {
					digits = 8
				}
				if i+digits >= len(s) {
					return "", "", fmt.Errorf("unfinished escape in %q", s)
				}
				n, err := strconv.ParseUint(s[i+1:i+1+digits], 16, 32)
				if err != nil || !utf8.ValidRune(rune(n)) {
					return "", "", fmt.Errorf("bad escape in %q", s)
				}
				b.WriteRune(rune(n))
				i += digits
			default:
				// \\, \' and \" stand for the character itself.
				b.WriteByte(s[i])
			}
		}
	}
	return "", "", fmt.Errorf("unfinished string literal %q", s)
}

func onProxy(protocol, address string) error {
	if k, ok := kdeDesktop(); ok {
		return k.onProxy(protocol, address)
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	err = set(protocol, "host", host)
	if err != nil {
		return err
	}
	err = set(protocol, "port", port)
	if err != nil {
		return err
	}
	return setManualMode(protocol)
}

func offProxy(protocol string) error {
	if k, ok := kdeDesktop(); ok {
		return k.offProxy(protocol)
	}
	err := resetProxy(protocol)
	if err != nil {
		return err
	}
	return leaveManualMode()
}

func getProxy(protocol string) (string, error) {
	if k, ok := kdeDesktop(); ok {
		return k.getProxy(protocol)
	}
	mode, err := get("", "mode")
	if err != nil {
		return "", err
	}
	if mode != "manual" {
		return "", nil
	}
	host, err := get(protocol, "host")
	if err != nil {
		return "", err
	}
	// In manual mode a proxy without a host is not in effect; its port
	// still holds the default of the schema.
	if host == "" {
		return "", nil
	}
	port, err := get(protocol, "port")
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(host, port), nil
}

// resetProxy forgets the host and the port of a kind of proxy.
func resetProxy(protocol string) error {
	err := reset(protocol, "host")
	if err != nil {
		return err
	}
	return reset(protocol, "port")
}

// setManualMode turns manual mode on. The desktop keeps the hosts of a
// configuration that was switched off, and manual mode brings every stored
// host into effect, so coming from another mode it first forgets the hosts of
// the kinds of proxy other than keep.
func setManualMode(keep string) error {
	mode, err := get("", "mode")
	if err != nil {
		return err
	}
	if mode == "manual" {
		return nil
	}
	for _, other := range protocols {
		if other == keep {
			continue
		}
		err = resetProxy(other)
		if err != nil {
			return err
		}
	}
	return set("", "mode", "manual")
}

// leaveManualMode turns manual mode off once none of the HTTP, HTTPS, SOCKS
// and FTP proxies is left, so that turning one off leaves the others on.
func leaveManualMode() error {
	mode, err := get("", "mode")
	if err != nil {
		return err
	}
	if mode != "manual" {
		return nil
	}
	for _, protocol := range protocols {
		host, err := get(protocol, "host")
		if err != nil {
			return err
		}
		if host != "" {
			return nil
		}
	}
	return reset("", "mode")
}

func OnPAC(pac string) error {
	if k, ok := kdeDesktop(); ok {
		return k.onPAC(pac)
	}
	err := set("", "autoconfig-url", pac)
	if err != nil {
		return err
	}
	return set("", "mode", "auto")
}

func OffPAC() error {
	if k, ok := kdeDesktop(); ok {
		return k.offPAC()
	}
	mode, err := get("", "mode")
	if err != nil {
		return err
	}
	// A mode of 'manual' belongs to the HTTP, HTTPS, SOCKS and FTP proxies,
	// and a mode of 'auto' without a URL to the automatic detection.
	if mode == "auto" {
		url, err := get("", "autoconfig-url")
		if err != nil {
			return err
		}
		if url != "" {
			err = reset("", "mode")
			if err != nil {
				return err
			}
		}
	}
	return reset("", "autoconfig-url")
}

func GetPAC() (string, error) {
	if k, ok := kdeDesktop(); ok {
		return k.getPAC()
	}
	mode, err := get("", "mode")
	if err != nil {
		return "", err
	}
	if mode != "auto" {
		return "", nil
	}
	return get("", "autoconfig-url")
}

// In mode 'auto' the desktop uses the PAC file of autoconfig-url, or, when
// that is empty, looks for one on the network.

func onAutoDetect() error {
	if k, ok := kdeDesktop(); ok {
		return k.onAutoDetect()
	}
	err := reset("", "autoconfig-url")
	if err != nil {
		return err
	}
	return set("", "mode", "auto")
}

func offAutoDetect() error {
	if k, ok := kdeDesktop(); ok {
		return k.offAutoDetect()
	}
	on, err := getAutoDetect()
	if err != nil || !on {
		return err
	}
	return reset("", "mode")
}

func getAutoDetect() (bool, error) {
	if k, ok := kdeDesktop(); ok {
		return k.getAutoDetect()
	}
	mode, err := get("", "mode")
	if err != nil {
		return false, err
	}
	if mode != "auto" {
		return false, nil
	}
	url, err := get("", "autoconfig-url")
	if err != nil {
		return false, err
	}
	return url == "", nil
}

// schema returns the name of the schema of sub, or of the proxy settings as
// a whole when sub is empty.
func schema(sub string) string {
	if sub == "" {
		return scheme
	}
	return scheme + "." + sub
}

func reset(sub, key string) error {
	_, err := gsettings("reset", schema(sub), key)
	return err
}

func get(sub, key string) (string, error) {
	out, err := gsettings("get", schema(sub), key)
	if err != nil {
		return "", err
	}
	return strings.Trim(out, "'"), nil
}

func set(sub, key string, val string) error {
	_, err := gsettings("set", schema(sub), key, val)
	return err
}

// gsettings runs gsettings. When it fails because gsettings is not
// installed, or because the system has no proxy settings of GNOME, as
// desktops other than GNOME may not, the error is an ErrUnsupported.
func gsettings(arg ...string) (string, error) {
	out, err := command("gsettings", arg...)
	if err != nil && !hasSchema(err) {
		return "", &unsupportedError{err}
	}
	return out, err
}

// hasSchema reports whether gsettings is installed and knows the schema of
// the proxy settings, after gsettings failed with err. The list of the
// schemas answers whatever the language of the messages of gsettings. When
// that cannot be told, it says yes, so as not to hide err.
func hasSchema(err error) bool {
	if errors.Is(err, exec.ErrNotFound) {
		return false
	}
	out, err := command("gsettings", "list-schemas")
	if err != nil {
		return true
	}
	for _, name := range strings.Fields(out) {
		if name == scheme {
			return true
		}
	}
	return false
}

// unsupportedError is a failure that means the system has no proxy settings
// this package can change. It is an ErrUnsupported.
type unsupportedError struct {
	err error
}

func (e *unsupportedError) Error() string {
	return ErrUnsupported.Error() + ": " + e.err.Error()
}

func (e *unsupportedError) Is(target error) bool { return target == ErrUnsupported }

func (e *unsupportedError) Unwrap() error { return e.err }
