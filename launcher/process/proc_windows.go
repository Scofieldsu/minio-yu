//go:build windows

package process

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

var (
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
	procGenerateConsoleCtrlEvent = kernel32.NewProc("GenerateConsoleCtrlEvent")
	procGetConsoleWindow         = kernel32.NewProc("GetConsoleWindow")
)

const ctrlBreakEvent = 1 // CTRL_BREAK_EVENT

var errNoConsole = errors.New("launcher 没有控制台，无法发送 CTRL_BREAK")

// setProcAttr 设置 Windows 子进程属性：隐藏控制台窗口，并放进独立进程组，
// 这样 CTRL_BREAK 只发给 minio，不会波及 launcher 自身。
func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}

// afterStart 在启动后的平台特定操作。Windows 不需要额外处理。
func afterStart(cmd *exec.Cmd) {}

// stopProcess 优雅停止：向 minio 所在进程组发送 CTRL_BREAK_EVENT，
// Go 程序（含 minio）会收到 os.Interrupt 并执行正常关闭流程。
// 托盘和服务模式没有控制台，信号送不到，此时直接 Kill。
// 调用方在超时后仍会 Kill 兜底。
func stopProcess(p *os.Process) {
	if err := sendCtrlBreak(p.Pid); err != nil {
		p.Kill()
	}
}

// sendCtrlBreak 只有在 launcher 自己挂着控制台时才有效（子进程继承同一控制台）。
// 没有控制台时 GenerateConsoleCtrlEvent 也会返回成功但信号不会送达，所以先检查。
func sendCtrlBreak(pid int) error {
	if err := procGenerateConsoleCtrlEvent.Find(); err != nil {
		return err
	}
	if hwnd, _, _ := procGetConsoleWindow.Call(); hwnd == 0 {
		return errNoConsole
	}
	r, _, err := procGenerateConsoleCtrlEvent.Call(ctrlBreakEvent, uintptr(pid))
	if r == 0 {
		return err
	}
	return nil
}
