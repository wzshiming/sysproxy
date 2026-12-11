package sysproxy

import "syscall"

// sysProcAttr keeps the tools of the system from opening a console window.
func sysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true}
}
