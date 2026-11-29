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

// Package web 是启动器的唯一网址：提供嵌入的控制台页面、/api/launcher/* 接口，
// 并把 /api/v1/*、/ws/* 反向代理给 minio 子进程的内部控制台。
package web

import (
	"context"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"net/http/httputil"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio/internal/yulauncher/config"
	"github.com/minio/minio/internal/yulauncher/setup"
	"github.com/minio/minio/pkg/yuconsoleassets"
)

// Backend 是 Web 入口依赖的启动器能力，由 yulauncher.App 实现。
type Backend interface {
	Initialized() bool
	Version() string
	Mode() string
	// Switching 报告是否正在切换为系统服务（开机自启）。
	Switching() bool
	// MinioState 是 minio 进程状态（与 Status.State 相同，但不查询系统服务）。
	MinioState() string
	// RootCredentials 返回 config.env 中的管理员账号；未初始化时为空。
	RootCredentials() (user, password string)
	// ConsoleAddr 返回 minio 内部控制台地址；minio 未处于运行中时为空。
	ConsoleAddr() string
	Status() Status
	Start() error
	Stop(ctx context.Context) error
	Restart(ctx context.Context) (RestartResult, error)
	SetAutostart(enabled bool) (AutostartResult, error)
	SetupDefaults() setup.Defaults
	Setup(req setup.Request) (setup.Result, error)
	Config() ConfigView
	PreviewConfig(f config.Fields) (string, error)
	SaveConfig(f config.Fields) (SaveResult, error)
	Logs() LogSource
	// Quit 退出桌面实例（稍后退出，先让响应写出）；其他运行方式返回错误。
	Quit() error
}

// LogSource 提供最近日志与实时订阅。
type LogSource interface {
	Recent() []string
	Subscribe() (<-chan string, func())
}

// Status 是服务管理页展示的状态。
type Status struct {
	State            string     `json:"state"`
	PID              int        `json:"pid"`
	StartedAt        *time.Time `json:"started_at,omitempty"`
	UptimeSec        int64      `json:"uptime_sec"`
	Restarts         int        `json:"restarts"`
	LastError        string     `json:"last_error"`
	Version          string     `json:"version"`
	Mode             string     `json:"mode"`
	WebURL           string     `json:"web_url"`
	S3URL            string     `json:"s3_url"`
	LANIP            string     `json:"lan_ip"`
	Autostart        bool       `json:"autostart"`
	ServiceInstalled bool       `json:"service_installed"`
	ServiceSupported bool       `json:"service_supported"`
	Switching        bool       `json:"switching"`
	SwitchError      string     `json:"switch_error"`
	Home             string     `json:"home"`
	User             string     `json:"user"`
}

// ConfigView 是配置页读取的内容。
type ConfigView struct {
	Fields config.Fields `json:"fields"`
	Raw    string        `json:"raw"`
	Home   string        `json:"home"`
}

// SaveResult 是保存配置的结果。
type SaveResult struct {
	RestartRequired bool     `json:"restart_required"`
	Changed         []string `json:"changed"`
}

// RestartResult 是重启的结果；WebPort 为重启后 Web 入口的端口（可能已换监听）。
type RestartResult struct {
	WebPort int `json:"web_port"`
}

// AutostartResult 是开关开机自启的结果；Switching 表示正在由系统服务接管，本实例即将退出。
type AutostartResult struct {
	Autostart bool `json:"autostart"`
	Switching bool `json:"switching"`
}

// Error 让 Backend 指定 HTTP 状态码与错误码。
type Error struct {
	Status int
	Code   string
	Msg    string
}

func (e *Error) Error() string { return e.Msg }

// SessionCookie 是启动器会话 Cookie 名。
const SessionCookie = "yu_launcher"

// Server 是 Web 入口。
type Server struct {
	b       Backend
	spa     http.Handler
	proxy   *httputil.ReverseProxy
	limiter *limiter
	now     func() time.Time
	closing chan struct{}

	mu        sync.Mutex
	srv       *http.Server
	ln        net.Listener
	closeOnce sync.Once
}

// New 创建 Web 入口；assets 是前端构建产物。
func New(b Backend, assets fs.FS) *Server {
	s := &Server{
		b:       b,
		spa:     yuconsoleassets.NewHandler(assets),
		limiter: newLimiter(),
		now:     time.Now,
		closing: make(chan struct{}),
	}
	s.proxy = s.newProxy()
	s.srv = &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	return s
}

// Handler 返回路由处理器。
func (s *Server) Handler() http.Handler { return http.HandlerFunc(s.serveHTTP) }

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case strings.HasPrefix(p, "/api/launcher/"):
		s.serveAPI(w, r)
	case p == "/api/v1/login":
		s.handleConsoleLogin(w, r)
	case p == "/api/v1/logout":
		s.handleConsoleLogout(w, r)
	case p == "/api" || strings.HasPrefix(p, "/api/") || p == "/ws" || strings.HasPrefix(p, "/ws/"):
		s.forward(w, r)
	default:
		s.spa.ServeHTTP(w, r)
	}
}

// Listen 在 addr 上监听；已有监听时先关闭旧的（同端口换主机也能成功），新地址失败则恢复旧地址。
func (s *Server) Listen(addr string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.ln
	oldAddr := ""
	if old != nil {
		oldAddr = old.Addr().String()
		old.Close()
		s.ln = nil
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if oldAddr != "" {
			if back, err2 := net.Listen("tcp", oldAddr); err2 == nil {
				s.serveLocked(back)
			}
		}
		return err
	}
	s.serveLocked(ln)
	return nil
}

func (s *Server) serveLocked(ln net.Listener) {
	s.ln = ln
	go s.srv.Serve(ln)
}

// Addr 返回实际监听地址；未监听时为空。
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln == nil {
		return ""
	}
	return s.ln.Addr().String()
}

// Port 返回实际监听端口；未监听时为 0。
func (s *Server) Port() int {
	_, p, err := net.SplitHostPort(s.Addr())
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(p)
	return n
}

// Shutdown 停止监听并等待请求结束；实时日志等长连接会被通知退出。
func (s *Server) Shutdown(ctx context.Context) error {
	s.closeOnce.Do(func() { close(s.closing) })
	if err := s.srv.Shutdown(ctx); err != nil {
		return s.srv.Close()
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, errCode, msg string) {
	writeJSON(w, code, map[string]string{"error": msg, "code": errCode})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
