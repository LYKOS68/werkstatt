//go:build !windows

package devagent

import (
	"os/exec"
	"syscall"
)

// setProcessGroup runs the CLI in its own process group, so cancel also stops the tools it spawned.
func setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}

// resolveCLI keeps the path: Unix starts scripts directly, without a shell that mangles arguments.
func resolveCLI(path string) string { return path }
