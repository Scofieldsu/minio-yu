// Package webui 实现 launcher 的 Web 管理界面。
package webui

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/minio/minio/launcher/process"
)

//go:embed assets/*
var assetsFS embed.FS

// Config 配置读写接口（线程安全）。
type Config interface {
	Get(key string) string
	GetBool(key string) bool
	All() map[string]string
	Set(key, val string)
	Save() error
	Validate() []error
}

// ProcManager 进程管理接口。
type ProcManager interface {
	Status() process.Status
	Start() error
	Stop(ctx context.Context) error
	Restart(ctx context.Context) error
}

// LogSource 提供日志订阅。
type LogSource interface {
	Recent() []string
	Subscribe() (<-chan string, func())
}

// Server 是 Web 管理服务器。
type Server struct {
	cfg  Config
	proc ProcManager
	logs LogSource
	addr string
	srv  *http.Server
	sess *sessionStore
}

// New 创建 Server。
func New(addr string, cfg Config, proc ProcManager, logs LogSource) *Server {
	return &Server{cfg: cfg, proc: proc, logs: logs, addr: addr,
		sess: &sessionStore{tokens: make(map[string]time.Time)}}
}

// Start 启动 HTTP 服务（非阻塞）。
func (s *Server) Start() error {
	mux := http.NewServeMux()
	assets, _ := fs.Sub(assetsFS, "assets")
	mux.Handle("/", http.FileServer(http.FS(assets)))
	mux.HandleFunc("/api/auth/login", s.handleLogin)
	mux.Handle("/api/config", s.authRequired(http.HandlerFunc(s.handleConfig)))
	mux.Handle("/api/status", s.authRequired(http.HandlerFunc(s.handleStatus)))
	mux.Handle("/api/restart", s.authRequired(http.HandlerFunc(s.handleRestart)))
	mux.Handle("/api/logs", s.authRequired(http.HandlerFunc(s.handleLogs)))
	s.srv = &http.Server{Addr: s.addr, Handler: mux}
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	go func() {
		if err := s.srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("[webui] serve error: %v", err)
		}
	}()
	log.Printf("[launcher] Web 管理器: http://%s\n", s.addr)
	return nil
}

// Shutdown 关闭服务器。
func (s *Server) Shutdown(ctx context.Context) error {
	if s.srv != nil {
		return s.srv.Shutdown(ctx)
	}
	return nil
}

type sessionStore struct {
	mu     sync.Mutex
	tokens map[string]time.Time
}

func (st *sessionStore) create(dur time.Duration) string {
	st.mu.Lock()
	defer st.mu.Unlock()
	tok := randomToken()
	st.tokens[tok] = time.Now().Add(dur)
	return tok
}

func (st *sessionStore) check(tok string) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	exp, ok := st.tokens[tok]
	if !ok || time.Now().After(exp) {
		delete(st.tokens, tok)
		return false
	}
	return true
}

func randomToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
