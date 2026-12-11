package sysproxy

import (
	"bytes"
	"net"
	"strings"
)

const (
	scheme = "org.gnome.system.proxy"
)

func OnNoProxy(list []string) error {
	buf := bytes.NewBuffer(nil)
	buf.WriteString("[ ")
	for i, item := range list {
		if item == "" {
			continue
		}
		buf.WriteByte('\'')
		buf.WriteString(item)
		buf.WriteByte('\'')
		if len(list)-1 != i {
			buf.WriteString(", ")
		}
	}
	buf.WriteString(" ]")
	return set("", "ignore-hosts", buf.String())
}

func OffNoProxy() error {
	return set("", "ignore-hosts", "[]")
}

func GetNoProxy() ([]string, error) {
	data, err := get("", "ignore-hosts")
	if err != nil {
		return nil, err
	}
	data = strings.TrimPrefix(data, "@as")
	data = strings.TrimSpace(data)
	data = strings.TrimPrefix(data, "[")
	data = strings.TrimSuffix(data, "]")
	data = strings.TrimSpace(data)
	if data == "" {
		return []string{}, nil
	}
	list := strings.Split(data, ",")
	for i := range list {
		item := list[i]
		item = strings.TrimSpace(item)
		item = strings.Trim(item, "'")
		list[i] = item
	}
	return list, nil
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
	err = setManualMode("http")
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
	err = setManualMode("https")
	if err != nil {
		return err
	}
	return nil
}

// setManualMode turns manual mode on. The desktop keeps the hosts of a
// configuration that was switched off, and manual mode brings every stored
// host into effect, so coming from another mode it first forgets the host of
// the other kind of proxy.
func setManualMode(other string) error {
	mode, err := get("", "mode")
	if err != nil {
		return err
	}
	if mode == "manual" {
		return nil
	}
	err = reset(other, "host")
	if err != nil {
		return err
	}
	err = reset(other, "port")
	if err != nil {
		return err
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

// leaveManualMode turns manual mode off once neither the HTTP nor the HTTPS
// proxy is left, so that turning one off leaves the other on.
func leaveManualMode() error {
	mode, err := get("", "mode")
	if err != nil {
		return err
	}
	if mode != "manual" {
		return nil
	}
	for _, sub := range []string{"http", "https"} {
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
	// A mode of 'manual' belongs to the HTTP and HTTPS proxies.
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
