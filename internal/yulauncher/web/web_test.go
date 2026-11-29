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
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/minio/minio/internal/yulauncher/config"
	"github.com/minio/minio/internal/yulauncher/service"
	"github.com/minio/minio/internal/yulauncher/setup"
)

type fakeLogs struct {
	recent []string
	mu     sync.Mutex
	subs   []chan string
}

func (l *fakeLogs) Recent() []string { return l.recent }

func (l *fakeLogs) Subscribe() (<-chan string, func()) {
	ch := make(chan string, 8)
	l.mu.Lock()
	l.subs = append(l.subs, ch)
	l.mu.Unlock()
	return ch, func() {}
}

func (l *fakeLogs) push(line string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, ch := range l.subs {
		ch <- line
	}
}

type fakeBackend struct {
	mu          sync.Mutex
	initialized bool
	user, pass  string
	consoleAddr string
	logs        *fakeLogs

	setupReq     *setup.Request
	previewed    bool
	saved        bool
	saveErr      error
	autostartErr error
	started      bool
	quitErr      error
	quitCalls    int
}

func newFake() *fakeBackend {
	return &fakeBackend{initialized: true, user: "admin", pass: "secret123", logs: &fakeLogs{}}
}

func (f *fakeBackend) Initialized() bool  { f.mu.Lock(); defer f.mu.Unlock(); return f.initialized }
func (f *fakeBackend) Version() string    { return "test" }
func (f *fakeBackend) Mode() string       { return "desktop" }
func (f *fakeBackend) Switching() bool    { return false }
func (f *fakeBackend) MinioState() string { return "running" }
func (f *fakeBackend) RootCredentials() (string, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.user, f.pass
}
func (f *fakeBackend) ConsoleAddr() string { f.mu.Lock(); defer f.mu.Unlock(); return f.consoleAddr }
func (f *fakeBackend) Status() Status      { return Status{State: "running", Version: "test"} }
func (f *fakeBackend) Start() error        { f.started = true; return nil }
func (f *fakeBackend) Stop(context.Context) error {
	return nil
}

func (f *fakeBackend) Restart(context.Context) (RestartResult, error) {
	return RestartResult{WebPort: 9001}, nil
}

func (f *fakeBackend) SetAutostart(bool) (AutostartResult, error) {
	return AutostartResult{Autostart: true}, f.autostartErr
}

func (f *fakeBackend) SetupDefaults() setup.Defaults {
	return setup.Defaults{User: "admin", WebPort: 9001}
}
func (f *fakeBackend) Setup(req setup.Request) (setup.Result, error) {
	f.setupReq = &req
	return setup.Result{WebPort: req.WebPort}, nil
}
func (f *fakeBackend) Config() ConfigView { return ConfigView{Raw: "X=1\n"} }
func (f *fakeBackend) PreviewConfig(config.Fields) (string, error) {
	f.previewed = true
	return "X=2\n", nil
}

func (f *fakeBackend) SaveConfig(config.Fields) (SaveResult, error) {
	f.saved = true
	return SaveResult{RestartRequired: true}, f.saveErr
}
func (f *fakeBackend) Logs() LogSource { return f.logs }
func (f *fakeBackend) Quit() error     { f.quitCalls++; return f.quitErr }

var testAssets = fstest.MapFS{
	"index.html":    {Data: []byte("<html>spa</html>")},
	"assets/app.js": {Data: []byte("console.log(1)")},
}

func newTestServer(b *fakeBackend) *Server { return New(b, testAssets) }

type reqOpt func(*http.Request)

func from(addr string) reqOpt          { return func(r *http.Request) { r.RemoteAddr = addr } }
func host(h string) reqOpt             { return func(r *http.Request) { r.Host = h } }
func header(k, v string) reqOpt        { return func(r *http.Request) { r.Header.Set(k, v) } }
func withCookie(c *http.Cookie) reqOpt { return func(r *http.Request) { r.AddCookie(c) } }

func do(t *testing.T, s *Server, method, target string, body any, opts ...reqOpt) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, target, rd)
	req.RemoteAddr = "127.0.0.1:50000"
	req.Host = "127.0.0.1:9001"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, o := range opts {
		o(req)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func errCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var e struct {
		Code string `json:"code"`
	}
	json.Unmarshal(rec.Body.Bytes(), &e)
	return e.Code
}

