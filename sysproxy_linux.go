package sysproxy

// desktop is the proxy settings of a Linux desktop. Each desktop has one mode
// at a time: the HTTP, HTTPS, SOCKS and FTP proxies, a PAC, or the automatic
// detection.
type desktop interface {
	onProxy(protocol, address string) error
	offProxy(protocol string) error
	getProxy(protocol string) (string, error)
	onNoProxy(list []string) error
	getNoProxy() ([]string, error)
	onPAC(pac string) error
	offPAC() error
	getPAC() (string, error)
	onAutoDetect() error
	offAutoDetect() error
	getAutoDetect() (bool, error)
}

// currentDesktop returns the proxy settings of the desktop in use: those of
// KDE on KDE Plasma with its tools installed, in kde_linux.go, and those of
// GNOME elsewhere, in gnome_linux.go.
func currentDesktop() desktop {
	if k, ok := kdeDesktop(); ok {
		return k
	}
	return gnome{}
}

// protocols are the kinds of proxy of manual mode.
var protocols = []string{protocolHTTP, protocolHTTPS, protocolSOCKS, protocolFTP}

func OnNoProxy(list []string) error { return currentDesktop().onNoProxy(list) }

func OffNoProxy() error { return OnNoProxy(nil) }

func GetNoProxy() ([]string, error) { return currentDesktop().getNoProxy() }

func onProxy(protocol, address string) error {
	return currentDesktop().onProxy(protocol, address)
}

func offProxy(protocol string) error { return currentDesktop().offProxy(protocol) }

func getProxy(protocol string) (string, error) { return currentDesktop().getProxy(protocol) }

func OnPAC(pac string) error { return currentDesktop().onPAC(pac) }

func OffPAC() error { return currentDesktop().offPAC() }

func GetPAC() (string, error) { return currentDesktop().getPAC() }

func onAutoDetect() error { return currentDesktop().onAutoDetect() }

func offAutoDetect() error { return currentDesktop().offAutoDetect() }

func getAutoDetect() (bool, error) { return currentDesktop().getAutoDetect() }
