//go:build !windows && !darwin && !linux
// +build !windows,!darwin,!linux

package sysproxy

func OnNoProxy(list []string) error {
	return ErrUnsupported
}

func OffNoProxy() error {
	return ErrUnsupported
}

func GetNoProxy() ([]string, error) {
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

func OnPAC(pac string) error {
	return ErrUnsupported
}

func OffPAC() error {
	return ErrUnsupported
}

func GetPAC() (string, error) {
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