func cookieNamed(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func login(t *testing.T, s *Server) *http.Cookie {
	t.Helper()
	rec := do(t, s, "POST", "/api/launcher/login", map[string]string{"accessKey": "admin", "secretKey": "secret123"})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("login = %d %s", rec.Code, rec.Body)
	}
	c := cookieNamed(rec, SessionCookie)
	if c == nil || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Fatalf("session cookie = %+v", c)
	}
	return c
}

// upstream 模拟 minio 控制台：登录时 accessKey 为 "bad" 返回 401，其余 204；其他路径回显请求信息。
func upstream(t *testing.T) (*httptest.Server, *http.Request) {
	t.Helper()
	var last http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		last = *r
		switch r.URL.Path {
		case "/api/v1/login":
			var req struct {
				AccessKey string `json:"accessKey"`
			}
			json.Unmarshal(body, &req)
			if req.AccessKey == "bad" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "token", Value: "abc", Path: "/"})
			w.WriteHeader(http.StatusNoContent)
		case "/api/v1/logout":
			w.WriteHeader(http.StatusOK)
		default:
			json.NewEncoder(w).Encode(map[string]string{
				"path":   r.URL.RequestURI(),
				"host":   r.Host,
				"xff":    r.Header.Get("X-Forwarded-For"),
				"xfhost": r.Header.Get("X-Forwarded-Host"),
			})
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &last
}

func TestSPAAndShareRedirect(t *testing.T) {
	s := newTestServer(newFake())
	if rec := do(t, s, "GET", "/", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "spa") {
		t.Fatalf("GET / = %d %q", rec.Code, rec.Body)
	}
	if rec := do(t, s, "GET", "/system/service", nil); !strings.Contains(rec.Body.String(), "spa") {
		t.Fatalf("SPA fallback = %q", rec.Body)
	}
	rec := do(t, s, "GET", "/assets/app.js", nil)
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset = %d %v", rec.Code, rec.Header())
	}
	rec = do(t, s, "GET", "/s/AbCdEf1234", nil)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/#/s/AbCdEf1234" {
		t.Fatalf("share redirect = %d %v", rec.Code, rec.Header())
	}
	if rec := do(t, s, "GET", "/s/bad.code", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("bad share code = %d", rec.Code)
	}
}

func TestNotInitialized(t *testing.T) {
	b := newFake()
	b.initialized = false
	s := newTestServer(b)
	for _, p := range []string{"/api/v1/yu/whoami", "/api/v1/login"} {
		rec := do(t, s, "POST", p, map[string]string{})
		if rec.Code != http.StatusServiceUnavailable || errCode(t, rec) != "not_initialized" {
			t.Fatalf("%s = %d %s", p, rec.Code, rec.Body)
		}
	}
	var ping struct {
		App         string `json:"app"`
		Initialized bool   `json:"initialized"`
	}
	rec := do(t, s, "GET", "/api/launcher/ping", nil)
	json.Unmarshal(rec.Body.Bytes(), &ping)
	if ping.App != "minio-yu" || ping.Initialized {
		t.Fatalf("ping = %s", rec.Body)
	}

	rec = do(t, s, "GET", "/api/launcher/ping", nil, header("Origin", "http://127.0.0.1:9002"))
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:9002" {
		t.Fatalf("loopback origin should be allowed, got %q", got)
	}
	rec = do(t, s, "GET", "/api/launcher/ping", nil, header("Origin", "http://evil.example"))
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("foreign origin must not be allowed, got %q", got)
	}
}

func TestSetupGuards(t *testing.T) {
	b := newFake()
	b.initialized = false
	s := newTestServer(b)
	req := setup.Request{User: "admin", Password: "secret123", WebPort: 9001, S3Port: 9000}

	if rec := do(t, s, "GET", "/api/launcher/setup/defaults", nil, from("192.168.1.9:5555")); rec.Code != http.StatusForbidden {
		t.Fatalf("remote defaults = %d", rec.Code)
	}
	if rec := do(t, s, "GET", "/api/launcher/setup/defaults", nil, host("evil.example:9001")); rec.Code != http.StatusForbidden {
		t.Fatalf("rebinding host = %d", rec.Code)
	}
	if rec := do(t, s, "GET", "/api/launcher/setup/defaults", nil, host("localhost:9001")); rec.Code != 200 {
		t.Fatalf("defaults = %d %s", rec.Code, rec.Body)
	}
	if rec := do(t, s, "POST", "/api/launcher/setup", req, header("Content-Type", "text/plain")); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain setup = %d", rec.Code)
	}
	if rec := do(t, s, "POST", "/api/launcher/setup", req, header("Origin", "http://evil.example")); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin setup = %d", rec.Code)
	}
	rec := do(t, s, "POST", "/api/launcher/setup", req, header("Origin", "http://127.0.0.1:9001"))
	if rec.Code != 200 || b.setupReq == nil || b.setupReq.Password != "secret123" {
		t.Fatalf("setup = %d %s", rec.Code, rec.Body)
	}

	b.initialized = true
	if rec := do(t, s, "POST", "/api/launcher/setup", req); rec.Code != http.StatusConflict {
		t.Fatalf("setup after init = %d", rec.Code)
	}
}

