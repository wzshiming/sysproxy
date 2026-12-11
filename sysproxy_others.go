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

func OnHTTPS(address string) error {
	return ErrUnsupported
}

func OffHTTPS() error {
	return ErrUnsupported
}

func GetHTTPS() (string, error) {
	return "", ErrUnsupported
}

func OnHTTP(address string) error {
	return ErrUnsupported
}

func OffHTTP() error {
	return ErrUnsupported
}

func GetHTTP() (string, error) {
	return "", ErrUnsupported
}

func OnSOCKS(address string) error {
	return ErrUnsupported
}

func OffSOCKS() error {
	return ErrUnsupported
}

func GetSOCKS() (string, error) {
	return "", ErrUnsupported
}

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
	return ErrUnsupported
}

func OffPAC() error {
	return ErrUnsupported
}

func GetPAC() (string, error) {
	return "", ErrUnsupported
}
