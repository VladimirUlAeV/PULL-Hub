package downloader

import (
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

func configureCmd(cmd *exec.Cmd) {
	cmd.WaitDelay = 3 * time.Second
	cmd.Cancel = func() error{
		if cmd.Process == nil{
			return nil
		}
		pid := strconv.Itoa(cmd.Process.Pid)
		allProcess := exec.Command("taskkill", "/F", "/T", "/PID", pid)
		allProcess.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if  err := allProcess.Run(); err != nil{
			return cmd.Process.Kill()
		}
		return nil
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}