func TestProxyMinioDown(t *testing.T) {
	s := newTestServer(newFake())
	rec := do(t, s, "GET", "/api/v1/yu/whoami", nil)
	if rec.Code != http.StatusServiceUnavailable || errCode(t, rec) != "minio_down" {
		t.Fatalf("minio down = %d %s", rec.Code, rec.Body)
	}
}

func TestProxyForwardsAndRewritesHeaders(t *testing.T) {
	up, _ := upstream(t)
	b := newFake()
	b.consoleAddr = strings.TrimPrefix(up.URL, "http://")
	s := newTestServer(b)

	rec := do(t, s, "GET", "/api/v1/yu/storage/b1/objects?prefix=a%2Fb", nil,
		from("192.168.1.20:1234"), host("nas.local:9001"), header("X-Forwarded-For", "1.2.3.4"))
	if rec.Code != 200 {
		t.Fatalf("proxy = %d %s", rec.Code, rec.Body)
	}
	var got map[string]string
	json.Unmarshal(rec.Body.Bytes(), &got)
	if got["path"] != "/api/v1/yu/storage/b1/objects?prefix=a%2Fb" {
		t.Errorf("path = %q", got["path"])
	}
	if got["xff"] != "192.168.1.20" {
		t.Errorf("X-Forwarded-For = %q (client value must be dropped)", got["xff"])
	}
	if got["host"] != "nas.local:9001" || got["xfhost"] != "nas.local:9001" {
		t.Errorf("host = %q, X-Forwarded-Host = %q", got["host"], got["xfhost"])
	}
}

func TestProxyStreamsLargeBody(t *testing.T) {
	var n int64
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(204)
	}))
	defer up.Close()
	b := newFake()
	b.consoleAddr = strings.TrimPrefix(up.URL, "http://")
	s := newTestServer(b)
	req := httptest.NewRequest("PUT", "/api/v1/yu/storage/b1/upload?path=x", bytes.NewReader(make([]byte, 3<<20)))
	req.RemoteAddr = "127.0.0.1:1"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 204 || n != 3<<20 {
		t.Fatalf("upload = %d, upstream got %d bytes", rec.Code, n)
	}
}

func TestLoginIntercept(t *testing.T) {
	up, last := upstream(t)
	b := newFake()
	b.consoleAddr = strings.TrimPrefix(up.URL, "http://")
	s := newTestServer(b)

	rec := do(t, s, "POST", "/api/v1/login", map[string]string{"accessKey": "admin", "secretKey": "secret123"})
	if rec.Code != 204 || cookieNamed(rec, "token") == nil || cookieNamed(rec, SessionCookie) == nil {
		t.Fatalf("root login = %d cookies %v", rec.Code, rec.Result().Cookies())
	}
	if last.ContentLength <= 0 {
		t.Fatalf("upstream did not get the login body")
	}

	rec = do(t, s, "POST", "/api/v1/login", map[string]string{"accessKey": "alice", "secretKey": "alicepass"})
	if rec.Code != 204 || cookieNamed(rec, "token") == nil || cookieNamed(rec, SessionCookie) != nil {
		t.Fatalf("user login = %d cookies %v", rec.Code, rec.Result().Cookies())
	}

	b.user = "bad"
	rec = do(t, s, "POST", "/api/v1/login", map[string]string{"accessKey": "bad", "secretKey": "secret123"})
	if rec.Code != 401 || cookieNamed(rec, SessionCookie) != nil {
		t.Fatalf("failed upstream login = %d cookies %v", rec.Code, rec.Result().Cookies())
	}
}

