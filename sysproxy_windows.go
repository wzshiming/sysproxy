package sysproxy

import (
	"fmt"
	"syscall"
)

var impl backend = wininet{run: command, notify: notifyWinINet}

var procInternetSetOption = syscall.NewLazyDLL("wininet.dll").NewProc("InternetSetOptionW")

// Options of InternetSetOption that make WinINet read its settings again.
const (
	internetOptionRefresh         = 37
	internetOptionSettingsChanged = 39
)

// notifyWinINet makes the running programs take up the proxy settings that
// were written to the registry. Without it they keep the settings they
// started with.
func notifyWinINet() error {
	if err := procInternetSetOption.Find(); err != nil {
		return err
	}
	for _, option := range []uintptr{internetOptionSettingsChanged, internetOptionRefresh} {
		ok, _, err := procInternetSetOption.Call(0, option, 0, 0)
		if ok == 0 {
			if errno, isErrno := err.(syscall.Errno); !isErrno || errno != 0 {
				return fmt.Errorf("sysproxy: InternetSetOption(%d): %w", option, err)
			}
			return fmt.Errorf("sysproxy: InternetSetOption(%d) failed", option)
		}
	}
	return nil
}
