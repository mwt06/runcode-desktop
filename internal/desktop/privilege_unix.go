//go:build !windows

package desktop

import (
	"os"
	"runtime"
)

// macOS 没有 DISPLAY，模型必须显式传 -A；不伪造 DISPLAY 影响其他 GUI 工具。
func askpassAvailable() bool { return runtime.GOOS == "darwin" || os.Getenv("DISPLAY") != "" }

func (a *App) privilegeReady() bool { return a.askpassReady() }

func (a *App) platformPrivilegePrompt() string {
	if !a.privilegeReady() {
		return ""
	}
	prompt := privilegePrompt()
	if runtime.GOOS == "darwin" {
		prompt += "On macOS, always use `/usr/bin/sudo -A -k <command>`: -A selects the application password dialog without a terminal, and -k requires fresh authorization. Do not use sudo -S or ask for a password in chat. Homebrew itself must run as the regular user, not under sudo.\n"
	}
	return prompt
}

// ---- 提示词 --------------------------------------------------------------
