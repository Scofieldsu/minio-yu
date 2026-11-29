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

package web

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/minio/minio/internal/yulauncher/config"
	"github.com/minio/minio/internal/yulauncher/service"
	"github.com/minio/minio/internal/yulauncher/setup"
)

const (
	recentLogLines = 500
	sseHeartbeat   = 25 * time.Second
)

func (s *Server) serveAPI(w http.ResponseWriter, r *http.Request) {
	route := strings.TrimPrefix(r.URL.Path, "/api/launcher")
	w.Header().Set("Cache-Control", "no-store")

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		if !sameOrigin(r) {
			writeError(w, http.StatusForbidden, "bad_origin", "拒绝跨站请求")
			return
		}
		if route != "/logout" && !isJSON(r) {
			writeError(w, http.StatusUnsupportedMediaType, "bad_content_type", "请求体须为 JSON")
			return
		}
	}

	switch route {
	case "/ping":
		s.handlePing(w, r)
		return
	case "/setup/defaults", "/setup":
		s.handleSetup(w, r, route)
		return
	case "/login":
		s.handleLauncherLogin(w, r)
		return
	case "/logout":
		http.SetCookie(w, s.clearCookie(r.TLS != nil))
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if !s.authed(r) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "请先以管理员身份登录")
		return
	}
	switch route {
	case "/status":
		if allow(w, r, http.MethodGet) {
			writeJSON(w, http.StatusOK, s.b.Status())
		}
	case "/start":
		if allow(w, r, http.MethodPost) {
			s.respondStatus(w, s.b.Start(), nil)
		}
	case "/stop":
		if allow(w, r, http.MethodPost) {
			s.respondStatus(w, s.b.Stop(r.Context()), nil)
		}
	case "/restart":
		if allow(w, r, http.MethodPost) {
			res, err := s.b.Restart(r.Context())
			s.respondStatus(w, err, map[string]any{"web_port": res.WebPort})
		}
	case "/autostart":
		s.handleAutostart(w, r)
	case "/quit":
		if allow(w, r, http.MethodPost) {
			if err := s.b.Quit(); err != nil {
				writeBackendError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		}
	case "/config":
		s.handleConfig(w, r)
	case "/logs":
		if allow(w, r, http.MethodGet) {
			s.handleLogs(w, r)
		}
	default:
		writeError(w, http.StatusNotFound, "not_found", "接口不存在")
	}
}

func allow(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method || (method == http.MethodGet && r.Method == http.MethodHead) {
		return true
	}
	w.Header().Set("Allow", method)
	writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "不支持的请求方法")
	return false
}

// sameOrigin 浏览器发出的写请求必须同源（Origin 主机等于 Host）。
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && strings.EqualFold(u.Host, r.Host)
}

func isJSON(r *http.Request) bool {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mt == "application/json"
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return false
	}
	return true
}

func (s *Server) respondStatus(w http.ResponseWriter, err error, extra map[string]any) {
	if err != nil {
		writeBackendError(w, err)
		return
	}
	out := map[string]any{"status": s.b.Status()}
	for k, v := range extra {
		out[k] = v
	}
	writeJSON(w, http.StatusOK, out)
}

func writeBackendError(w http.ResponseWriter, err error) {
	var we *Error
	var fe *config.FieldError
	switch {
	case errors.As(err, &we):
		writeError(w, we.Status, we.Code, we.Msg)
	case errors.As(err, &fe):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": fe.Msg, "code": "invalid", "field": config.FieldName(fe.Key),
		})
	case errors.Is(err, service.ErrElevationCancelled):
		writeError(w, http.StatusConflict, "elevation_cancelled", err.Error())
	case errors.Is(err, service.ErrNotInstalled):
		writeError(w, http.StatusConflict, "not_installed", err.Error())
	case errors.Is(err, service.ErrUnsupported):
		writeError(w, http.StatusBadRequest, "unsupported", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
	}
}

