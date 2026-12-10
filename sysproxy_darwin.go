package sysproxy

import "net"

var impl backend = networksetup{run: command, connected: deviceConnected}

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
