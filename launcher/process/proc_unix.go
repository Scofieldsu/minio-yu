//go:build !windows

package process

import (
	"os"
	"os/exec"
	"syscall"
)

// setProcAttr 设置 Unix 子进程属性：新进程组，便于发送信号。
func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}

// afterStart Unix 平台无额外操作。
func afterStart(cmd *exec.Cmd) {}

// stopProcess 发送 SIGTERM。
func stopProcess(p *os.Process) {
	p.Signal(syscall.SIGTERM)
}