// handlePing 允许本机其他端口的页面跨源读取：初始化向导换端口后要轮询新地址。
func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, http.MethodGet) {
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		if u, err := url.Parse(origin); err == nil && isLoopbackHostHeader(u.Host) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"app":         "minio-yu",
		"initialized": s.b.Initialized(),
		"version":     s.b.Version(),
		"mode":        s.b.Mode(),
		"switching":   s.b.Switching(),
		"minio":       s.b.MinioState(),
	})
}

// handleSetup 初始化只在未初始化时、且只接受本机浏览器访问（同时校验 Host，防 DNS 重绑定）。
func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request, route string) {
	if s.b.Initialized() {
		writeError(w, http.StatusConflict, "initialized", "已完成初始化")
		return
	}
	if !isLoopbackIP(clientIP(r)) || !isLoopbackHostHeader(r.Host) {
		writeError(w, http.StatusForbidden, "forbidden", "初始化只能在本机浏览器中进行")
		return
	}
	if route == "/setup/defaults" {
		if allow(w, r, http.MethodGet) {
			writeJSON(w, http.StatusOK, s.b.SetupDefaults())
		}
		return
	}
	if !allow(w, r, http.MethodPost) {
		return
	}
	var req setup.Request
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.b.Setup(req)
	if err != nil {
		writeBackendError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func isLoopbackIP(ip string) bool {
	p := net.ParseIP(ip)
	return p != nil && p.IsLoopback()
}

func isLoopbackHostHeader(h string) bool {
	host, _, err := net.SplitHostPort(h)
	if err != nil {
		host = strings.Trim(h, "[]")
	}
	return config.IsLoopbackHost(host)
}

func (s *Server) handleLauncherLogin(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, http.MethodPost) {
		return
	}
	if !s.b.Initialized() {
		writeError(w, http.StatusServiceUnavailable, "not_initialized", "尚未完成初始化")
		return
	}
	client := clientIP(r)
	if !s.limiter.Allow(client) {
		writeError(w, http.StatusTooManyRequests, "too_many_attempts", "尝试次数过多，请 10 分钟后再试")
		return
	}
	var req loginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if !s.isRoot(req.AccessKey, req.SecretKey) {
		s.limiter.Fail(client)
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "账号或密码错误")
		return
	}
	s.limiter.Reset(client)
	http.SetCookie(w, s.sessionCookie(r.TLS != nil))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAutostart(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, http.MethodPut) {
		return
	}
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Enabled == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "缺少 enabled")
		return
	}
	res, err := s.b.SetAutostart(*req.Enabled)
	if err != nil {
		writeBackendError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		writeJSON(w, http.StatusOK, s.b.Config())
	case http.MethodPut:
		var req struct {
			Fields config.Fields `json:"fields"`
		}
		if !decodeJSON(w, r, &req) {
			return
		}
		if r.URL.Query().Get("dry_run") == "1" {
			raw, err := s.b.PreviewConfig(req.Fields)
			if err != nil {
				writeBackendError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"raw": raw})
			return
		}
		res, err := s.b.SaveConfig(req.Fields)
		if err != nil {
			writeBackendError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	default:
		allow(w, r, http.MethodPut)
	}
}

// handleLogs 用 SSE 推送 minio 日志：先推最近 500 行，之后实时推送。
func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "internal", "不支持流式响应")
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("X-Accel-Buffering", "no")

	src := s.b.Logs()
	ch, cancel := src.Subscribe()
	defer cancel()
	recent := src.Recent()
	if len(recent) > recentLogLines {
		recent = recent[len(recent)-recentLogLines:]
	}
	for _, line := range recent {
		writeEvent(w, line)
	}
	fl.Flush()

	tick := time.NewTicker(sseHeartbeat)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-s.closing:
			return
		case line, ok := <-ch:
			if !ok {
				return
			}
			writeEvent(w, line)
			fl.Flush()
		case <-tick.C:
			io.WriteString(w, ": ping\n\n")
			fl.Flush()
		}
	}
}

func writeEvent(w io.Writer, line string) {
	line = strings.NewReplacer("\r", "", "\n", " ").Replace(line)
	io.WriteString(w, "data: "+line+"\n\n")
}
