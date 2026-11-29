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

//go:build windows

package service

import (
	"errors"
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// Supported 报告当前系统是否支持系统服务。
func Supported() bool { return true }

// openService 用最小权限打开服务：查询只需普通用户权限，修改启动类型需要管理员或 LocalSystem。
func (m *Manager) openService(access uint32) (*mgr.Service, func(), error) {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, nil, err
	}
	name, err := windows.UTF16PtrFromString(m.Name)
	if err != nil {
		windows.CloseServiceHandle(scm)
		return nil, nil, err
	}
	h, err := windows.OpenService(scm, name, access)
	if err != nil {
		windows.CloseServiceHandle(scm)
		if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			return nil, nil, ErrNotInstalled
		}
		return nil, nil, err
	}
	return &mgr.Service{Name: m.Name, Handle: h}, func() {
		windows.CloseServiceHandle(h)
		windows.CloseServiceHandle(scm)
	}, nil
}

// Query 查询服务是否安装、是否运行、是否开机自启。不需要管理员权限。
func (m *Manager) Query() (State, error) {
	s, closeFn, err := m.openService(windows.SERVICE_QUERY_STATUS | windows.SERVICE_QUERY_CONFIG)
	if errors.Is(err, ErrNotInstalled) {
		return State{}, nil
	}
	if err != nil {
		return State{}, err
	}
	defer closeFn()
	st := State{Installed: true}
	status, err := s.Query()
	if err != nil {
		return st, err
	}
	st.Running = status.State == svc.Running || status.State == svc.StartPending
	cfg, err := s.Config()
	if err != nil {
		return st, err
	}
	st.Autostart = cfg.StartType == mgr.StartAutomatic
	return st, nil
}

// SetAutostart 把启动类型改为自动或手动。需要管理员权限（服务自身以 LocalSystem 运行时可以直接改）。
func (m *Manager) SetAutostart(enabled bool) error {
	s, closeFn, err := m.openService(windows.SERVICE_CHANGE_CONFIG)
	if err != nil {
		return err
	}
	defer closeFn()
	startType := uint32(mgr.StartManual)
	if enabled {
		startType = mgr.StartAutomatic
	}
	return windows.ChangeServiceConfig(s.Handle, windows.SERVICE_NO_CHANGE, startType, windows.SERVICE_NO_CHANGE,
		nil, nil, nil, nil, nil, nil, nil)
}

// IsElevated 报告当前进程是否已有管理员权限。
func IsElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

var procShellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

const (
	seeMaskNoAsync     = 0x00000100
	seeMaskFlagNoUI    = 0x00000400
	seeMaskNoZoneCheck = 0x00800000
)

// shellExecuteInfo 对应 SHELLEXECUTEINFOW。
type shellExecuteInfo struct {
	size       uint32
	mask       uint32
	hwnd       windows.HWND
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
	instApp    windows.Handle
	idList     uintptr
	class      *uint16
	keyClass   windows.Handle
	hotKey     uint32
	icon       windows.Handle
	process    windows.Handle
}

// RunElevated 以管理员身份运行 exe（弹出 UAC），不等待其结束。用户拒绝时返回 ErrElevationCancelled。
func RunElevated(exe string, args []string, dir string) error {
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	params, err := windows.UTF16PtrFromString(commandLine(args))
	if err != nil {
		return err
	}
	cwd, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	// 托盘/服务进程没有窗口：以前台窗口（用户刚点击的浏览器）为父窗口，UAC 才会直接弹到最前面，
	// 否则只在任务栏闪烁。自身已在运行，跳过附件区域检查，免得再弹“无法验证发布者”。
	info := shellExecuteInfo{
		mask:       seeMaskNoAsync | seeMaskFlagNoUI | seeMaskNoZoneCheck,
		hwnd:       windows.GetForegroundWindow(),
		verb:       verb,
		file:       file,
		parameters: params,
		directory:  cwd,
		show:       windows.SW_HIDE,
	}
	info.size = uint32(unsafe.Sizeof(info))

	// ShellExecuteEx 可能经由 COM 外壳扩展执行，须在初始化了 STA 的固定线程上调用
	errc := make(chan error, 1)
	go func() {
		// 不解锁：goroutine 结束时线程随之销毁，COM 状态不会留给其他 goroutine
		runtime.LockOSThread()
		if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE); err == nil {
			defer windows.CoUninitialize()
		}
		ok, _, err := procShellExecuteEx.Call(uintptr(unsafe.Pointer(&info)))
		if ok != 0 {
			err = nil
		}
		errc <- err
	}()
	err = <-errc
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return ErrElevationCancelled
	}
	return err
}

// KillPID 强制结束指定进程；进程已不存在时返回 nil。
func KillPID(pid int) error {
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			return nil
		}
		return err
	}
	defer windows.CloseHandle(h)
	return windows.TerminateProcess(h, 1)
}

// WaitPID 等待指定进程退出；进程已不存在时立即返回 nil。
func WaitPID(pid int, timeout time.Duration) error {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			return nil
		}
		return err
	}
	defer windows.CloseHandle(h)
	ev, err := windows.WaitForSingleObject(h, uint32(timeout.Milliseconds()))
	switch {
	case err != nil:
		return err
	case ev == uint32(windows.WAIT_TIMEOUT):
		return fmt.Errorf("等待进程 %d 退出超时", pid)
	}
	return nil
}
