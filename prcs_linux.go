//go:build !windows

package main

import (
	"syscall"
	"os/exec"
	)

func killProcess(pid int) {
	syscall.Kill(-pid, syscall.SIGKILL)
}

func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}