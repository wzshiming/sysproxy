//go:build !windows && !darwin && !linux
// +build !windows,!darwin,!linux

package sysproxy

func onNoProxy(list []string) error {
	return ErrUnsupported
}

func getNoProxy() ([]string, error) {
	return nil, ErrUnsupported
}

func onProxy(protocol, address string) error {
	return ErrUnsupported
}

func offProxy(protocol string) error {
	return ErrUnsupported
}

func getProxy(protocol string) (string, error) {
	return "", ErrUnsupported
}

func onPAC(pac string) error {
	return ErrUnsupported
}

func offPAC() error {
	return ErrUnsupported
}

func getPAC() (string, error) {
	return "", ErrUnsupported
}

func onAutoDetect() error {
	return ErrUnsupported
}

func offAutoDetect() error {
	return ErrUnsupported
}

func getAutoDetect() (bool, error) {
	return false, ErrUnsupported
}
