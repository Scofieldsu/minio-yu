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

// Package yulauncher 是 minio-yu 的启动器：同一个 exe 以启动器身份运行时，
// 负责初始化向导、托管 minio 子进程、提供唯一的 Web 入口与服务管理接口。
package yulauncher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/minio/madmin-go/v3"
	"github.com/minio/minio/internal/yulauncher/config"
	"github.com/minio/minio/internal/yulauncher/process"
	"github.com/minio/minio/internal/yulauncher/service"
	"github.com/minio/minio/internal/yulauncher/setup"
	"github.com/minio/minio/internal/yulauncher/web"
	"github.com/minio/minio/internal/yunet"
	"github.com/minio/minio/pkg/yuconsoleassets"
)

// Version 由构建脚本注入：-ldflags "-X github.com/minio/minio/internal/yulauncher.Version=..."。
var Version = "dev"

// 运行模式。
const (
	ModeDesktop    = "desktop"    // Windows 双击运行，带托盘
	ModeForeground = "foreground" // 终端前台运行
	ModeService    = "service"    // 由系统服务管理器托管
)

// AlreadyRunningError 表示同一 Web 地址上已有启动器在运行。
type AlreadyRunningError struct{ URL string }

func (e *AlreadyRunningError) Error() string { return "minio-yu 已在运行：" + e.URL }

// App 是一次启动器运行的全部状态，实现 web.Backend。
type App struct {
	home, exe, mode string
	cfgPath         string
	echo            io.Writer

	mu      sync.RWMutex
	cfg     *config.Config // 未初始化时为 nil
	webAddr string         // Web 入口当前监听的（配置）地址

	minioLog    *process.LogHub
	launcherLog *process.LogHub
	mgr         *process.Manager
	web         *web.Server
	svc         *service.Manager

	switching atomic.Bool
	switchMu  sync.Mutex
	switchErr string

	quit     chan struct{}
	quitOnce sync.Once

	lanMu     sync.Mutex
	lanIP     string
	lanIPTime time.Time

	// 以下字段在测试中替换。
	assets       fs.FS
	setupListen  []string
	openURL      func(string)
	childCommand func() (string, []string, error)
	healthURL    func() string
	adminStop    func(context.Context) error
}

// NewApp 创建启动器；home 是配置、数据与日志所在目录。
func NewApp(home, mode string, echo io.Writer) (*App, error) {
	exe, err := executable()
	if err != nil {
		return nil, err
	}
	a := &App{
		home:    home,
		exe:     exe,
		mode:    mode,
		cfgPath: filepath.Join(home, "config.env"),
		echo:    echo,
		quit:    make(chan struct{}),
		assets:  yuconsoleassets.GetAssets(),
		openURL: openBrowser,
		svc:     service.New(exe, home),
	}
	for p := 9001; p <= 9010; p++ {
		a.setupListen = append(a.setupListen, "127.0.0.1:"+strconv.Itoa(p))
	}
	a.setupListen = append(a.setupListen, "127.0.0.1:0")
	a.childCommand = a.defaultChildCommand
	a.healthURL = a.defaultHealthURL
	a.adminStop = a.defaultAdminStop
	return a, nil
}

func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	return exe, nil
}

func (a *App) config() *config.Config {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.cfg
}

// Launch 读取配置、打开日志、监听 Web 入口并启动 minio（已初始化时）。不阻塞。
func (a *App) Launch() error {
	migrated, err := a.loadConfig()
	if err != nil {
		return err
	}
	listen, err := a.pickListenAddr()
	if err != nil {
		return err
	}
	if err := a.openLogs(); err != nil {
		return err
	}
	if migrated {
		log.Printf("[launcher] 已把旧版配置迁移到 %s", a.cfgPath)
	}
	a.mgr = process.New(process.Options{
		Command:     a.childCommand,
		WorkDir:     a.home,
		Output:      a.minioLog,
		Env:         a.childEnv,
		HealthURL:   a.healthURL,
		AutoRestart: func() bool { cfg := a.config(); return cfg != nil && cfg.GetBool(config.KeyAutoRestart) },
		AdminStop:   a.adminStop,
	})
	a.web = web.New(a, a.assets)
	if err := a.listenFirst(listen); err != nil {
		a.closeLogs()
		return err
	}
	url := a.localURL()
	if cfg := a.config(); cfg != nil {
		if err := cfg.Validate(); err != nil {
			log.Printf("[launcher] 配置有误：%v（请在“系统设置”中修正）", err)
		}
		log.Printf("[launcher] MinIO Yu %s 已启动（%s 模式），访问地址：%s", Version, a.mode, a.webURL())
		if err := a.mgr.Start(); err != nil {
			log.Printf("[launcher] minio 启动失败：%v", err)
		}
		if a.mode == ModeDesktop && cfg.GetBool(config.KeyOpenBrowser) {
			a.openURL(url)
		}
	} else {
		log.Printf("[launcher] 尚未初始化，请在浏览器中完成设置：%s#/setup", url)
		if a.mode != ModeService && os.Getenv(config.KeyOpenBrowser) != "false" {
			a.openURL(url + "#/setup")
		}
	}
	return nil
}

