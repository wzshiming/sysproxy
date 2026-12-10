package sysproxy

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// fakeNetworksetup stands in for the networksetup and route tools of macOS,
// answering in the form the real ones use.
type fakeNetworksetup struct {
	t *testing.T
	// order is the output of networksetup -listnetworkserviceorder.
	order string
	// route is the output of route -n get default; without it there is no
	// default route and the tool fails.
	route    string
	services map[string]*fakeService
	calls    []string
}

type fakeService struct {
	proxy  map[string]*fakeServiceProxy
	pac    fakeServiceProxy
	bypass []string
}

type fakeServiceProxy struct {
	enabled bool
	server  string
	port    string
}

const (
	testServiceOrder = `An asterisk (*) denotes that a network service is disabled.
(1) Ethernet
(Hardware Port: Ethernet, Device: en0)

(2) Wi-Fi
(Hardware Port: Wi-Fi, Device: en1)

(3) Thunderbolt Bridge
(Hardware Port: Thunderbolt Bridge, Device: bridge0)
`
	testRoute = `   route to: default
destination: default
       mask: default
    gateway: 192.168.1.1
  interface: en1
      flags: <UP,GATEWAY,DONE,STATIC,PRCLONING,GLOBAL>
 recvpipe  sendpipe  ssthresh  rtt,msec    rttvar  hopcount      mtu     expire
       0         0         0         0         0         0      1500         0
`
)

func newFakeNetworksetup(t *testing.T) *fakeNetworksetup {
	return &fakeNetworksetup{
		t:        t,
		order:    testServiceOrder,
		route:    testRoute,
		services: map[string]*fakeService{},
	}
}

func (f *fakeNetworksetup) service(name string) *fakeService {
	s := f.services[name]
	if s == nil {
		s = &fakeService{proxy: map[string]*fakeServiceProxy{
			"webproxy":       {port: "0"},
			"securewebproxy": {port: "0"},
		}}
		f.services[name] = s
	}
	return s
}

func (f *fakeNetworksetup) run(name string, arg ...string) (string, error) {
	f.calls = append(f.calls, name+" "+strings.Join(arg, " "))
	if name == "route" {
		if !reflect.DeepEqual(arg, []string{"-n", "get", "default"}) {
			f.t.Fatalf("unexpected command: %s %q", name, arg)
		}
		if f.route == "" {
			return "", errors.New("route: writing to routing socket: not in table")
		}
		return strings.TrimSpace(f.route), nil
	}
	if name != "networksetup" || len(arg) == 0 {
		f.t.Fatalf("unexpected command: %s %q", name, arg)
	}
	if arg[0] == "-listnetworkserviceorder" {
		return strings.TrimSpace(f.order), nil
	}
	if len(arg) < 2 {
		f.t.Fatalf("unexpected command: %s %q", name, arg)
	}
	if !strings.Contains(f.order, ") "+arg[1]+"\n") {
		return "", fmt.Errorf("%s is not a recognized network service.\n** Error: The parameters were not valid.", arg[1])
	}
	s := f.service(arg[1])
	option, values := arg[0], arg[2:]
	yesNo := func(b bool) string {
		if b {
			return "Yes"
		}
		return "No"
	}
	switch option {
	case "-getwebproxy", "-getsecurewebproxy":
		p := s.proxy[strings.TrimPrefix(option, "-get")]
		return fmt.Sprintf("Enabled: %s\nServer: %s\nPort: %s\nAuthenticated Proxy Enabled: 0",
			yesNo(p.enabled), p.server, p.port), nil
	case "-setwebproxy", "-setsecurewebproxy":
		if len(values) != 2 {
			break
		}
		// Setting a proxy turns it on, as the real tool does.
		*s.proxy[strings.TrimPrefix(option, "-set")] = fakeServiceProxy{true, values[0], values[1]}
		return "", nil
	case "-setwebproxystate", "-setsecurewebproxystate":
		if len(values) != 1 || (values[0] != "on" && values[0] != "off") {
			break
		}
		s.proxy[strings.TrimSuffix(strings.TrimPrefix(option, "-set"), "state")].enabled = values[0] == "on"
		return "", nil
	case "-getautoproxyurl":
		url := s.pac.server
		if url == "" {
			url = "(null)"
		}
		return fmt.Sprintf("URL: %s\nEnabled: %s", url, yesNo(s.pac.enabled)), nil
	case "-setautoproxyurl":
		if len(values) != 1 {
			break
		}
		s.pac = fakeServiceProxy{enabled: true, server: values[0]}
		return "", nil
	case "-setautoproxystate":
		if len(values) != 1 || (values[0] != "on" && values[0] != "off") {
			break
		}
		s.pac.enabled = values[0] == "on"
		return "", nil
	case "-getproxybypassdomains":
		if len(s.bypass) == 0 {
			return fmt.Sprintf("There aren't any bypass domains set on %s.", arg[1]), nil
		}
		return strings.Join(s.bypass, "\n"), nil
	case "-setproxybypassdomains":
		if len(values) == 0 {
			return "", errors.New("** Error: The parameters were not valid.")
		}
		for _, value := range values {
			if value == "" {
				f.t.Fatalf("an empty bypass domain was set: %q", arg)
			}
		}
		s.bypass = values
		if values[0] == "Empty" {
			s.bypass = nil
		}
		return "", nil
	}
	f.t.Fatalf("unexpected command: %s %q", name, arg)
	return "", nil
}

