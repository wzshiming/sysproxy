package sysproxy

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"unicode/utf8"
)

// gnome keeps the proxy settings in GSettings, through the gsettings tool.
//
// GNOME has one "mode" for the whole proxy configuration: 'none', 'manual'
// (the HTTP, HTTPS, FTP and SOCKS proxies) or 'auto' (the PAC URL). The hosts
// and the PAC URL stay stored whatever the mode is, so a value counts as in
// effect only together with its mode.
type gnome struct {
	run runner
}

const gnomeSchema = "org.gnome.system.proxy"

func (g gnome) schema(sub string) string {
	if sub == "" {
		return gnomeSchema
	}
	return gnomeSchema + "." + sub
}

// get returns a value in GVariant text form, as gsettings prints it.
func (g gnome) get(sub, key string) (string, error) {
	return g.run("gsettings", "get", g.schema(sub), key)
}

func (g gnome) getString(sub, key string) (string, error) {
	out, err := g.get(sub, key)
	if err != nil {
		return "", err
	}
	return gvariantUnquote(out), nil
}

// set stores a value given in GVariant text form.
func (g gnome) set(sub, key, value string) error {
	_, err := g.run("gsettings", "set", g.schema(sub), key, value)
	return err
}

func (g gnome) reset(sub, key string) error {
	_, err := g.run("gsettings", "reset", g.schema(sub), key)
	return err
}

func (g gnome) setProxy(kind, host, port string) error {
	mode, err := g.getString("", "mode")
	if err != nil {
		return err
	}
	if mode != "manual" {
		// Manual mode is about to bring every stored host into effect, and
		// the desktop keeps the hosts of a configuration that was switched
		// off. Forget the one of the other kind managed here, so that it
		// stays off, as getProxy reports it now.
		for _, other := range []string{kindHTTP, kindHTTPS} {
			if other == kind {
				continue
			}
			if err := g.reset(other, "host"); err != nil {
				return err
			}
			if err := g.reset(other, "port"); err != nil {
				return err
			}
		}
	}
	if err := g.set(kind, "host", gvariantQuote(host)); err != nil {
		return err
	}
	if err := g.set(kind, "port", port); err != nil {
		return err
	}
	return g.set("", "mode", gvariantQuote("manual"))
}

func (g gnome) clearProxy(kind string) error {
	if err := g.reset(kind, "host"); err != nil {
		return err
	}
	if err := g.reset(kind, "port"); err != nil {
		return err
	}
	// Leave manual mode only once neither proxy managed here is left, so
	// that turning one off does not take the other with it. A mode of 'auto'
	// belongs to the PAC URL and is not touched.
	mode, err := g.getString("", "mode")
	if err != nil {
		return err
	}
	if mode != "manual" {
		return nil
	}
	for _, k := range []string{kindHTTP, kindHTTPS} {
		host, err := g.getString(k, "host")
		if err != nil {
			return err
		}
		if host != "" {
			return nil
		}
	}
	return g.reset("", "mode")
}

func (g gnome) getProxy(kind string) (string, error) {
	mode, err := g.getString("", "mode")
	if err != nil {
		return "", err
	}
	if mode != "manual" {
		return "", nil
	}
	host, err := g.getString(kind, "host")
	if err != nil {
		return "", err
	}
	// In manual mode a kind with no host is simply not proxied; its port
	// still holds the schema default.
	if host == "" {
		return "", nil
	}
	port, err := g.get(kind, "port")
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(host, port), nil
}

func (g gnome) setPAC(url string) error {
	if err := g.set("", "autoconfig-url", gvariantQuote(url)); err != nil {
		return err
	}
	return g.set("", "mode", gvariantQuote("auto"))
}

func (g gnome) clearPAC() error {
	if err := g.reset("", "autoconfig-url"); err != nil {
		return err
	}
	// A mode of 'manual' belongs to the HTTP and HTTPS proxies.
	mode, err := g.getString("", "mode")
	if err != nil {
		return err
	}
	if mode != "auto" {
		return nil
	}
	return g.reset("", "mode")
}

func (g gnome) getPAC() (string, error) {
	mode, err := g.getString("", "mode")
	if err != nil {
		return "", err
	}
	if mode != "auto" {
		return "", nil
	}
	return g.getString("", "autoconfig-url")
}

func (g gnome) setNoProxy(list []string) error {
	return g.set("", "ignore-hosts", gvariantFormatStrings(list))
}

func (g gnome) getNoProxy() ([]string, error) {
	out, err := g.get("", "ignore-hosts")
	if err != nil {
		return nil, err
	}
	return gvariantParseStrings(out)
}

// gvariantQuote returns s as a GVariant string literal.
func gvariantQuote(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range s {
		switch r {
		case '\'', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('\'')
	return b.String()
}

// gvariantUnquote returns the string a GVariant string literal stands for.
// Text that is not a string literal, such as a number, is returned as it is.
func gvariantUnquote(s string) string {
	s = strings.TrimSpace(s)
	value, rest, err := gvariantScanString(s)
	if err != nil || rest != "" {
		return s
	}
	return value
}

// gvariantFormatStrings returns list as a GVariant array of strings.
func gvariantFormatStrings(list []string) string {
	quoted := make([]string, len(list))
	for i, item := range list {
		quoted[i] = gvariantQuote(item)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// gvariantParseStrings reads a GVariant array of strings, as gsettings prints
// it: ['a', 'b'], or @as [] when it is empty.
func gvariantParseStrings(s string) ([]string, error) {
	text := strings.TrimSpace(s)
	text = strings.TrimSpace(strings.TrimPrefix(text, "@as"))
	if len(text) < 2 || text[0] != '[' || text[len(text)-1] != ']' {
		return nil, fmt.Errorf("sysproxy: unexpected list from gsettings: %q", s)
	}
	text = strings.TrimSpace(text[1 : len(text)-1])
	list := []string{}
	for text != "" {
		item, rest, err := gvariantScanString(text)
		if err != nil {
			return nil, fmt.Errorf("sysproxy: unexpected list from gsettings: %q: %w", s, err)
		}
		list = append(list, item)
		rest = strings.TrimSpace(rest)
		if rest != "" {
			if rest[0] != ',' {
				return nil, fmt.Errorf("sysproxy: unexpected list from gsettings: %q", s)
			}
			rest = strings.TrimSpace(rest[1:])
		}
		text = rest
	}
	return list, nil
}

// gvariantScanString reads the string literal at the start of s, which is
// quoted with ' or " and uses backslash escapes, and returns its value and
// what follows it.
func gvariantScanString(s string) (value, rest string, err error) {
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
