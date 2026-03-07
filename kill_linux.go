//go:build !windows

package main

import "syscall"

func killProcess(pid int) {
	syscall.Kill(-pid, syscall.SIGKILL)
}