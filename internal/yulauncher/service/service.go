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

// Package service 把启动器注册为系统服务（Windows 服务 / Linux systemd），
// 并提供开机自启（服务启动类型）的查询与修改、以管理员身份重新运行自身。
package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/kardianos/service"
)

// DefaultName 是系统服务名。
const DefaultName = "minio-yu"

var (
	// ErrNotInstalled 服务尚未安装。
	ErrNotInstalled = errors.New("系统服务尚未安装")
	// ErrElevationCancelled 用户拒绝了管理员授权（UAC）。
	ErrElevationCancelled = errors.New("已取消管理员授权")
	// ErrUnsupported 当前系统不支持系统服务。
	ErrUnsupported = errors.New("当前系统不支持系统服务")
)

// State 是服务的安装与运行状态。
type State struct {
	Installed bool `json:"installed"`
	Running   bool `json:"running"`
	Autostart bool `json:"autostart"`
}

// Manager 管理以 Exe 为程序、Home 为数据目录的系统服务。
type Manager struct {
	Name string
	Exe  string
	Home string
}

// New 返回默认服务名的 Manager。
func New(exe, home string) *Manager {
	return &Manager{Name: DefaultName, Exe: exe, Home: home}
}

func (m *Manager) config(autostart bool) *service.Config {
	startType := "manual"
	if autostart {
		startType = "automatic"
	}
	opts := service.KeyValue{
		"StartType":              startType,
		"OnFailure":              "restart",
		"OnFailureDelayDuration": "5s",
		"Restart":                "on-failure", // systemd
		"LimitNOFILE":            65536,
	}
	return &service.Config{
		Name:             m.Name,
		DisplayName:      "MinIO Yu",
		Description:      "MinIO Yu 对象存储（由 minio-yu 启动器管理）",
		Executable:       m.Exe,
		Arguments:        []string{"run", "--service", "--home", m.Home},
		WorkingDirectory: m.Home,
		Option:           opts,
	}
}

type program struct {
	run    func(ctx context.Context) error
	cancel context.CancelFunc
	done   chan struct{}
}

func (p *program) Start(service.Service) error {
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel, p.done = cancel, make(chan struct{})
	go func() {
		defer close(p.done)
		if err := p.run(ctx); err != nil {
			fmt.Println("[service]", err)
			if ctx.Err() == nil {
				os.Exit(1) // 交给服务管理器按失败策略重启
			}
		}
	}()
	return nil
}

func (p *program) Stop(service.Service) error {
	if p.cancel != nil {
		p.cancel()
		<-p.done // 等 minio 优雅退出后再报告已停止
	}
	return nil
}

func (m *Manager) kardianos(autostart bool, run func(context.Context) error) (service.Service, error) {
	if run == nil {
		run = func(context.Context) error { return nil }
	}
	return service.New(&program{run: run}, m.config(autostart))
}

// Run 在服务管理器下运行 fn（阻塞，直到服务被停止）。
func (m *Manager) Run(fn func(context.Context) error) error {
	s, err := m.kardianos(false, fn)
	if err != nil {
		return err
	}
	return s.Run()
}

// Install 安装服务；autostart 决定启动类型为自动还是手动。需要管理员权限。
func (m *Manager) Install(autostart bool) error {
	if !Supported() {
		return ErrUnsupported
	}
	s, err := m.kardianos(autostart, nil)
	if err != nil {
		return err
	}
	if err := s.Install(); err != nil {
		return err
	}
	// systemd 安装时总会 enable，按要求改回
	if !autostart {
		return m.SetAutostart(false)
	}
	return nil
}

// Uninstall 停止并卸载服务。需要管理员权限。
func (m *Manager) Uninstall() error {
	st, err := m.Query()
	if err != nil {
		return err
	}
	if !st.Installed {
		return ErrNotInstalled
	}
	if st.Running {
		if err := m.Stop(); err != nil {
			return err
		}
	}
	s, err := m.kardianos(false, nil)
	if err != nil {
		return err
	}
	return s.Uninstall()
}

// Start / Stop / Restart 控制服务运行。需要管理员权限。
func (m *Manager) Start() error   { return m.control("start") }
func (m *Manager) Stop() error    { return m.control("stop") }
func (m *Manager) Restart() error { return m.control("restart") }

func (m *Manager) control(action string) error {
	st, err := m.Query()
	if err != nil {
		return err
	}
	if !st.Installed {
		return ErrNotInstalled
	}
	s, err := m.kardianos(false, nil)
	if err != nil {
		return err
	}
	return service.Control(s, action)
}

// Interactive 报告当前进程是否运行在交互式会话中（而非由服务管理器启动）。
func Interactive() bool { return service.Interactive() }

// commandLine 按 Windows 命令行规则拼接参数（与 syscall.EscapeArg 相同，Linux 下提示命令也用它）。
func commandLine(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = escapeArg(a)
	}
	return strings.Join(quoted, " ")
}

func escapeArg(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\"") {
		return s
	}
	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			slashes++
		case '"':
			b.WriteString(strings.Repeat(`\`, slashes+1))
			slashes = 0
		default:
			slashes = 0
		}
		b.WriteByte(s[i])
	}
	b.WriteString(strings.Repeat(`\`, slashes))
	b.WriteByte('"')
	return b.String()
}
