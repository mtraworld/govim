//go:build windows

package procattr

import (
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// HideConsole sets CREATE_NO_WINDOW so a console child gets no console window
// or console handle. Standard handles and pipes still work. GUI programs
// ignore the flag.
//
// HideWindow stays unset. Its SW_HIDE would reach a GUI app the child
// launches and hide it.
func HideConsole(command *exec.Cmd) {
	if command.SysProcAttr == nil {
		command.SysProcAttr = &syscall.SysProcAttr{}
	}

	command.SysProcAttr.CreationFlags |= windows.CREATE_NO_WINDOW
}

// KeepQuotes passes the argument after cmd.exe /c as written. Go escapes a quote
// as \", which cmd.exe does not read as a quote. Other commands stay as they are.
//
// The quotes around the argument are for cmd.exe, which removes the first and
// the last one and keeps the rest.
func KeepQuotes(command *exec.Cmd) {
	last := len(command.Args) - 1

	isCmd := strings.EqualFold(filepath.Base(command.Path), "cmd.exe")
	if !isCmd || !strings.EqualFold(command.Args[last-1], "/c") {
		return
	}

	if command.SysProcAttr == nil {
		command.SysProcAttr = &syscall.SysProcAttr{}
	}

	var line strings.Builder
	for _, arg := range command.Args[:last] {
		line.WriteString(syscall.EscapeArg(arg) + " ")
	}

	command.SysProcAttr.CmdLine = line.String() + `"` + command.Args[last] + `"`
}
