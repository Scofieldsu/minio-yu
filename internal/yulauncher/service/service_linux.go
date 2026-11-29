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

//go:build linux

package service

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/kardianos/service"
)

// Supported 报告当前系统是否支持系统服务（Linux 上要求 systemd）。
func Supported() bool {
	_, err := exec.LookPath("systemctl")
	return err == nil
}

// Query 查询 systemd 单元是否安装、是否运行、是否 enable。
func (m *Manager) Query() (State, error) {
	if !Supported() {
		return State{}, nil
	}
	s, err := m.kardianos(false, nil)
	if err != nil {
		return State{}, err
	}
	status, err := s.Status()
	if errors.Is(err, service.ErrNotInstalled) {
		return State{}, nil
	}
	if err != nil {
		return State{}, err
	}
	out, _ := exec.Command("systemctl", "is-enabled", m.Name).Output()
	return State{
		Installed: true,
		Running:   status == service.StatusRunning,
		Autostart: strings.TrimSpace(string(out)) == "enabled",
	}, nil
}

// SetAutostart 执行 systemctl enable / disable。需要 root。
func (m *Manager) SetAutostart(enabled bool) error {
	st, err := m.Query()
	if err != nil {
		return err
	}
	if !st.Installed {
		return ErrNotInstalled
	}
	action := "disable"
	if enabled {
		action = "enable"
	}
	if out, err := exec.Command("systemctl", action, m.Name).CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl %s: %v: %s", action, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// IsElevated 报告当前进程是否以 root 运行。
func IsElevated() bool { return os.Geteuid() == 0 }

// RunElevated 在 Linux 上不弹授权框，提示用户用 sudo 执行。
func RunElevated(exe string, args []string, _ string) error {
	return fmt.Errorf("需要 root 权限，请执行: sudo %s %s", exe, commandLine(args))
}

// KillPID 强制结束指定进程；进程已不存在时返回 nil。
func KillPID(pid int) error {
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}

// WaitPID 等待指定进程退出。
func WaitPID(pid int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("等待进程 %d 退出超时", pid)
		}
		time.Sleep(200 * time.Millisecond)
	}
}
