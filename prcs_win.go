//go:build windows

package main

import (
	"os/exec"
	"strconv"
)

func killProcess(pid int) {
	exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid)).Run()
}

func setProcessGroup(cmd *exec.Cmd) {
	return
}