func TestNetworksetup(t *testing.T) {
	f := newFakeNetworksetup(t)
	testBackend(t, networksetup{run: f.run}, false)

	// Everything went to the service of the default route.
	if len(f.services) != 1 || f.services["Wi-Fi"] == nil {
		t.Errorf("configured the services %v, want only Wi-Fi", reflect.ValueOf(f.services).MapKeys())
	}
}

func TestNetworksetupService(t *testing.T) {
	route := func(device string) string {
		return strings.Replace(testRoute, "en1", device, 1)
	}
	tests := []struct {
		name      string
		order     string
		route     string
		connected []string
		want      string
	}{
		{
			name:  "default route",
			order: testServiceOrder,
			route: testRoute,
			want:  "Wi-Fi",
		},
		{
			// en1 is not en10, though it starts the same.
			name: "device with the same prefix",
			order: `An asterisk (*) denotes that a network service is disabled.
(1) Thunderbolt Ethernet Slot 1
(Hardware Port: Thunderbolt Ethernet Slot 1, Device: en10)

(2) Wi-Fi
(Hardware Port: Wi-Fi, Device: en1)
`,
			route: testRoute,
			want:  "Wi-Fi",
		},
		{
			name: "name with parentheses and spaces",
			order: `An asterisk (*) denotes that a network service is disabled.
(1) USB 10/100/1000 LAN (2)
(Hardware Port: USB 10/100/1000 LAN, Device: en1)
`,
			route: testRoute,
			want:  "USB 10/100/1000 LAN (2)",
		},
		{
			// The tunnel of a VPN belongs to no service.
			name:      "default route through a VPN",
			order:     testServiceOrder,
			route:     route("utun3"),
			connected: []string{"en1"},
			want:      "Wi-Fi",
		},
		{
			name:      "no default route",
			order:     testServiceOrder,
			connected: []string{"en1", "bridge0"},
			want:      "Wi-Fi",
		},
		{
			name:  "nothing connected",
			order: testServiceOrder,
			want:  "Ethernet",
		},
		{
			name: "disabled services",
			order: `An asterisk (*) denotes that a network service is disabled.
(*) Ethernet
(Hardware Port: Ethernet, Device: en0)

(1) VPN
(Hardware Port: L2TP, Device: )

(2) Wi-Fi
(Hardware Port: Wi-Fi, Device: en1)
`,
			route:     route("en0"),
			connected: []string{"en0", "en1"},
			want:      "Wi-Fi",
		},
		{
			name:  "windows line endings",
			order: strings.ReplaceAll(testServiceOrder, "\n", "\r\n"),
			route: strings.ReplaceAll(testRoute, "\n", "\r\n"),
			want:  "Wi-Fi",
		},
	}
	for _, test := range tests {
		f := newFakeNetworksetup(t)
		f.order, f.route = test.order, test.route
		n := networksetup{run: f.run, connected: func(device string) bool {
			for _, c := range test.connected {
				if c == device {
					return true
				}
			}
			return false
		}}
		got, err := n.service()
		if err != nil {
			t.Errorf("%s: %v", test.name, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s: service() = %q, want %q", test.name, got, test.want)
		}
	}

	f := newFakeNetworksetup(t)
	f.order = `An asterisk (*) denotes that a network service is disabled.
(*) Ethernet
(Hardware Port: Ethernet, Device: en0)
`
	n := networksetup{run: f.run}
	if got, err := n.service(); err == nil {
		t.Errorf("service() = %q with every service disabled, want an error", got)
	}
	if err := n.setProxy(kindHTTP, "127.0.0.1", "8080"); err == nil {
		t.Error("setProxy worked with every service disabled")
	}
}

func TestNetworksetupNoProxy(t *testing.T) {
	f := newFakeNetworksetup(t)
	n := networksetup{run: f.run}

	// The sentence networksetup prints for an empty list is not a host.
	got, err := n.getNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("getNoProxy() = %q, want none", got)
	}

	// The defaults of a new service.
	f.service("Wi-Fi").bypass = []string{"*.local", "169.254/16"}
	got, err = n.getNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"*.local", "169.254/16"}; !reflect.DeepEqual(got, want) {
		t.Errorf("getNoProxy() = %q, want %q", got, want)
	}

	// An empty list is cleared with the word the tool has for it.
	if err := n.setNoProxy(nil); err != nil {
		t.Fatal(err)
	}
	if last := f.calls[len(f.calls)-1]; last != "networksetup -setproxybypassdomains Wi-Fi Empty" {
		t.Errorf("cleared the list with %q", last)
	}
}

