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
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

type ctxKey int

const (
	targetKey       ctxKey = iota // 内部控制台地址
	loginClientKey                // 登录请求的客户端 IP（用于限流）
	issueSessionKey               // 登录成功后需要下发启动器会话；值为是否 HTTPS
)

func (s *Server) newProxy() *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		// Rewrite 模式下入站的 X-Forwarded-* 已被丢弃，客户端无法伪造来源 IP；
		// minio 侧只在对端是回环地址时信任这些头。保留原始 Host，WebSocket 的 Origin 校验与分享链接都依赖它。
		Rewrite: func(pr *httputil.ProxyRequest) {
			addr, _ := pr.In.Context().Value(targetKey).(string)
			pr.SetURL(&url.URL{Scheme: "http", Host: addr})
			pr.SetXForwarded()
			pr.Out.Host = pr.In.Host
		},
		ModifyResponse: s.modifyResponse,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() != nil {
				return // 客户端已断开
			}
			writeError(w, http.StatusServiceUnavailable, "minio_down", "服务暂不可用，请稍后再试")
		},
		ErrorLog: log.New(io.Discard, "", 0),
	}
}

func (s *Server) forward(w http.ResponseWriter, r *http.Request) {
	if !s.b.Initialized() {
		writeError(w, http.StatusServiceUnavailable, "not_initialized", "尚未完成初始化")
		return
	}
	addr := s.b.ConsoleAddr()
	if addr == "" {
		writeError(w, http.StatusServiceUnavailable, "minio_down", "服务未运行")
		return
	}
	s.proxy.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), targetKey, addr)))
}

type loginRequest struct {
	AccessKey string `json:"accessKey"`
	SecretKey string `json:"secretKey"`
}

// handleConsoleLogin 转发控制台登录；凭证是 root 且登录成功时额外下发启动器会话。
func (s *Server) handleConsoleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.forward(w, r)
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
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "请求无效")
		return
	}
	var req loginRequest
	json.Unmarshal(body, &req)

	ctx := context.WithValue(r.Context(), loginClientKey, client)
	if s.isRoot(req.AccessKey, req.SecretKey) {
		ctx = context.WithValue(ctx, issueSessionKey, r.TLS != nil)
	}
	r2 := r.WithContext(ctx)
	r2.Body = io.NopCloser(bytes.NewReader(body))
	r2.ContentLength = int64(len(body))
	s.forward(w, r2)
}

func (s *Server) modifyResponse(resp *http.Response) error {
	ctx := resp.Request.Context()
	client, isLogin := ctx.Value(loginClientKey).(string)
	if !isLogin {
		return nil
	}
	switch {
	case resp.StatusCode/100 == 2:
		s.limiter.Reset(client)
		if secure, ok := ctx.Value(issueSessionKey).(bool); ok {
			resp.Header.Add("Set-Cookie", s.sessionCookie(secure).String())
		}
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		s.limiter.Fail(client)
	}
	return nil
}

// handleConsoleLogout 总是清掉启动器会话；minio 运行时再转发给控制台。
func (s *Server) handleConsoleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, s.clearCookie(r.TLS != nil))
	if s.b.Initialized() && s.b.ConsoleAddr() != "" {
		s.forward(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}
