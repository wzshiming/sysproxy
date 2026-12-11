package sysproxy

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	scheme = "org.gnome.system.proxy"
)

func OnNoProxy(list []string) error {
	return set("", "ignore-hosts", formatStrings(list))
}

func OffNoProxy() error {
	return set("", "ignore-hosts", "[]")
}

func GetNoProxy() ([]string, error) {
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

func OnHTTPS(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	err = set("https", "host", host)
	if err != nil {
		return err
	}
	err = set("https", "port", port)
	if err != nil {
		return err
	}
	err = setManualMode("http", "socks", "ftp")
	if err != nil {
		return err
	}
	return nil
}

func OffHTTPS() error {
	err := reset("https", "host")
	if err != nil {
		return err
	}
	err = reset("https", "port")
	if err != nil {
		return err
	}
	return leaveManualMode()
}

func GetHTTPS() (string, error) {
	mode, err := get("", "mode")
	if err != nil {
		return "", err
	}
	mode = strings.Trim(mode, "'")
	if mode != "manual" {
		return "", nil
	}
	host, err := get("https", "host")
	if err != nil {
		return "", err
	}
	// In manual mode a proxy without a host is not in effect; its port
	// still holds the default of the schema.
	if host == "" {
		return "", nil
	}
	port, err := get("https", "port")
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(host, port), nil
}

func OnHTTP(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	err = set("http", "host", host)
	if err != nil {
		return err
	}
	err = set("http", "port", port)
	if err != nil {
		return err
	}
	err = setManualMode("https", "socks", "ftp")
	if err != nil {
		return err
	}
	return nil
}

// setManualMode turns manual mode on. The desktop keeps the hosts of a
// configuration that was switched off, and manual mode brings every stored
// host into effect, so coming from another mode it first forgets the hosts of
// the other kinds of proxy.
func setManualMode(others ...string) error {
	mode, err := get("", "mode")
	if err != nil {
		return err
	}
	if mode == "manual" {
		return nil
	}
	for _, other := range others {
		err = reset(other, "host")
		if err != nil {
			return err
		}
		err = reset(other, "port")
		if err != nil {
			return err
		}
	}
	return set("", "mode", "manual")
}

func OffHTTP() error {
	err := reset("http", "host")
	if err != nil {
		return err
	}
	err = reset("http", "port")
	if err != nil {
		return err
	}
	return leaveManualMode()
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
	for _, sub := range []string{"http", "https", "socks", "ftp"} {
		host, err := get(sub, "host")
		if err != nil {
			return err
		}
		if host != "" {
			return nil
		}
	}
	return reset("", "mode")
}

func GetHTTP() (string, error) {
	mode, err := get("", "mode")
	if err != nil {
		return "", err
	}
	if mode != "manual" {
		return "", nil
	}
	host, err := get("http", "host")
	if err != nil {
		return "", err
	}
	// In manual mode a proxy without a host is not in effect; its port
	// still holds the default of the schema.
	if host == "" {
		return "", nil
	}
	port, err := get("http", "port")
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(host, port), nil
}

func OnSOCKS(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	err = set("socks", "host", host)
	if err != nil {
		return err
	}
	err = set("socks", "port", port)
	if err != nil {
		return err
	}
	err = setManualMode("http", "https", "ftp")
	if err != nil {
		return err
	}
	return nil
}

func OffSOCKS() error {
	err := reset("socks", "host")
	if err != nil {
		return err
	}
	err = reset("socks", "port")
	if err != nil {
		return err
	}
	return leaveManualMode()
}

func GetSOCKS() (string, error) {
	mode, err := get("", "mode")
	if err != nil {
		return "", err
	}
	if mode != "manual" {
		return "", nil
	}
	host, err := get("socks", "host")
	if err != nil {
		return "", err
	}
	// In manual mode a proxy without a host is not in effect; its port
	// still holds the default of the schema.
	if host == "" {
		return "", nil
	}
	port, err := get("socks", "port")
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(host, port), nil
}

func OnFTP(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	err = set("ftp", "host", host)
	if err != nil {
		return err
	}
	err = set("ftp", "port", port)
	if err != nil {
		return err
	}
	err = setManualMode("http", "https", "socks")
	if err != nil {
		return err
	}
	return nil
}

func OffFTP() error {
	err := reset("ftp", "host")
	if err != nil {
		return err
	}
	err = reset("ftp", "port")
	if err != nil {
		return err
	}
	return leaveManualMode()
}

func GetFTP() (string, error) {
	mode, err := get("", "mode")
	if err != nil {
		return "", err
	}
	if mode != "manual" {
		return "", nil
	}
	host, err := get("ftp", "host")
	if err != nil {
		return "", err
	}
	// In manual mode a proxy without a host is not in effect; its port
	// still holds the default of the schema.
	if host == "" {
		return "", nil
	}
	port, err := get("ftp", "port")
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(host, port), nil
}

func OnPAC(pac string) error {
	err := set("", "autoconfig-url", pac)
	if err != nil {
		return err
	}
	err = set("", "mode", "auto")
	if err != nil {
		return err
	}
	return nil
}

func OffPAC() error {
	mode, err := get("", "mode")
	if err != nil {
		return err
	}
	// A mode of 'manual' belongs to the HTTP, HTTPS, SOCKS and FTP proxies.
	if mode == "auto" {
		err = reset("", "mode")
		if err != nil {
			return err
		}
	}
	err = reset("", "autoconfig-url")
	if err != nil {
		return err
	}
	return nil
}

func GetPAC() (string, error) {
	mode, err := get("", "mode")
	if err != nil {
		return "", err
	}
	mode = strings.Trim(mode, "'")
	if mode != "auto" {
		return "", err
	}
	pac, err := get("", "autoconfig-url")
	if err != nil {
		return "", err
	}
	return pac, nil
}

func reset(sub, key string) error {
	scheme := scheme
	if sub != "" {
		scheme = scheme + "." + sub
	}
	_, err := command("gsettings", "reset", scheme, key)
	return err
}

func get(sub, key string) (string, error) {
	scheme := scheme
	if sub != "" {
		scheme = scheme + "." + sub
	}
	out, err := command("gsettings", "get", scheme, key)
	if err != nil {
		return "", err
	}
	out = strings.Trim(out, "'")
	return out, nil
}

func set(sub, key string, val string) error {
	scheme := scheme
	if sub != "" {
		scheme = scheme + "." + sub
	}
	_, err := command("gsettings", "set", scheme, key, val)
	return err
}
