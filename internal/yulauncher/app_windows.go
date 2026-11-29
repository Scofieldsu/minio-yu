// Copyright (c) 2015-2026 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package yulauncher

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32                         = windows.NewLazySystemDLL("kernel32.dll")
	procGetConsoleProcessList        = kernel32.NewProc("GetConsoleProcessList")
	procGetUserDefaultUILang         = kernel32.NewProc("GetUserDefaultUILanguage")
	user32                           = windows.NewLazySystemDLL("user32.dll")
	procMessageBoxW                  = user32.NewProc("MessageBoxW")
	detachedProcess           uint32 = 0x00000008
)

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

func openBrowser(url string) {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	hideWindow(cmd)
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}

// ownsConsole 报告控制台是否只属于本进程，即从资源管理器双击启动（终端里运行时还有 shell 进程）。
func ownsConsole() bool {
	var pids [4]uint32
	n, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	return n == 1
}

// relaunchDetached 以无控制台方式重新启动自身，用于双击时让黑窗口立即消失。
func relaunchDetached(exe string, args []string) error {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess | windows.CREATE_NEW_PROCESS_GROUP}
	if wd, err := os.Getwd(); err == nil {
		cmd.Dir = wd
	}
	return cmd.Start()
}

func uiLang() string {
	lang, _, _ := procGetUserDefaultUILang.Call()
	if lang&0x3ff == 0x04 { // LANG_CHINESE
		return "zh"
	}
	return "en"
}

// showError 弹出错误对话框（桌面模式没有控制台可输出）。
func showError(title, msg string) {
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(msg)
	const mbIconError, mbSetForeground = 0x10, 0x10000
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbIconError|mbSetForeground)
}
