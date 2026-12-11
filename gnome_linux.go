package sysproxy

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	scheme = "org.gnome.system.proxy"
)

// gnome is the proxy settings of GNOME, and of the other desktops that use
// them, which gsettings reads and writes. Each kind of proxy has a schema of
// its own under scheme.
type gnome struct{}

func (g gnome) onProxy(protocol, address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	err = g.setString(protocol, "host", host)
	if err != nil {
		return err
	}
	err = g.set(protocol, "port", port)
	if err != nil {
		return err
	}
	return g.setManualMode(protocol)
}

func (g gnome) offProxy(protocol string) error {
	err := g.resetProxy(protocol)
	if err != nil {
		return err
	}
	return g.leaveManualMode()
}

func (g gnome) getProxy(protocol string) (string, error) {
	mode, err := g.get("", "mode")
	if err != nil {
		return "", err
	}
	if mode != "manual" {
		return "", nil
	}
	host, err := g.get(protocol, "host")
	if err != nil {
		return "", err
	}
	// In manual mode a proxy without a host is not in effect; its port
	// still holds the default of the schema.
	if host == "" {
		return "", nil
	}
	port, err := g.get(protocol, "port")
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(host, port), nil
}

// resetProxy forgets the host and the port of a kind of proxy.
func (g gnome) resetProxy(protocol string) error {
	err := g.reset(protocol, "host")
	if err != nil {
		return err
	}
	return g.reset(protocol, "port")
}

// setManualMode turns manual mode on. The desktop keeps the hosts of a
// configuration that was switched off, and manual mode brings every stored
// host into effect, so coming from another mode it first forgets the hosts of
// the kinds of proxy other than keep.
func (g gnome) setManualMode(keep string) error {
	mode, err := g.get("", "mode")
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
		err = g.resetProxy(other)
		if err != nil {
			return err
		}
	}
	return g.setString("", "mode", "manual")
}

// leaveManualMode turns manual mode off once none of the HTTP, HTTPS, SOCKS
// and FTP proxies is left, so that turning one off leaves the others on.
func (g gnome) leaveManualMode() error {
	mode, err := g.get("", "mode")
	if err != nil {
		return err
	}
	if mode != "manual" {
		return nil
	}
	for _, protocol := range protocols {
		host, err := g.get(protocol, "host")
		if err != nil {
			return err
		}
		if host != "" {
			return nil
		}
	}
	return g.reset("", "mode")
}

func (g gnome) onNoProxy(list []string) error {
	return g.set("", "ignore-hosts", formatStrings(list))
}

func (g gnome) getNoProxy() ([]string, error) {
	data, err := g.get("", "ignore-hosts")
	if err != nil {
		return nil, err
	}
	return parseStrings(data)
}

func (g gnome) onPAC(pac string) error {
	err := g.setString("", "autoconfig-url", pac)
	if err != nil {
		return err
	}
	return g.setString("", "mode", "auto")
}

func (g gnome) offPAC() error {
	mode, err := g.get("", "mode")
	if err != nil {
		return err
	}
	// A mode of 'manual' belongs to the HTTP, HTTPS, SOCKS and FTP proxies,
	// and a mode of 'auto' without a URL to the automatic detection.
	if mode == "auto" {
		url, err := g.get("", "autoconfig-url")
		if err != nil {
			return err
		}
		if url != "" {
			err = g.reset("", "mode")
			if err != nil {
				return err
			}
		}
	}
	return g.reset("", "autoconfig-url")
}

func (g gnome) getPAC() (string, error) {
	mode, err := g.get("", "mode")
	if err != nil {
		return "", err
	}
	if mode != "auto" {
		return "", nil
	}
	return g.get("", "autoconfig-url")
}

// In mode 'auto' the desktop uses the PAC file of autoconfig-url, or, when
// that is empty, looks for one on the network.

func (g gnome) onAutoDetect() error {
	err := g.reset("", "autoconfig-url")
	if err != nil {
		return err
	}
	return g.setString("", "mode", "auto")
}