func TestProxyLoginRateLimited(t *testing.T) {
	up, _ := upstream(t)
	b := newFake()
	b.consoleAddr = strings.TrimPrefix(up.URL, "http://")
	s := newTestServer(b)
	for i := 0; i < maxLoginFails; i++ {
		do(t, s, "POST", "/api/v1/login", map[string]string{"accessKey": "bad", "secretKey": "x"}, from("10.0.0.5:1"))
	}
	rec := do(t, s, "POST", "/api/v1/login", map[string]string{"accessKey": "admin", "secretKey": "secret123"}, from("10.0.0.5:1"))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("after %d failures = %d", maxLoginFails, rec.Code)
	}
	if rec := do(t, s, "POST", "/api/v1/login", map[string]string{"accessKey": "admin", "secretKey": "secret123"}, from("10.0.0.6:1")); rec.Code != 204 {
		t.Fatalf("other client = %d", rec.Code)
	}
}

func TestLogoutClearsSession(t *testing.T) {
	b := newFake()
	s := newTestServer(b)
	rec := do(t, s, "POST", "/api/v1/logout", map[string]string{})
	c := cookieNamed(rec, SessionCookie)
	if rec.Code != 200 || c == nil || c.MaxAge >= 0 {
		t.Fatalf("logout (minio down) = %d cookie %+v", rec.Code, c)
	}

	up, _ := upstream(t)
	b.consoleAddr = strings.TrimPrefix(up.URL, "http://")
	rec = do(t, s, "POST", "/api/v1/logout", map[string]string{})
	if c := cookieNamed(rec, SessionCookie); rec.Code != 200 || c == nil || c.MaxAge >= 0 {
		t.Fatalf("logout (proxied) = %d cookie %+v", rec.Code, c)
	}
}

func TestSessionValidation(t *testing.T) {
	b := newFake()
	s := newTestServer(b)
	if rec := do(t, s, "GET", "/api/launcher/status", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status without session = %d", rec.Code)
	}
	c := login(t, s)
	if rec := do(t, s, "GET", "/api/launcher/status", nil, withCookie(c)); rec.Code != 200 {
		t.Fatalf("status = %d %s", rec.Code, rec.Body)
	}
	tampered := *c
	tampered.Value = strings.Replace(c.Value, ".", "9.", 1)
	if rec := do(t, s, "GET", "/api/launcher/status", nil, withCookie(&tampered)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("tampered = %d", rec.Code)
	}
	s.now = func() time.Time { return time.Now().Add(sessionTTL + time.Minute) }
	if rec := do(t, s, "GET", "/api/launcher/status", nil, withCookie(c)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired = %d", rec.Code)
	}
	s.now = time.Now
	b.pass = "changed-password"
	if rec := do(t, s, "GET", "/api/launcher/status", nil, withCookie(c)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("after password change = %d", rec.Code)
	}
}

func TestLauncherLoginRateLimited(t *testing.T) {
	s := newTestServer(newFake())
	for i := 0; i < maxLoginFails; i++ {
		rec := do(t, s, "POST", "/api/launcher/login", map[string]string{"accessKey": "admin", "secretKey": "wrong"}, from("10.0.0.7:1"))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("wrong password = %d", rec.Code)
		}
	}
	rec := do(t, s, "POST", "/api/launcher/login", map[string]string{"accessKey": "admin", "secretKey": "secret123"}, from("10.0.0.7:1"))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("blocked client = %d", rec.Code)
	}
	if rec := do(t, s, "POST", "/api/launcher/login", map[string]string{"accessKey": "admin", "secretKey": "secret123"}); rec.Code != 204 {
		t.Fatalf("other client = %d", rec.Code)
	}
}

func TestMutationsRequireSameOrigin(t *testing.T) {
	b := newFake()
	s := newTestServer(b)
	c := login(t, s)
	if rec := do(t, s, "POST", "/api/launcher/start", map[string]string{}, withCookie(c), header("Origin", "http://evil.example")); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin start = %d", rec.Code)
	}
	if rec := do(t, s, "POST", "/api/launcher/start", nil, withCookie(c)); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("start without JSON = %d", rec.Code)
	}
	if rec := do(t, s, "POST", "/api/launcher/start", map[string]string{}, withCookie(c)); rec.Code != 200 || !b.started {
		t.Fatalf("start = %d %s", rec.Code, rec.Body)
	}
}

