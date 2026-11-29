package webui

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func (s *Server) authRequired(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session")
		if err != nil || !s.sess.check(c.Value) {
			writeError(w, http.StatusUnauthorized, "未授权，请先登录")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	// 常量时间比较，防止时序攻击
	expectUser := s.cfg.Get("MINIO_ROOT_USER")
	expectPass := s.cfg.Get("MINIO_ROOT_PASSWORD")
	userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(expectUser)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(req.Password), []byte(expectPass)) == 1
	if !userOK || !passOK {
		writeError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	tok := s.sess.create(24 * time.Hour)
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    tok,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   86400,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.proc.Status())
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.cfg.All())
	case http.MethodPut:
		var updates map[string]string
		if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式错误")
			return
		}
		for k, v := range updates {
			s.cfg.Set(k, v)
		}
		if errs := s.cfg.Validate(); len(errs) > 0 {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("配置验证失败: %v", errs[0]))
			return
		}
		if err := s.cfg.Save(); err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("保存失败: %v", err))
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET/PUT")
	}
}

func (s *Server) handleRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if err := s.proc.Restart(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("重启失败: %v", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, _ := w.(http.Flusher)
	ch, unsub := s.logs.Subscribe()
	defer unsub()
	recent := s.logs.Recent()
	for _, line := range recent {
		fmt.Fprintf(w, "data: %s\n\n", line)
		flusher.Flush()
	}
	for {
		select {
		case line := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", line)
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}
