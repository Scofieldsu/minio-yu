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
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const sessionTTL = 24 * time.Hour

// 会话不存服务端：Cookie = 到期时间 + HMAC，密钥由 root 账号密码派生。
// 启动器重启或切换到系统服务后仍有效；修改 root 密码后全部失效。
func sessionKey(user, pass string) []byte {
	sum := sha256.Sum256([]byte("yu-launcher-session\x00" + user + "\x00" + pass))
	return sum[:]
}

func signSession(key []byte, exp int64) string {
	ts := strconv.FormatInt(exp, 10)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(ts))
	return ts + "." + hex.EncodeToString(mac.Sum(nil))
}

func (s *Server) sessionCookie(secure bool) *http.Cookie {
	user, pass := s.b.RootCredentials()
	exp := s.now().Add(sessionTTL).Unix()
	return &http.Cookie{
		Name:     SessionCookie,
		Value:    signSession(sessionKey(user, pass), exp),
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	}
}

func (s *Server) clearCookie(secure bool) *http.Cookie {
	return &http.Cookie{
		Name: SessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode,
	}
}

func (s *Server) authed(r *http.Request) bool {
	if !s.b.Initialized() {
		return false
	}
	c, err := r.Cookie(SessionCookie)
	if err != nil {
		return false
	}
	ts, _, ok := strings.Cut(c.Value, ".")
	if !ok {
		return false
	}
	exp, err := strconv.ParseInt(ts, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	user, pass := s.b.RootCredentials()
	if user == "" || pass == "" {
		return false
	}
	return hmac.Equal([]byte(signSession(sessionKey(user, pass), exp)), []byte(c.Value))
}

func (s *Server) isRoot(user, pass string) bool {
	u, p := s.b.RootCredentials()
	if u == "" || p == "" {
		return false
	}
	userOK := subtle.ConstantTimeCompare([]byte(user), []byte(u))
	passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(p))
	return userOK&passOK == 1
}