// Wait 阻塞到 ctx 结束或 RequestQuit 被调用。
func (a *App) Wait(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-a.quit:
	}
}

// RequestQuit 让 Wait 返回。
func (a *App) RequestQuit() { a.quitOnce.Do(func() { close(a.quit) }) }

// Done 在 RequestQuit 后关闭。
func (a *App) Done() <-chan struct{} { return a.quit }

// Shutdown 停止 minio 与 Web 入口。
func (a *App) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if a.mgr != nil {
		if err := a.mgr.Stop(ctx); err != nil {
			log.Printf("[launcher] 停止 minio 失败：%v", err)
		}
	}
	if a.web != nil {
		sctx, scancel := context.WithTimeout(context.Background(), 3*time.Second)
		a.web.Shutdown(sctx)
		scancel()
	}
	log.Printf("[launcher] 已退出")
	a.closeLogs()
}

func (a *App) loadConfig() (migrated bool, err error) {
	cfg, err := config.Load(a.cfgPath)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("读取配置 %s 失败：%w", a.cfgPath, err)
	}
	if cfg.Migrate() {
		if err := cfg.Save(); err != nil {
			return false, fmt.Errorf("保存迁移后的配置失败：%w", err)
		}
		migrated = true
	}
	a.cfg = cfg
	return migrated, nil
}

func (a *App) openLogs() error {
	dir := filepath.Join(a.home, "logs")
	if os.MkdirAll(dir, 0o755) != nil || !setup.Writable(dir) {
		dir = filepath.Join(os.TempDir(), "minio-yu-logs")
	}
	maxMB := 50
	if cfg := a.config(); cfg != nil && cfg.GetInt(config.KeyLogMaxMB) > 0 {
		maxMB = cfg.GetInt(config.KeyLogMaxMB)
	}
	var err error
	if a.minioLog, err = process.NewLogHub(filepath.Join(dir, "minio.log"), maxMB, 5, a.echo); err != nil {
		return fmt.Errorf("打开日志失败：%w", err)
	}
	if a.launcherLog, err = process.NewLogHub(filepath.Join(dir, "launcher.log"), maxMB, 5, nil); err != nil {
		a.minioLog.Close()
		return fmt.Errorf("打开日志失败：%w", err)
	}
	// 启动器事件同时进入 minio.log，服务管理页的实时日志能看到启停过程。
	log.SetOutput(io.MultiWriter(a.launcherLog, a.minioLog))
	log.SetFlags(log.LstdFlags)
	return nil
}

func (a *App) closeLogs() {
	log.SetOutput(os.Stderr)
	if a.launcherLog != nil {
		a.launcherLog.Close()
	}
	if a.minioLog != nil {
		a.minioLog.Close()
	}
}

// pickListenAddr 决定 Web 入口地址，并做单实例检测。
func (a *App) pickListenAddr() (string, error) {
	if cfg := a.config(); cfg != nil {
		addr := cfg.Get(config.KeyWebAddress)
		if url, ok := pingLauncher(addr); ok {
			return "", &AlreadyRunningError{URL: url}
		}
		return addr, nil
	}
	if len(a.setupListen) > 0 {
		if url, ok := pingLauncher(a.setupListen[0]); ok {
			return "", &AlreadyRunningError{URL: url}
		}
	}
	return "", nil // 初始化模式：由 listenFirst 依次尝试 setupListen
}

func (a *App) listenFirst(addr string) error {
	if addr != "" {
		if err := a.web.Listen(addr); err != nil {
			return fmt.Errorf("无法监听 Web 地址 %s：%w（端口被占用时可修改 config.env 中的 %s）", addr, err, config.KeyWebAddress)
		}
		a.setWebAddr(addr)
		return nil
	}
	var lastErr error
	for _, cand := range a.setupListen {
		if p := addrPort(cand); p != 0 && !setup.PortFree(p) {
			continue
		}
		if lastErr = a.web.Listen(cand); lastErr == nil {
			a.setWebAddr(cand)
			return nil
		}
	}
	return fmt.Errorf("无法监听 Web 入口：%v", lastErr)
}

