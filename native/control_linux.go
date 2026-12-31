package main

import (
	"os/exec"
	"syscall"
)

func init() {
	prepareControl = func(cmd *exec.Cmd) {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	}
}
