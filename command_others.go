//go:build !windows
// +build !windows

package sysproxy

import "syscall"

func sysProcAttr() *syscall.SysProcAttr {
	return nil
}
