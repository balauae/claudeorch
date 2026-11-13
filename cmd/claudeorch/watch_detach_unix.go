//go:build !windows

package main

import "syscall"

// detachedSysProcAttr starts the watcher in its own session so closing the
// terminal that launched it does not kill it.
func detachedSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
