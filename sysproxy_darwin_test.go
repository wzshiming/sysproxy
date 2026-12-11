package sysproxy

import (
	"strings"
	"testing"
)

func TestChooseService(t *testing.T) {
	const order = `An asterisk (*) denotes that a network service is disabled.
(1) Ethernet
(Hardware Port: Ethernet, Device: en0)

(2) Wi-Fi
(Hardware Port: Wi-Fi, Device: en1)

(3) Thunderbolt Bridge
(Hardware Port: Thunderbolt Bridge, Device: bridge0)
`
	const route = `   route to: default
destination: default
       mask: default
    gateway: 192.168.1.1
  interface: en1
      flags: <UP,GATEWAY,DONE,STATIC,PRCLONING,GLOBAL>
 recvpipe  sendpipe  ssthresh  rtt,msec    rttvar  hopcount      mtu     expire
       0         0         0         0         0         0      1500         0
`
	routeVia := func(device string) string {
		return strings.Replace(route, "en1", device, 1)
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
			order: order,
			route: route,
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
			route: route,
			want:  "Wi-Fi",
		},
		{
			name: "name with parentheses",
			order: `An asterisk (*) denotes that a network service is disabled.
(1) USB 10/100/1000 LAN (2)
(Hardware Port: USB 10/100/1000 LAN, Device: en1)
`,
			route: route,
			want:  "USB 10/100/1000 LAN (2)",
		},
		{
			// The tunnel of a VPN belongs to no service.
			name:      "default route through a VPN",
			order:     order,
			route:     routeVia("utun3"),
			connected: []string{"en1"},
			want:      "Wi-Fi",
		},
		{
			name:      "no default route",
			order:     order,
			connected: []string{"en1", "bridge0"},
			want:      "Wi-Fi",
		},
		{
			name:  "nothing connected",
			order: order,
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
			route:     routeVia("en0"),
			connected: []string{"en0", "en1"},
			want:      "Wi-Fi",
		},
	}
	for _, test := range tests {
		connected := func(device string) bool {
			for _, c := range test.connected {
				if c == device {
					return true
				}
			}
			return false
		}
		got, err := chooseService(test.order, test.route, connected)
		if err != nil {
			t.Errorf("%s: %v", test.name, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s: chooseService() = %q, want %q", test.name, got, test.want)
		}
	}

	none := func(string) bool { return false }
	disabled := `An asterisk (*) denotes that a network service is disabled.
(*) Ethernet
(Hardware Port: Ethernet, Device: en0)
`
	if got, err := chooseService(disabled, route, none); err == nil {
		t.Errorf("chooseService() = %q with every service disabled, want an error", got)
	}
}

func TestEnabledServices(t *testing.T) {
	order := `An asterisk (*) denotes that a network service is disabled.
(1) Ethernet
(Hardware Port: Ethernet, Device: en0)

(*) Thunderbolt Bridge
(Hardware Port: Thunderbolt Bridge, Device: bridge0)

(2) Wi-Fi
(Hardware Port: Wi-Fi, Device: en1)

(3) USB 10/100/1000 LAN (2)
(Hardware Port: USB 10/100/1000 LAN, Device: en5)

(4) VPN
(Hardware Port: L2TP, Device: )
`
	got := enabledServices(order)
	want := []string{"Ethernet", "Wi-Fi", "USB 10/100/1000 LAN (2)", "VPN"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("enabledServices() = %q, want %q", got, want)
	}
	if got := enabledServices(""); len(got) != 0 {
		t.Errorf("enabledServices(\"\") = %q, want none", got)
	}
}

func TestParseAutoDiscovery(t *testing.T) {
	tests := []struct {
		out  string
		want bool
	}{
		{"Auto Proxy Discovery: On", true},
		{"Auto Proxy Discovery: Off", false},
		{"Auto Proxy Discovery: On\n", true},
	}
	for _, test := range tests {
		got, err := parseAutoDiscovery(test.out)
		if err != nil || got != test.want {
			t.Errorf("parseAutoDiscovery(%q) = %v, %v, want %v", test.out, got, err, test.want)
		}
	}
	for _, out := range []string{"", "Auto Proxy Discovery", "Auto Proxy Discovery: Maybe"} {
		if got, err := parseAutoDiscovery(out); err == nil {
			t.Errorf("parseAutoDiscovery(%q) = %v, want an error", out, got)
		}
	}
}
