package sysproxy

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"regexp"
	"strings"
)

func OnNoProxy(list []string) error {
	domains := nonEmpty(list)
	if len(domains) == 0 {
		// The word networksetup takes for an empty list.
		domains = []string{"Empty"}
	}
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	return set("proxybypassdomains", s, domains...)
}

func OffNoProxy() error {
	return OnNoProxy(nil)
}

func GetNoProxy() ([]string, error) {
	m, err := get("proxybypassdomains")
	if err != nil {
		return nil, err
	}
	list := []string{}
	// With no domain, networksetup prints a sentence that says so.
	if strings.HasPrefix(m, "There aren") && strings.Contains(m, "bypass domains") {
		return list, nil
	}
	for _, line := range strings.Split(m, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			list = append(list, line)
		}
	}
	return list, nil
}

// proxySettings names the networksetup setting of each kind of proxy. The
// networksetup of current macOS has no FTP proxy commands any more, so the
// FTP proxy cannot be set or read.
var proxySettings = map[string]string{
	protocolHTTP:  "webproxy",
	protocolHTTPS: "securewebproxy",
	protocolSOCKS: "socksfirewallproxy",
}

func onProxy(protocol, address string) error {
	key, ok := proxySettings[protocol]
	if !ok {
		return ErrUnsupported
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	return turnOn(key, key+"state", host, port)
}

func offProxy(protocol string) error {
	key, ok := proxySettings[protocol]
	if !ok {
		return ErrUnsupported
	}
	return turnOff(key + "state")
}

func getProxy(protocol string) (string, error) {
	key, ok := proxySettings[protocol]
	if !ok {
		return "", ErrUnsupported
	}
	header, err := getEnabled(key)
	if err != nil || header == nil {
		return "", err
	}
	return net.JoinHostPort(header.Get("Server"), header.Get("Port")), nil
}

func OnPAC(pac string) error {
	return turnOn("autoproxyurl", "autoproxystate", pac)
}

func OffPAC() error {
	return turnOff("autoproxystate")
}

func GetPAC() (string, error) {
	header, err := getEnabled("autoproxyurl")
	if err != nil || header == nil {
		return "", err
	}
	return header.Get("URL"), nil
}

func onAutoDetect() error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	return set("proxyautodiscovery", s, "on")
}

func offAutoDetect() error {
	return turnOff("proxyautodiscovery")
}

func getAutoDetect() (bool, error) {
	out, err := get("proxyautodiscovery")
	if err != nil {
		return false, err
	}
	return parseAutoDiscovery(out)
}

// parseAutoDiscovery reads the output of networksetup
// -getproxyautodiscovery, "Auto Proxy Discovery: On" or "Off".
func parseAutoDiscovery(out string) (bool, error) {
	i := strings.LastIndex(out, ":")
	if i < 0 {
		return false, fmt.Errorf("unexpected output of networksetup: %q", out)
	}
	switch strings.TrimSpace(out[i+1:]) {
	case "On":
		return true, nil
	case "Off":
		return false, nil
	}
	return false, fmt.Errorf("unexpected output of networksetup: %q", out)
}

// turnOn gives the setting key its value on each of the network services,
// and then switches it on with the setting state.
func turnOn(key, state string, value ...string) error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	err = set(key, s, value...)
	if err != nil {
		return err
	}
	return set(state, s, "on")
}

// turnOff switches the setting state off on each of the network services.
func turnOff(state string) error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	return set(state, s, "off")
}

// getEnabled returns the fields networksetup prints for the setting key of
// the network service in use, or nil when the setting is off.
func getEnabled(key string) (textproto.MIMEHeader, error) {
	buf, err := get(key)
	if err != nil {
		return nil, err
	}
	reader := textproto.NewReader(bufio.NewReader(bytes.NewBufferString(buf)))
	header, err := reader.ReadMIMEHeader()
	if err != nil && err != io.EOF {
		return nil, err
	}
	if header.Get("Enabled") != "Yes" {
		return nil, nil
	}
	return header, nil
}

