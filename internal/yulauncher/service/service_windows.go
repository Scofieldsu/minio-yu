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
	"time"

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
	err = windows.ShellExecute(0, verb, file, params, cwd, windows.SW_HIDE)
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return ErrElevationCancelled
	}
	return err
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
