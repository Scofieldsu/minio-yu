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

// Package tray 是桌面模式的系统托盘（仅 Windows 有实现，其他系统 Run 只阻塞到 Quit）。
package tray

// 托盘显示的服务阶段。
const (
	PhaseUninitialized = "uninitialized"
	PhaseStarting      = "starting"
	PhaseRunning       = "running"
	PhaseStopping      = "stopping"
	PhaseStopped       = "stopped"
	PhaseFailed        = "failed"
)

// State 是托盘刷新时读取的状态。
type State struct {
	Phase              string
	Autostart          bool
	AutostartSupported bool
	Switching          bool
}

// Controller 是托盘菜单操作的对象。菜单回调在独立 goroutine 中调用，可以阻塞。
type Controller interface {
	State() State
	OpenConsole()
	StartService()
	StopService()
	RestartService()
	SetAutostart(enabled bool)
	Quit()
}

type texts struct {
	tooltip, open, status, start, stop, restart, autostart, quit string
	phases                                                       map[string]string
	switching                                                    string
}

var catalog = map[string]texts{
	"zh": {
		tooltip: "MinIO Yu 文件存储", open: "打开管理控制台", status: "状态：",
		start: "启动服务", stop: "停止服务", restart: "重启服务", autostart: "开机自启", quit: "退出",
		switching: "正在切换为系统服务…",
		phases: map[string]string{
			PhaseUninitialized: "等待初始化", PhaseStarting: "启动中…", PhaseRunning: "运行中",
			PhaseStopping: "停止中…", PhaseStopped: "已停止", PhaseFailed: "启动失败",
		},
	},
	"en": {
		tooltip: "MinIO Yu Storage", open: "Open Console", status: "Status: ",
		start: "Start", stop: "Stop", restart: "Restart", autostart: "Start at boot", quit: "Quit",
		switching: "Switching to system service…",
		phases: map[string]string{
			PhaseUninitialized: "Waiting for setup", PhaseStarting: "Starting…", PhaseRunning: "Running",
			PhaseStopping: "Stopping…", PhaseStopped: "Stopped", PhaseFailed: "Failed",
		},
	},
}

func textsFor(lang string) texts {
	if t, ok := catalog[lang]; ok {
		return t
	}
	return catalog["en"]
}