func TestNetworksetupGet(t *testing.T) {
	f := newFakeNetworksetup(t)
	n := networksetup{run: f.run}
	s := f.service("Wi-Fi")

	// A proxy that is stored but switched off is not in effect.
	*s.proxy["webproxy"] = fakeServiceProxy{enabled: false, server: "127.0.0.1", port: "8080"}
	if got, err := n.getProxy(kindHTTP); err != nil || got != "" {
		t.Errorf("getProxy(http) = %q, %v, want none", got, err)
	}
	s.pac = fakeServiceProxy{enabled: false, server: "http://pac.example.com/"}
	if got, err := n.getPAC(); err != nil || got != "" {
		t.Errorf("getPAC() = %q, %v, want none", got, err)
	}

	// Switched on without anything to use.
	*s.proxy["webproxy"] = fakeServiceProxy{enabled: true, port: "0"}
	if got, err := n.getProxy(kindHTTP); err != nil || got != "" {
		t.Errorf("getProxy(http) = %q, %v, want none", got, err)
	}
	s.pac = fakeServiceProxy{enabled: true}
	if got, err := n.getPAC(); err != nil || got != "" {
		t.Errorf("getPAC() = %q, %v, want none", got, err)
	}

	// The URL of a PAC file has colons of its own.
	s.pac = fakeServiceProxy{enabled: true, server: "http://[::1]:8080/proxy.pac"}
	if got, err := n.getPAC(); err != nil || got != "http://[::1]:8080/proxy.pac" {
		t.Errorf("getPAC() = %q, %v", got, err)
	}
}
