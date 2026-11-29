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
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio/internal/yulauncher/service"
	"github.com/minio/minio/internal/yulauncher/web"
)

// 开机自启 = 系统服务且启动类型为自动。
//
// 桌面/前台实例开启自启时，以管理员身份运行 `service enable --takeover <pid>`：
// 助手进程安装服务（或改为自动启动）后把结果写入 service-switch.json，
// 本实例看到成功结果后退出，助手等本进程退出再启动服务，由服务接管同一端口与数据。

const switchTimeout = 3 * time.Minute

type switchResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

func switchFile(home string) string { return filepath.Join(home, "logs", "service-switch.json") }

func writeSwitchResult(home string, err error) {
	res := switchResult{OK: err == nil}
	if err != nil {
		res.Error = err.Error()
	}
	data, _ := json.Marshal(res)
	path := switchFile(home)
	os.MkdirAll(filepath.Dir(path), 0o755)
	tmp := path + ".tmp"
	if os.WriteFile(tmp, data, 0o644) == nil {
		os.Rename(tmp, path)
	}
}

func readSwitchResult(home string) (switchResult, bool) {
	var res switchResult
	data, err := os.ReadFile(switchFile(home))
	if err != nil || json.Unmarshal(data, &res) != nil {
		return res, false
	}
	return res, true
}

func (a *App) getSwitchErr() string {
	a.switchMu.Lock()
	defer a.switchMu.Unlock()
	return a.switchErr
}

func (a *App) setSwitchErr(s string) {
	a.switchMu.Lock()
	a.switchErr = s
	a.switchMu.Unlock()
}

func (a *App) SetAutostart(enabled bool) (web.AutostartResult, error) {
	if !service.Supported() {
		return web.AutostartResult{}, service.ErrUnsupported
	}
	if !a.Initialized() {
		return web.AutostartResult{}, errNotInitialized
	}
	if a.mode == ModeService {
		if err := a.svc.SetAutostart(enabled); err != nil {
			return web.AutostartResult{}, err
		}
		log.Printf("[launcher] 开机自启已%s", onOff(enabled))
		return web.AutostartResult{Autostart: enabled}, nil
	}

	st, err := a.svc.Query()
	if err != nil {
		return web.AutostartResult{}, err
	}
	if !enabled {
		if !st.Installed || !st.Autostart {
			return web.AutostartResult{}, nil
		}
		if err := a.runPrivileged("service", "disable", "--home", a.home); err != nil {
			return web.AutostartResult{Autostart: true}, err
		}
		if !waitFor(30*time.Second, func() bool { s, err := a.svc.Query(); return err == nil && !s.Autostart }) {
			return web.AutostartResult{Autostart: true}, errors.New("关闭开机自启超时，请查看 logs/launcher.log")
		}
		log.Printf("[launcher] 开机自启已关闭")
		return web.AutostartResult{}, nil
	}

	if a.switching.Load() {
		return web.AutostartResult{Autostart: true, Switching: true}, nil
	}
	os.Remove(switchFile(a.home))
	if err := a.runPrivileged("service", "enable", "--takeover", strconv.Itoa(os.Getpid()), "--home", a.home); err != nil {
		return web.AutostartResult{}, err
	}
	a.setSwitchErr("")
	a.switching.Store(true)
	log.Printf("[launcher] 正在安装系统服务，完成后由服务接管运行")
	go a.awaitSwitch()
	return web.AutostartResult{Autostart: true, Switching: true}, nil
}

// awaitSwitch 等待助手进程的结果：成功则退出本实例，让服务接管。
func (a *App) awaitSwitch() {
	deadline := time.Now().Add(switchTimeout)
	for time.Now().Before(deadline) {
		time.Sleep(300 * time.Millisecond)
		res, ok := readSwitchResult(a.home)
		if !ok {
			continue
		}
		os.Remove(switchFile(a.home))
		if res.OK {
			log.Printf("[launcher] 系统服务已就绪，本实例退出，由服务接管")
			a.RequestQuit()
			return
		}
		log.Printf("[launcher] 安装系统服务失败：%s", res.Error)
		a.setSwitchErr(res.Error)
		a.switching.Store(false)
		return
	}
	a.setSwitchErr("等待系统服务安装超时")
	a.switching.Store(false)
}

// runPrivileged 以管理员身份运行自身的子命令；已是管理员时直接启动（不等待）。
func (a *App) runPrivileged(args ...string) error {
	if service.IsElevated() {
		cmd := exec.Command(a.exe, args...)
		cmd.Dir = a.home
		hideWindow(cmd)
		if err := cmd.Start(); err != nil {
			return err
		}
		go cmd.Wait()
		return nil
	}
	return service.RunElevated(a.exe, args, a.home)
}

func waitFor(timeout time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for {
		if cond() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func onOff(b bool) string {
	if b {
		return "开启"
	}
	return "关闭"
}

func isDistributed(v string) bool { return strings.ContainsAny(v, "{}") || strings.Contains(v, "://") }