func (g gnome) offAutoDetect() error {
	on, err := g.getAutoDetect()
	if err != nil || !on {
		return err
	}
	return g.reset("", "mode")
}

func (g gnome) getAutoDetect() (bool, error) {
	mode, err := g.get("", "mode")
	if err != nil {
		return false, err
	}
	if mode != "auto" {
		return false, nil
	}
	url, err := g.get("", "autoconfig-url")
	if err != nil {
		return false, err
	}
	return url == "", nil
}

// formatStrings returns list, without its empty entries, as a GVariant array
// of strings.
func formatStrings(list []string) string {
	quoted := make([]string, 0, len(list))
	for _, item := range list {
		if item == "" {
			continue
		}
		quoted = append(quoted, formatString(item))
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// formatString returns s as a GVariant string literal.
func formatString(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range s {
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
	return b.String()
}

// parseValue reads a value as gsettings prints it. A string is quoted, with
// ' or, when it holds an apostrophe, with ", and uses backslash escapes; the
// value of another type, such as the number of a port, is returned as it is.
func parseValue(s string) (string, error) {
	text := strings.TrimSpace(s)
	if text == "" || (text[0] != '\'' && text[0] != '"') {
		return text, nil
	}
	value, rest, err := scanString(text)
	if err != nil {
		return "", fmt.Errorf("unexpected value from gsettings: %q: %w", s, err)
	}
	if strings.TrimSpace(rest) != "" {
		return "", fmt.Errorf("unexpected value from gsettings: %q", s)
	}
	return value, nil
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

// schema returns the name of the schema of sub, or of the proxy settings as
// a whole when sub is empty.
func schema(sub string) string {
	if sub == "" {
		return scheme
	}
	return scheme + "." + sub
}

func (g gnome) reset(sub, key string) error {
	_, err := gsettings("reset", schema(sub), key)
	return err
}

// get returns the value of a key: what a string holds, or the text of a
// value of another type, such as the number of a port.
func (g gnome) get(sub, key string) (string, error) {
	out, err := gsettings("get", schema(sub), key)
	if err != nil {
		return "", err
	}
	return parseValue(out)
}

// set gives a key the value val, in the text format of GVariant.
func (g gnome) set(sub, key string, val string) error {
	_, err := gsettings("set", schema(sub), key, val)
	return err
}

// setString gives a key of type string the value val.
func (g gnome) setString(sub, key string, val string) error {
	return g.set(sub, key, formatString(val))
}

// gsettings runs gsettings. When it fails because gsettings is not
// installed, or because the system has no proxy settings of GNOME, as
// desktops other than GNOME may not, the error is an ErrUnsupported.
//
// gsettings also succeeds without keeping what it was told: with the memory
// backend, which forgets the settings when gsettings exits, and with dconf
// when it cannot reach the session bus. Those are failures too, the first an
// ErrUnsupported.
func gsettings(arg ...string) (string, error) {
	if os.Getenv("GSETTINGS_BACKEND") == "memory" {
		return "", &unsupportedError{errMemoryBackend}
	}
	out, stderr, err := commandStderr("gsettings", arg...)
	if err != nil {
		if !hasSchema(err) {
			return "", &unsupportedError{err}
		}
		return "", err
	}
	// GLib and dconf write these messages in English whatever the language.
	if strings.Contains(stderr, "'memory' GSettings backend") {
		return "", &unsupportedError{errMemoryBackend}
	}
	if strings.Contains(stderr, "failed to commit changes to dconf") {
		return "", fmt.Errorf("%q: the change was not saved, as dconf needs the session bus of the user, in DBUS_SESSION_BUS_ADDRESS: %s",
			strings.Join(append([]string{"gsettings"}, arg...), " "), strings.TrimSpace(stderr))
	}
	return out, nil
}

// errMemoryBackend is the failure of gsettings with the memory backend.
var errMemoryBackend = errors.New("gsettings uses the memory backend, which does not keep the settings; install dconf")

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
