package sysproxy

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"regexp"
	"strings"
)

func OnNoProxy(list []string) error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	domains := make([]string, 0, len(list))
	for _, item := range list {
		if item != "" {
			domains = append(domains, item)
		}
	}
	if len(domains) == 0 {
		// The word networksetup takes for an empty list.
		domains = []string{"Empty"}
	}
	return set("proxybypassdomains", s, domains...)
}

func OffNoProxy() error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	return set("proxybypassdomains", s, "Empty")
}

func GetNoProxy() ([]string, error) {
	s, err := getNetworkInterface()
	if err != nil {
		return nil, err
	}
	m, err := get("proxybypassdomains", s)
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

func OnHTTPS(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	err = set("securewebproxy", s, host, port)
	if err != nil {
		return err
	}
	err = set("securewebproxystate", s, "on")
	if err != nil {
		return err
	}
	return nil
}

func OffHTTPS() error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	err = set("securewebproxystate", s, "off")
	if err != nil {
		return err
	}
	return nil
}

func GetHTTPS() (string, error) {
	s, err := getNetworkInterface()
	if err != nil {
		return "", err
	}
	buf, err := get("securewebproxy", s)
	if err != nil {
		return "", err
	}
	reader := textproto.NewReader(bufio.NewReader(bytes.NewBufferString(buf)))
	header, err := reader.ReadMIMEHeader()
	if err != nil && err != io.EOF {
		return "", err
	}
	if header.Get("Enabled") == "Yes" {
		return net.JoinHostPort(header.Get("Server"), header.Get("Port")), nil
	}
	return "", nil
}

func OnHTTP(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	err = set("webproxy", s, host, port)
	if err != nil {
		return err
	}
	err = set("webproxystate", s, "on")
	if err != nil {
		return err
	}
	return nil
}

func OffHTTP() error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	err = set("webproxystate", s, "off")
	if err != nil {
		return err
	}
	return nil
}

func GetHTTP() (string, error) {
	s, err := getNetworkInterface()
	if err != nil {
		return "", err
	}
	buf, err := get("webproxy", s)
	if err != nil {
		return "", err
	}
	reader := textproto.NewReader(bufio.NewReader(bytes.NewBufferString(buf)))
	header, err := reader.ReadMIMEHeader()
	if err != nil && err != io.EOF {
		return "", err
	}
	if header.Get("Enabled") == "Yes" {
		return net.JoinHostPort(header.Get("Server"), header.Get("Port")), nil
	}
	return "", nil
}

func OnSOCKS(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	err = set("socksfirewallproxy", s, host, port)
	if err != nil {
		return err
	}
	err = set("socksfirewallproxystate", s, "on")
	if err != nil {
		return err
	}
	return nil
}

func OffSOCKS() error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	err = set("socksfirewallproxystate", s, "off")
	if err != nil {
		return err
	}
	return nil
}

func GetSOCKS() (string, error) {
	s, err := getNetworkInterface()
	if err != nil {
		return "", err
	}
	buf, err := get("socksfirewallproxy", s)
	if err != nil {
		return "", err
	}
	reader := textproto.NewReader(bufio.NewReader(bytes.NewBufferString(buf)))
	header, err := reader.ReadMIMEHeader()
	if err != nil && err != io.EOF {
		return "", err
	}
	if header.Get("Enabled") == "Yes" {
		return net.JoinHostPort(header.Get("Server"), header.Get("Port")), nil
	}
	return "", nil
}

// The networksetup of current macOS has no FTP proxy commands any more, so the
// FTP proxy cannot be set or read.

func OnFTP(address string) error {
	return ErrUnsupported
}

func OffFTP() error {
	return ErrUnsupported
}

func GetFTP() (string, error) {
	return "", ErrUnsupported
}

func OnPAC(pac string) error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	err = set("autoproxyurl", s, pac)
	if err != nil {
		return err
	}
	err = set("autoproxystate", s, "on")
	if err != nil {
		return err
	}
	return nil
}

func OffPAC() error {
	s, err := getNetworkServices()
	if err != nil {
		return err
	}
	err = set("autoproxystate", s, "off")
	if err != nil {
		return err
	}
	return nil
}

func GetPAC() (string, error) {
	s, err := getNetworkInterface()
	if err != nil {
		return "", err
	}
	buf, err := get("autoproxyurl", s)
	if err != nil {
		return "", err
	}
	reader := textproto.NewReader(bufio.NewReader(bytes.NewBufferString(buf)))
	header, err := reader.ReadMIMEHeader()
	if err != nil && err != io.EOF {
		return "", err
	}
	if header.Get("Enabled") == "Yes" {
		return header.Get("URL"), nil
	}
	return "", nil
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

func get(key string, inter string) (string, error) {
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
		return nil, fmt.Errorf("unable to get network interface: no enabled network service")
	}
	return services, nil
}

// enabledServices returns the names of the enabled services in the output of
// networksetup -listnetworkserviceorder, which numbers each enabled service
// and gives a disabled one (*) instead.
func enabledServices(order string) []string {
	var names []string
	for _, line := range strings.Split(order, "\n") {
		line = strings.TrimSpace(line)
		if serviceDeviceLine.MatchString(line) {
			continue
		}
		if m := serviceNameLine.FindStringSubmatch(line); m != nil && m[1] != "*" {
			names = append(names, m[2])
		}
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

// chooseService picks a service from the output of networksetup
// -listnetworkserviceorder, which describes each service on two lines and
// gives a disabled one (*) for a number:
//
//	(1) Wi-Fi
//	(Hardware Port: Wi-Fi, Device: en0)
//
// It is the service of the device of the default route, as the output of
// route -n get default names it. Without one, or when the device belongs to
// no service, as the tunnel of a VPN does, it is the first connected service
// in the order of preference of the system, or else the first service.
func chooseService(order, route string, connected func(device string) bool) (string, error) {
	type service struct {
		name, device string
		disabled     bool
	}
	var services []service
	for _, line := range strings.Split(order, "\n") {
		line = strings.TrimSpace(line)
		// The device line goes first: it starts with a parenthesis too.
		if m := serviceDeviceLine.FindStringSubmatch(line); m != nil {
			if len(services) != 0 {
				services[len(services)-1].device = strings.TrimSpace(m[1])
			}
			continue
		}
		if m := serviceNameLine.FindStringSubmatch(line); m != nil {
			services = append(services, service{name: m[2], disabled: m[1] == "*"})
		}
	}
	var enabled []service
	for _, s := range services {
		if !s.disabled {
			enabled = append(enabled, s)
		}
	}
	if len(enabled) == 0 {
		return "", fmt.Errorf("unable to get network interface: no enabled network service")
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
