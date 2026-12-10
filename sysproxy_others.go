//go:build !windows && !darwin && !linux
// +build !windows,!darwin,!linux

package sysproxy

var impl backend = unsupported{}

// unsupported is the backend of the systems this package cannot configure.
type unsupported struct{}

func (unsupported) setProxy(kind, host, port string) error { return ErrUnsupported }
func (unsupported) clearProxy(kind string) error           { return ErrUnsupported }
func (unsupported) getProxy(kind string) (string, error)   { return "", ErrUnsupported }
func (unsupported) setPAC(url string) error                { return ErrUnsupported }
func (unsupported) clearPAC() error                        { return ErrUnsupported }
func (unsupported) getPAC() (string, error)                { return "", ErrUnsupported }
func (unsupported) setNoProxy(list []string) error         { return ErrUnsupported }
func (unsupported) getNoProxy() ([]string, error)          { return nil, ErrUnsupported }