// set changes a setting of each of the network services, so that the
// setting holds whichever network the machine is on. It goes on past a
// service that fails, and returns the first error.
func set(key string, services []string, value ...string) error {
	var first error
	for _, inter := range services {
		_, err := command("networksetup", append([]string{"-set" + key, inter}, value...)...)
		if err != nil && first == nil {
			first = err
		}
	}
	return first
}

// get reads a setting of the network service in use.
func get(key string) (string, error) {
	inter, err := getNetworkInterface()
	if err != nil {
		return "", err
	}
	return command("networksetup", "-get"+key, inter)
}

// getNetworkServices returns the names of the enabled network services.
func getNetworkServices() ([]string, error) {
	order, err := command("networksetup", "-listnetworkserviceorder")
	if err != nil {
		return nil, err
	}
	services := enabledServices(order)
	if len(services) == 0 {
		return nil, errNoService
	}
	return services, nil
}

// enabledServices returns the names of the enabled services in the output of
// networksetup -listnetworkserviceorder.
func enabledServices(order string) []string {
	var names []string
	for _, s := range parseServices(order) {
		names = append(names, s.name)
	}
	return names
}

// getNetworkInterface returns the name of the network service in use.
func getNetworkInterface() (string, error) {
	order, err := command("networksetup", "-listnetworkserviceorder")
	if err != nil {
		return "", err
	}
	// Without a default route there is no answer, which chooseService
	// copes with.
	route, _ := command("route", "-n", "get", "default")
	return chooseService(order, route, deviceConnected)
}

var (
	serviceNameLine   = regexp.MustCompile(`^\((\d+|\*)\)\s*(.*)$`)
	serviceDeviceLine = regexp.MustCompile(`^\(Hardware Port: .*, Device: (.*)\)$`)
)

var errNoService = errors.New("unable to get network interface: no enabled network service")

// service is a network service and the device it runs on.
type service struct {
	name, device string
}

// parseServices returns the enabled services in the output of networksetup
// -listnetworkserviceorder, which describes each service on two lines and
// gives a disabled one (*) for a number:
//
//	(1) Wi-Fi
//	(Hardware Port: Wi-Fi, Device: en0)
func parseServices(order string) []service {
	var services []service
	// Whether the last name line was that of an enabled service, the one
	// its device line belongs to.
	enabled := false
	for _, line := range strings.Split(order, "\n") {
		line = strings.TrimSpace(line)
		// The device line goes first: it starts with a parenthesis too.
		if m := serviceDeviceLine.FindStringSubmatch(line); m != nil {
			if enabled {
				services[len(services)-1].device = strings.TrimSpace(m[1])
			}
			continue
		}
		if m := serviceNameLine.FindStringSubmatch(line); m != nil {
			enabled = m[1] != "*"
			if enabled {
				services = append(services, service{name: m[2]})
			}
		}
	}
	return services
}

// chooseService picks a service from the output of networksetup
// -listnetworkserviceorder. It is the service of the device of the default
// route, as the output of route -n get default names it. Without one, or when
// the device belongs to no service, as the tunnel of a VPN does, it is the
// first connected service in the order of preference of the system, or else
// the first service.
func chooseService(order, route string, connected func(device string) bool) (string, error) {
	enabled := parseServices(order)
	if len(enabled) == 0 {
		return "", errNoService
	}

	device := ""
	for _, line := range strings.Split(route, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "interface:") {
			device = strings.TrimSpace(strings.TrimPrefix(line, "interface:"))
		}
	}
	if device != "" {
		for _, s := range enabled {
			if s.device == device {
				return s.name, nil
			}
		}
	}
	for _, s := range enabled {
		if s.device != "" && connected(s.device) {
			return s.name, nil
		}
	}
	return enabled[0].name, nil
}

// deviceConnected reports whether the network device is up and has an address
// other machines can reach it at.
func deviceConnected(device string) bool {
	iface, err := net.InterfaceByName(device)
	if err != nil || iface.Flags&net.FlagUp == 0 {
		return false
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return false
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.IsGlobalUnicast() {
			return true
		}
	}
	return false
}
