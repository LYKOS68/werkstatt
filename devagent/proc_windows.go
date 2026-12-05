//go:build windows

package devagent

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// setProcessGroup has no process groups on Windows; cancel kills only the CLI process itself.
func setProcessGroup(cmd *exec.Cmd) {
	cmd.Cancel = func() error { return cmd.Process.Kill() }
}

// npmTarget matches the binary an npm .cmd shim starts, e.g. "%dp0%\node_modules\opencode-ai\bin\opencode.exe".
var npmTarget = regexp.MustCompile(`"%dp0%\\([^"]+\.exe)"`)

// resolveCLI returns the .exe behind an npm .cmd shim: cmd.exe cuts arguments at the first newline
// and at 8191 characters, which drops the protocol bundle and the --format and --resume flags.
func resolveCLI(path string) string {
	if !strings.EqualFold(filepath.Ext(path), ".cmd") {
		return path
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return path
	}
	m := npmTarget.FindSubmatch(data)
	if m == nil {
		return path
	}
	exe := filepath.Join(filepath.Dir(path), string(m[1]))
	if _, err := os.Stat(exe); err != nil {
		return path
	}
	return exe
}