func (a *App) setWebAddr(addr string) {
	a.mu.Lock()
	a.webAddr = addr
	a.mu.Unlock()
}

// rebindLater 在当前请求返回后把 Web 入口切换到 addr。
func (a *App) rebindLater(addr string) {
	a.mu.RLock()
	cur := a.webAddr
	a.mu.RUnlock()
	if addr == cur {
		return
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		if err := a.web.Listen(addr); err != nil {
			log.Printf("[launcher] 切换 Web 地址到 %s 失败，继续使用 %s：%v", addr, cur, err)
			return
		}
		a.setWebAddr(addr)
		log.Printf("[launcher] Web 入口已切换到 %s", a.webURL())
	}()
}

func (a *App) defaultChildCommand() (string, []string, error) {
	cfg := a.config()
	if cfg == nil {
		return "", nil, errors.New("尚未完成初始化")
	}
	return a.exe, cfg.ChildArgs(), nil
}

func (a *App) childEnv() ([]string, error) {
	cfg := a.config()
	if cfg == nil {
		return nil, errors.New("尚未完成初始化")
	}
	env := cfg.ChildEnv()
	return append(env, "MINIO_BROWSER=on", "MINIO_BROWSER_REDIRECT_URL="+a.webURL()), nil
}

func (a *App) defaultHealthURL() string {
	cfg := a.config()
	if cfg == nil {
		return ""
	}
	return "http://" + loopbackHostPort(cfg.Get(config.KeyAPIAddress)) + "/minio/health/live"
}

// defaultAdminStop 通过管理接口让 minio 优雅退出（Windows 上无法向子进程发送 Ctrl+C）。
func (a *App) defaultAdminStop(ctx context.Context) error {
	cfg := a.config()
	if cfg == nil {
		return errors.New("尚未完成初始化")
	}
	adm, err := madmin.New(loopbackHostPort(cfg.Get(config.KeyAPIAddress)),
		cfg.Get(config.KeyRootUser), cfg.Get(config.KeyRootPassword), false)
	if err != nil {
		return err
	}
	return adm.ServiceStopV2(ctx)
}

// localURL 是本机浏览器打开 Web 入口用的地址。
func (a *App) localURL() string {
	port := a.web.Port()
	host := "127.0.0.1"
	if h, _, err := net.SplitHostPort(a.web.Addr()); err == nil {
		if ip := net.ParseIP(h); ip != nil && !ip.IsUnspecified() && !ip.IsLoopback() {
			host = h
		}
	}
	return "http://" + net.JoinHostPort(host, strconv.Itoa(port)) + "/"
}

// webURL 是对外展示的 Web 地址：开启局域网访问时用本机局域网 IP。
func (a *App) webURL() string {
	cfg := a.config()
	if cfg == nil {
		return a.localURL()
	}
	return displayURL(cfg.Get(config.KeyWebAddress), a.cachedLANIP())
}

func (a *App) cachedLANIP() string {
	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	if time.Since(a.lanIPTime) > 30*time.Second {
		a.lanIP = yunet.PrimaryLANIP()
		a.lanIPTime = time.Now()
	}
	return a.lanIP
}

func displayURL(addr, lanIP string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	ip := net.ParseIP(host)
	switch {
	case host == "" || (ip != nil && ip.IsUnspecified()):
		host = lanIP
		if host == "" {
			host = "127.0.0.1"
		}
	case config.IsLoopbackHost(host):
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

// loopbackHostPort 把监听地址转成本机可连接的地址（0.0.0.0 → 127.0.0.1）。
func loopbackHostPort(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) || config.IsLoopbackHost(host) {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

func addrPort(addr string) int {
	_, p, err := net.SplitHostPort(addr)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(p)
	return n
}

// pingLauncher 判断 addr 上是否已有 minio-yu 启动器。
func pingLauncher(addr string) (string, bool) {
	base, _, ok := launcherInfo(addr)
	return base, ok
}

// launcherInfo 请求 addr 上的 /api/launcher/ping，返回访问地址与运行方式。
func launcherInfo(addr string) (base, mode string, ok bool) {
	if addrPort(addr) == 0 {
		return "", "", false
	}
	base = "http://" + loopbackHostPort(addr) + "/"
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get(base + "api/launcher/ping")
	if err != nil {
		return "", "", false
	}
	defer resp.Body.Close()
	var v struct {
		App  string `json:"app"`
		Mode string `json:"mode"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&v) != nil {
		return "", "", false
	}
	return base, v.Mode, v.App == "minio-yu"
}
