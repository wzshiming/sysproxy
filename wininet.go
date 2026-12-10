package sysproxy

import (
	"net"
	"sort"
	"strconv"
	"strings"
)

// wininet keeps the proxy settings of Windows, which WinINet reads from the
// registry of the current user and reg.exe edits:
//
//   - ProxyEnable and ProxyServer are the manual proxies. ProxyServer is
//     either "host:port", one proxy for HTTP, HTTPS and FTP, or a list such
//     as "http=host:port;https=host:port".
//   - AutoConfigURL is the PAC URL. It is used whenever it is set, whatever
//     ProxyEnable says.
//   - ProxyOverride is the list of hosts that bypass the proxy.
type wininet struct {
	run runner
	// notify tells the running programs that the settings changed.
	notify func() error
}

const wininetKey = `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// query returns the values of the settings key by name.
func (w wininet) query() (map[string]string, error) {
	out, err := w.run("reg", "query", wininetKey)
	if err != nil {
		return nil, err
	}
	return parseRegQuery(out), nil
}

func (w wininet) add(name, typ, data string) error {
	_, err := w.run("reg", "add", wininetKey, "/v", name, "/t", typ, "/d", data, "/f")
	return err
}

func (w wininet) delete(name string) error {
	_, err := w.run("reg", "delete", wininetKey, "/v", name, "/f")
	return err
}

func (w wininet) changed() error {
	if w.notify == nil {
		return nil
	}
	return w.notify()
}

// proxies returns the manual proxies in effect by kind. The ProxyServer of a
// disabled configuration is left out: it is not in effect.
func (w wininet) proxies() (map[string]string, error) {
	values, err := w.query()
	if err != nil {
		return nil, err
	}
	if n, err := strconv.ParseUint(values["ProxyEnable"], 0, 32); err != nil || n == 0 {
		return map[string]string{}, nil
	}
	return parseProxyServer(values["ProxyServer"]), nil
}

func (w wininet) setProxies(proxies map[string]string) error {
	server := formatProxyServer(proxies)
	if err := w.add("ProxyServer", "REG_SZ", server); err != nil {
		return err
	}
	enable := "1"
	if server == "" {
		enable = "0"
	}
	if err := w.add("ProxyEnable", "REG_DWORD", enable); err != nil {
		return err
	}
	return w.changed()
}

func (w wininet) setProxy(kind, host, port string) error {
	proxies, err := w.proxies()
	if err != nil {
		return err
	}
	proxies[kind] = net.JoinHostPort(host, port)
	return w.setProxies(proxies)
}

func (w wininet) clearProxy(kind string) error {
	proxies, err := w.proxies()
	if err != nil {
		return err
	}
	if _, ok := proxies[kind]; !ok {
		return nil
	}
	delete(proxies, kind)
	return w.setProxies(proxies)
}

func (w wininet) getProxy(kind string) (string, error) {
	proxies, err := w.proxies()
	if err != nil {
		return "", err
	}
	return proxies[kind], nil
}

func (w wininet) setPAC(url string) error {
	if err := w.add("AutoConfigURL", "REG_SZ", url); err != nil {
		return err
	}
	return w.changed()
}

func (w wininet) clearPAC() error {
	values, err := w.query()
	if err != nil {
		return err
	}
	// reg.exe fails to delete a value that is not there.
	if _, ok := values["AutoConfigURL"]; !ok {
		return nil
	}
	if err := w.delete("AutoConfigURL"); err != nil {
		return err
	}
	return w.changed()
}

func (w wininet) getPAC() (string, error) {
	values, err := w.query()
	if err != nil {
		return "", err
	}
	return values["AutoConfigURL"], nil
}

func (w wininet) setNoProxy(list []string) error {
	if err := w.add("ProxyOverride", "REG_SZ", strings.Join(list, ";")); err != nil {
		return err
	}
	return w.changed()
}

func (w wininet) getNoProxy() ([]string, error) {
	values, err := w.query()
	if err != nil {
		return nil, err
	}
	return compact(strings.Split(values["ProxyOverride"], ";")), nil
}

// parseRegQuery reads the values of the key that reg query was asked for.
// The output names the key and lists its values, each on a line of fields
// that four spaces start and separate, then goes on with the subkeys:
//
//	HKEY_CURRENT_USER\Software\...\Internet Settings
//	    ProxyEnable    REG_DWORD    0x1
//	    ProxyServer    REG_SZ    127.0.0.1:8080
//
//	HKEY_CURRENT_USER\Software\...\Internet Settings\Connections
func parseRegQuery(out string) map[string]string {
	const indent = "    "
	values := map[string]string{}
	inKey := false
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if !strings.HasPrefix(line, indent) {
			if inKey {
				// The values of the key end here.
				break
			}
			inKey = strings.TrimSpace(line) != ""
			continue
		}
		fields := strings.SplitN(line[len(indent):], indent, 3)
		data := ""
		if len(fields) == 3 {
			data = fields[2]
		}
		values[fields[0]] = data
	}
	return values
}

// parseProxyServer reads a ProxyServer value into proxies by kind.
func parseProxyServer(server string) map[string]string {
	proxies := map[string]string{}
	entries := strings.FieldsFunc(server, func(r rune) bool {
		return r == ';' || r == ' '
	})
	for _, entry := range entries {
		if i := strings.Index(entry, "="); i >= 0 {
			if entry[i+1:] != "" {
				proxies[strings.ToLower(entry[:i])] = entry[i+1:]
			}
			continue
		}
		// An entry without a kind is the proxy of every kind but SOCKS.
		for _, kind := range []string{kindHTTP, kindHTTPS, "ftp"} {
			if _, ok := proxies[kind]; !ok {
				proxies[kind] = entry
			}
		}
	}
	return proxies
}

// formatProxyServer writes proxies by kind as a ProxyServer value.
func formatProxyServer(proxies map[string]string) string {
	entries := make([]string, 0, len(proxies))
	for kind, address := range proxies {
		if address != "" {
			entries = append(entries, kind+"="+address)
		}
	}
	sort.Strings(entries)
	return strings.Join(entries, ";")
}
