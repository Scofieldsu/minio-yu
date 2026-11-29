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
	"context"
	"log"
	"net/http"
	"time"

	"github.com/minio/minio/internal/yulauncher/config"
	"github.com/minio/minio/internal/yulauncher/process"
	"github.com/minio/minio/internal/yulauncher/service"
	"github.com/minio/minio/internal/yulauncher/setup"
	"github.com/minio/minio/internal/yulauncher/web"
)

var errNotInitialized = &web.Error{Status: http.StatusConflict, Code: "not_initialized", Msg: "尚未完成初始化"}

func (a *App) Initialized() bool { return a.config() != nil }
func (a *App) Version() string   { return Version }
func (a *App) Mode() string      { return a.mode }

func (a *App) RootCredentials() (string, string) {
	cfg := a.config()
	if cfg == nil {
		return "", ""
	}
	return cfg.Get(config.KeyRootUser), cfg.Get(config.KeyRootPassword)
}

func (a *App) ConsoleAddr() string { return a.mgr.ConsoleAddr() }

func (a *App) Status() web.Status {
	ps := a.mgr.Status()
	st := web.Status{
		State:            string(ps.State),
		PID:              ps.PID,
		Restarts:         ps.Restarts,
		LastError:        ps.LastError,
		Version:          Version,
		Mode:             a.mode,
		Home:             a.home,
		ServiceSupported: service.Supported(),
		Switching:        a.switching.Load(),
		SwitchError:      a.getSwitchErr(),
	}
	if !ps.StartedAt.IsZero() {
		t := ps.StartedAt
		st.StartedAt = &t
		st.UptimeSec = int64(time.Since(t).Seconds())
	}
	if cfg := a.config(); cfg != nil {
		st.User = cfg.Get(config.KeyRootUser)
		st.LANIP = a.cachedLANIP()
		st.WebURL = displayURL(cfg.Get(config.KeyWebAddress), st.LANIP)
		st.S3URL = displayURL(cfg.Get(config.KeyAPIAddress), st.LANIP)
	}
	if s, err := a.svc.Query(); err == nil {
		st.ServiceInstalled = s.Installed
		st.Autostart = s.Installed && s.Autostart
	}
	return st
}

func (a *App) Start() error {
	if !a.Initialized() {
		return errNotInitialized
	}
	return a.mgr.Start()
}

func (a *App) Stop(ctx context.Context) error { return a.mgr.Stop(ctx) }

var errNotDesktop = &web.Error{Status: http.StatusConflict, Code: "not_desktop", Msg: "只有桌面程序可以从网页退出"}

func (a *App) Quit() error {
	if a.mode != ModeDesktop {
		return errNotDesktop
	}
	time.AfterFunc(300*time.Millisecond, a.RequestQuit)
	return nil
}

// Restart 重启 minio；Web 地址在配置里改过时，随后切换 Web 入口。
func (a *App) Restart(ctx context.Context) (web.RestartResult, error) {
	cfg := a.config()
	if cfg == nil {
		return web.RestartResult{}, errNotInitialized
	}
	if err := a.mgr.Restart(ctx); err != nil {
		return web.RestartResult{}, err
	}
	want := cfg.Get(config.KeyWebAddress)
	a.rebindLater(want)
	return web.RestartResult{WebPort: addrPort(want)}, nil
}

func (a *App) setupEnv() setup.Env {
	return setup.Env{Home: a.home, CurrentWebPort: a.web.Port(), ServiceSupported: service.Supported()}
}

func (a *App) SetupDefaults() setup.Defaults {
	d := a.setupEnv().Defaults()
	d.LANIP = a.cachedLANIP()
	return d
}

func (a *App) Switching() bool { return a.switching.Load() }

func (a *App) MinioState() string { return string(a.mgr.Status().State) }

// Setup 写入初始配置并启动 minio，随后把 Web 入口切到配置的地址。
func (a *App) Setup(req setup.Request) (setup.Result, error) {
	a.mu.Lock()
	if a.cfg != nil {
		a.mu.Unlock()
		return setup.Result{}, &web.Error{Status: http.StatusConflict, Code: "initialized", Msg: "已完成初始化"}
	}
	in, err := a.setupEnv().Validate(req)
	if err == nil {
		err = config.Create(a.cfgPath, in)
	}
	var cfg *config.Config
	if err == nil {
		cfg, err = config.Load(a.cfgPath)
	}
	if err != nil {
		a.mu.Unlock()
		return setup.Result{}, err
	}
	a.cfg = cfg
	a.mu.Unlock()

	log.Printf("[launcher] 初始化完成，配置已写入 %s", a.cfgPath)
	if err := a.mgr.Start(); err != nil {
		log.Printf("[launcher] minio 启动失败：%v", err)
	}
	want := cfg.Get(config.KeyWebAddress)
	a.rebindLater(want)
	res := setup.Result{WebPort: addrPort(want)}
	if req.Autostart {
		r, err := a.SetAutostart(true)
		if err != nil {
			res.SwitchError = err.Error()
		} else {
			res.Switching = r.Switching
		}
	}
	return res, nil
}

func (a *App) Config() web.ConfigView {
	cfg := a.config()
	if cfg == nil {
		return web.ConfigView{Home: a.home}
	}
	return web.ConfigView{Fields: cfg.Fields(), Raw: cfg.Raw(), Home: a.home}
}

func (a *App) PreviewConfig(f config.Fields) (string, error) {
	cfg := a.config()
	if cfg == nil {
		return "", errNotInitialized
	}
	return cfg.Preview(cfg.Updates(f))
}

func (a *App) SaveConfig(f config.Fields) (web.SaveResult, error) {
	cfg := a.config()
	if cfg == nil {
		return web.SaveResult{}, errNotInitialized
	}
	updates := cfg.Updates(f)
	if err := a.checkResources(cfg, f); err != nil {
		return web.SaveResult{}, err
	}
	changed := cfg.Changed(updates)
	if err := cfg.Update(updates); err != nil {
		return web.SaveResult{}, err
	}
	names := make([]string, 0, len(changed))
	for _, k := range changed {
		if n := config.FieldName(k); n != "" {
			names = append(names, n)
		}
	}
	if len(changed) > 0 {
		log.Printf("[launcher] 配置已保存：%v", names)
	}
	return web.SaveResult{RestartRequired: config.RestartRequired(changed), Changed: names}, nil
}

// checkResources 检查改动后的端口是否空闲、数据目录是否可写（格式校验由 config 负责）。
func (a *App) checkResources(cfg *config.Config, f config.Fields) error {
	cur := cfg.Fields()
	if f.WebPort != cur.WebPort && f.WebPort != a.web.Port() && f.WebPort > 0 && f.WebPort < 65536 && !setup.PortFree(f.WebPort) {
		return &config.FieldError{Key: config.KeyWebAddress, Msg: "Web 端口已被占用"}
	}
	if f.S3Port != cur.S3Port && f.S3Port > 0 && f.S3Port < 65536 && !setup.PortFree(f.S3Port) {
		return &config.FieldError{Key: config.KeyAPIAddress, Msg: "S3 端口已被占用"}
	}
	if f.Volumes != cur.Volumes && f.Volumes != "" && !isDistributed(f.Volumes) {
		if !setup.Writable(config.ResolveIn(a.home, f.Volumes)) {
			return &config.FieldError{Key: config.KeyVolumes, Msg: "数据目录无法创建或不可写"}
		}
	}
	return nil
}

func (a *App) Logs() web.LogSource { return a.minioLog }

func (a *App) running() bool { return a.mgr.Status().State == process.StateRunning }
