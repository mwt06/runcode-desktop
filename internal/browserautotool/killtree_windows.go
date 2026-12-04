package browserautotool

import (
	"os/exec"
	"strconv"

	"gitlab.ouc-online.com.cn/aibase/agentloop/executil"
)

func prepareBrowserProcess(_ *exec.Cmd) {}

func killBrowserProcessTree(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	kill := exec.Command("taskkill.exe", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)) //nolint:gosec // fixed program, own child PID
	executil.HideConsoleWindow(kill)
	if err := kill.Run(); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
