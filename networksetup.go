package sysproxy

import (
	"errors"
	"net"
	"regexp"
	"strings"
)

// networksetup keeps the proxy settings of macOS, through the networksetup
// tool. macOS has a separate set of them for each network service ("Wi-Fi",
// "Ethernet", ...); this backend works on the one that is in use.
type networksetup struct {
	run runner
	// connected reports whether a network device has an address. It is used
	// to choose a service when the default route does not name one.
	connected func(device string) bool
}

// networksetupKinds maps a kind of proxy to its name in the options of
// networksetup: -setwebproxy, -getsecurewebproxy and so on.
var networksetupKinds = map[string]string{
	kindHTTP:  "webproxy",
	kindHTTPS: "securewebproxy",
}

// networkService is an entry of networksetup -listnetworkserviceorder.
type networkService struct {
	name     string
	device   string
	disabled bool
}

// service returns the name of the network service to configure.
func (n networksetup) service() (string, error) {
	out, err := n.run("networksetup", "-listnetworkserviceorder")
	if err != nil {
		return "", err
	}
	var enabled []networkService
	for _, s := range parseServiceOrder(out) {
		if !s.disabled {
			enabled = append(enabled, s)
		}
	}
	if len(enabled) == 0 {
		return "", errors.New("sysproxy: no enabled network service")
	}

	// The service in use is the one the default route goes through.
	if out, err := n.run("route", "-n", "get", "default"); err == nil {
		if device := parseKeyValues(out)["interface"]; device != "" {
			for _, s := range enabled {
				if s.device == device {
					return s.name, nil
				}
			}
		}
	}
	// There is no default route, or it goes through a device that belongs
	// to no service, as the tunnel of a VPN does. Take the first service, in
	// the order of preference of the system, that is connected.
	if n.connected != nil {
		for _, s := range enabled {
			if s.device != "" && n.connected(s.device) {
				return s.name, nil
			}
		}
	}
	return enabled[0].name, nil
}

func (n networksetup) set(option string, value ...string) error {
	service, err := n.service()
	if err != nil {
		return err
	}
	_, err = n.run("networksetup", append([]string{"-set" + option, service}, value...)...)
	return err
}

func (n networksetup) get(option string) (string, error) {
	service, err := n.service()
	if err != nil {
		return "", err
	}
	return n.run("networksetup", "-get"+option, service)
}

func (n networksetup) setProxy(kind, host, port string) error {
	option := networksetupKinds[kind]
	if err := n.set(option, host, port); err != nil {
		return err
	}
	return n.set(option+"state", "on")
}

func (n networksetup) clearProxy(kind string) error {
	return n.set(networksetupKinds[kind]+"state", "off")
}

func (n networksetup) getProxy(kind string) (string, error) {
	out, err := n.get(networksetupKinds[kind])
	if err != nil {
		return "", err
	}
	info := parseKeyValues(out)
	if info["Enabled"] != "Yes" || info["Server"] == "" {
		return "", nil
	}
	return net.JoinHostPort(info["Server"], info["Port"]), nil
}

func (n networksetup) setPAC(url string) error {
	if err := n.set("autoproxyurl", url); err != nil {
		return err
	}
	return n.set("autoproxystate", "on")
}

func (n networksetup) clearPAC() error {
	return n.set("autoproxystate", "off")
}

func (n networksetup) getPAC() (string, error) {
	out, err := n.get("autoproxyurl")
	if err != nil {
		return "", err
	}
	info := parseKeyValues(out)
	if info["Enabled"] != "Yes" || info["URL"] == "(null)" {
		return "", nil
	}
	return info["URL"], nil
}

func (n networksetup) setNoProxy(list []string) error {
	if len(list) == 0 {
		// The word networksetup takes for an empty list.
		list = []string{"Empty"}
	}
	return n.set("proxybypassdomains", list...)
}

func (n networksetup) getNoProxy() ([]string, error) {
	out, err := n.get("proxybypassdomains")
	if err != nil {
		return nil, err
	}
	return parseBypassDomains(out), nil
}

var (
	serviceNameLine   = regexp.MustCompile(`^\((\d+|\*)\)\s*(.*)$`)
	serviceDeviceLine = regexp.MustCompile(`^\(Hardware Port: .*, Device: (.*)\)$`)
)

// parseServiceOrder reads the output of networksetup
// -listnetworkserviceorder, which describes each service on two lines:
//
//	(1) Wi-Fi
//	(Hardware Port: Wi-Fi, Device: en0)
//
// A disabled service has (*) for a number.
func parseServiceOrder(out string) []networkService {
	var services []networkService
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		// The device line goes first: it starts with a parenthesis too.
		if m := serviceDeviceLine.FindStringSubmatch(line); m != nil {
			if len(services) != 0 {
				services[len(services)-1].device = strings.TrimSpace(m[1])
			}
			continue
		}
		if m := serviceNameLine.FindStringSubmatch(line); m != nil {
			services = append(services, networkService{
				name:     m[2],
				disabled: m[1] == "*",
			})
		}
	}
	return services
}

// parseKeyValues reads output made of "Key: Value" lines, which is how
// networksetup describes a proxy and route describes a route. Lines of any
// other form are skipped.
func parseKeyValues(out string) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		i := strings.Index(line, ":")
		if i < 0 {
			continue
		}
		m[strings.TrimSpace(line[:i])] = strings.TrimSpace(line[i+1:])
	}
	return m
}

// parseBypassDomains reads the output of networksetup -getproxybypassdomains:
// one domain a line, or a sentence saying that there are none.
func parseBypassDomains(out string) []string {
	list := []string{}
	out = strings.TrimSpace(out)
	if strings.HasPrefix(out, "There aren") && strings.Contains(out, "bypass domains") {
		return list
	}
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			list = append(list, line)
		}
	}
	return list
}