func TestConfigEndpoints(t *testing.T) {
	b := newFake()
	s := newTestServer(b)
	c := login(t, s)
	body := map[string]any{"fields": config.Fields{WebPort: 9001, S3Port: 9000}}

	rec := do(t, s, "PUT", "/api/launcher/config?dry_run=1", body, withCookie(c))
	if rec.Code != 200 || !b.previewed || b.saved || !strings.Contains(rec.Body.String(), "X=2") {
		t.Fatalf("dry run = %d %s (saved=%v)", rec.Code, rec.Body, b.saved)
	}
	rec = do(t, s, "PUT", "/api/launcher/config", body, withCookie(c))
	if rec.Code != 200 || !b.saved || !strings.Contains(rec.Body.String(), `"restart_required":true`) {
		t.Fatalf("save = %d %s", rec.Code, rec.Body)
	}

	b.saveErr = &config.FieldError{Key: config.KeyAPIAddress, Msg: "端口被占用"}
	rec = do(t, s, "PUT", "/api/launcher/config", body, withCookie(c))
	var e struct{ Error, Field string }
	json.Unmarshal(rec.Body.Bytes(), &e)
	if rec.Code != 400 || e.Field != "s3_port" || e.Error != "端口被占用" {
		t.Fatalf("field error = %d %s", rec.Code, rec.Body)
	}
}

func TestAutostartElevationCancelled(t *testing.T) {
	b := newFake()
	b.autostartErr = service.ErrElevationCancelled
	s := newTestServer(b)
	c := login(t, s)
	rec := do(t, s, "PUT", "/api/launcher/autostart", map[string]bool{"enabled": true}, withCookie(c))
	if rec.Code != http.StatusConflict || errCode(t, rec) != "elevation_cancelled" {
		t.Fatalf("autostart = %d %s", rec.Code, rec.Body)
	}
}

func TestQuit(t *testing.T) {
	b := newFake()
	s := newTestServer(b)
	if rec := do(t, s, "POST", "/api/launcher/quit", map[string]any{}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("quit without session = %d", rec.Code)
	}
	c := login(t, s)
	if rec := do(t, s, "POST", "/api/launcher/quit", nil, withCookie(c)); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("quit without JSON = %d", rec.Code)
	}
	if rec := do(t, s, "GET", "/api/launcher/quit", nil, withCookie(c)); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET quit = %d", rec.Code)
	}
	if b.quitCalls != 0 {
		t.Fatalf("rejected requests must not quit, calls = %d", b.quitCalls)
	}

	b.quitErr = &Error{Status: http.StatusConflict, Code: "not_desktop", Msg: "x"}
	rec := do(t, s, "POST", "/api/launcher/quit", map[string]any{}, withCookie(c))
	if rec.Code != http.StatusConflict || errCode(t, rec) != "not_desktop" {
		t.Fatalf("quit outside desktop mode = %d %s", rec.Code, rec.Body)
	}

	b.quitErr = nil
	rec = do(t, s, "POST", "/api/launcher/quit", map[string]any{}, withCookie(c))
	if rec.Code != http.StatusOK || b.quitCalls != 2 {
		t.Fatalf("quit = %d %s, calls = %d", rec.Code, rec.Body, b.quitCalls)
	}
}

func TestLogsSSE(t *testing.T) {
	b := newFake()
	b.logs.recent = []string{"line a", "line b"}
	s := newTestServer(b)
	c := login(t, s)
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()

	req, _ := http.NewRequest("GET", srv.URL+"/api/launcher/logs", nil)
	req.AddCookie(c)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := http.DefaultClient.Do(req.WithContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("content type = %q", ct)
	}
	sc := bufio.NewScanner(resp.Body)
	next := func() string {
		for sc.Scan() {
			if line := sc.Text(); strings.HasPrefix(line, "data: ") {
				return strings.TrimPrefix(line, "data: ")
			}
		}
		t.Fatalf("stream ended: %v", sc.Err())
		return ""
	}
	if a, b2 := next(), next(); a != "line a" || b2 != "line b" {
		t.Fatalf("recent = %q %q", a, b2)
	}
	for deadline := time.Now().Add(2 * time.Second); ; {
		b.logs.mu.Lock()
		n := len(b.logs.subs)
		b.logs.mu.Unlock()
		if n > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	b.logs.push("line c")
	if got := next(); got != "line c" {
		t.Fatalf("live = %q", got)
	}
}

func TestListenRebind(t *testing.T) {
	s := newTestServer(newFake())
	if err := s.Listen("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	defer s.Shutdown(context.Background())
	first := s.Addr()
	if err := s.Listen("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	second := s.Addr()
	if first == second {
		t.Fatalf("address not changed: %s", first)
	}
	resp, err := http.Get("http://" + second + "/api/launcher/ping")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if _, err := http.Get("http://" + first + "/api/launcher/ping"); err == nil {
		t.Fatalf("old listener %s still accepting", first)
	}
	u, _ := url.Parse("http://" + second)
	if s.Port() == 0 || u.Port() == "" {
		t.Fatalf("Port() = %d", s.Port())
	}
}
