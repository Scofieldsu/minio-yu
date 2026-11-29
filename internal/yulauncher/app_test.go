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
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/minio/minio/internal/yulauncher/config"
	"github.com/minio/minio/internal/yulauncher/setup"
	"github.com/minio/minio/internal/yulauncher/web"
)

// 测试二进制自身充当 minio 子进程（YU_TEST_CHILD=serve）：监听 MINIO_CONSOLE_ADDRESS，
// 把环境变量写到 YU_TEST_OUT，出现 YU_TEST_STOP 文件时退出。
func TestMain(m *testing.M) {
	if os.Getenv("YU_TEST_CHILD") != "serve" {
		os.Exit(m.Run())
	}
	ln, err := net.Listen("tcp", os.Getenv("MINIO_CONSOLE_ADDRESS"))
	if err != nil {
		os.Exit(4)
	}
	defer ln.Close()
	os.WriteFile(os.Getenv("YU_TEST_OUT"), []byte(strings.Join(os.Environ(), "\n")), 0o600)
	for {
		if _, err := os.Stat(os.Getenv("YU_TEST_STOP")); err == nil {
			os.Exit(0)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

type testApp struct {
	*App
	stop, out string
	mu        sync.Mutex
	opened    []string
}

func newTestApp(t *testing.T, home string) *testApp {
	t.Helper()
	ta := &testApp{stop: filepath.Join(home, "stop"), out: filepath.Join(home, "child-env")}
	t.Setenv("YU_TEST_CHILD", "serve")
	t.Setenv("YU_TEST_STOP", ta.stop)
	t.Setenv("YU_TEST_OUT", ta.out)
	a, err := NewApp(home, ModeForeground, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.assets = fstest.MapFS{"index.html": {Data: []byte("<html>yu</html>")}}
	a.setupListen = []string{"127.0.0.1:0"}
	a.openURL = func(u string) {
		ta.mu.Lock()
		ta.opened = append(ta.opened, u)
		ta.mu.Unlock()
	}
	a.childCommand = func() (string, []string, error) { return os.Args[0], nil, nil }
	a.healthURL = func() string { return "" }
	a.adminStop = func(context.Context) error { return os.WriteFile(ta.stop, nil, 0o600) }
	ta.App = a
	return ta
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	if !waitFor(10*time.Second, cond) {
		t.Fatalf("timed out waiting for %s", what)
	}
}

func getJSON(t *testing.T, url string, v any) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatal(err)
	}
}

func TestSetupFlow(t *testing.T) {
	home := t.TempDir()
	a := newTestApp(t, home)
	if err := a.Launch(); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown()

	if len(a.opened) != 1 || !strings.HasSuffix(a.opened[0], "/#/setup") {
		t.Fatalf("setup mode should open the wizard, opened %v", a.opened)
	}
	var ping struct {
		App         string `json:"app"`
		Initialized bool   `json:"initialized"`
	}
	getJSON(t, a.localURL()+"api/launcher/ping", &ping)
	if ping.App != "minio-yu" || ping.Initialized {
		t.Fatalf("ping before setup: %+v", ping)
	}

	webPort, s3Port := freePort(t), freePort(t)
	res, err := a.Setup(setup.Request{User: "admin", Password: "secret123", Volumes: "./data", WebPort: webPort, S3Port: s3Port})
	if err != nil {
		t.Fatal(err)
	}
	if res.WebPort != webPort || res.Switching {
		t.Fatalf("setup result: %+v", res)
	}
	eventually(t, "minio running", func() bool { return a.Status().State == "running" })
	eventually(t, "web rebind", func() bool { return a.web.Port() == webPort })

	st := a.Status()
	if want := "http://127.0.0.1:" + itoa(webPort); st.WebURL != want {
		t.Fatalf("web url %q, want %q", st.WebURL, want)
	}
	env, _ := os.ReadFile(a.out)
	for _, kv := range []string{"MINIO_ROOT_USER=admin", "MINIO_BROWSER_REDIRECT_URL=http://127.0.0.1:" + itoa(webPort)} {
		if !strings.Contains(string(env), kv) {
			t.Fatalf("child env lacks %s", kv)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "data")); err != nil {
		t.Fatalf("data dir not created: %v", err)
	}

	var e *web.Error
	if _, err := a.Setup(setup.Request{}); !errors.As(err, &e) || e.Code != "initialized" {
		t.Fatalf("second setup: %v", err)
	}

	f := a.Config().Fields
	f.TrashDays = 30
	sr, err := a.SaveConfig(f)
	if err != nil || !sr.RestartRequired || !slices.Contains(sr.Changed, "trash_retention_days") {
		t.Fatalf("save trash days: %+v %v", sr, err)
	}
	f.OpenBrowser = !f.OpenBrowser
	if sr, err := a.SaveConfig(f); err != nil || sr.RestartRequired {
		t.Fatalf("save open browser: %+v %v", sr, err)
	}

	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	f.S3Port = busy.Addr().(*net.TCPAddr).Port
	var fe *config.FieldError
	if _, err := a.SaveConfig(f); !errors.As(err, &fe) || fe.Key != config.KeyAPIAddress {
		t.Fatalf("busy s3 port: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := a.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(a.stop); err != nil {
		t.Fatal("stop did not go through the admin API")
	}
}

func TestLaunchDetectsRunningInstance(t *testing.T) {
	home := t.TempDir()
	webPort := freePort(t)
	err := config.Create(filepath.Join(home, "config.env"), config.Initial{
		User: "admin", Password: "secret123", Volumes: "./data",
		WebAddress: "127.0.0.1:" + itoa(webPort), APIAddress: "127.0.0.1:" + itoa(freePort(t)),
	})
	if err != nil {
		t.Fatal(err)
	}
	first := newTestApp(t, home)
	first.childCommand = func() (string, []string, error) { return "", nil, errors.New("no minio in this test") }
	if err := first.Launch(); err != nil {
		t.Fatal(err)
	}
	defer first.Shutdown()

	second := newTestApp(t, home)
	var ar *AlreadyRunningError
	if err := second.Launch(); !errors.As(err, &ar) || ar.URL != "http://127.0.0.1:"+itoa(webPort)+"/" {
		t.Fatalf("second launch: %v", err)
	}
}

func TestSwitchResult(t *testing.T) {
	home := t.TempDir()
	if _, ok := readSwitchResult(home); ok {
		t.Fatal("no result expected")
	}
	writeSwitchResult(home, nil)
	if res, ok := readSwitchResult(home); !ok || !res.OK {
		t.Fatalf("success result: %+v %v", res, ok)
	}
	writeSwitchResult(home, errors.New("boom"))
	if res, ok := readSwitchResult(home); !ok || res.OK || res.Error != "boom" {
		t.Fatalf("failure result: %+v %v", res, ok)
	}
}

func TestDisplayURL(t *testing.T) {
	cases := []struct{ addr, lan, want string }{
		{"0.0.0.0:9001", "192.168.1.5", "http://192.168.1.5:9001"},
		{":9001", "", "http://127.0.0.1:9001"},
		{"127.0.0.1:9001", "192.168.1.5", "http://127.0.0.1:9001"},
		{"localhost:9001", "192.168.1.5", "http://127.0.0.1:9001"},
		{"10.0.0.2:9001", "192.168.1.5", "http://10.0.0.2:9001"},
		{"[::]:9000", "192.168.1.5", "http://192.168.1.5:9000"},
		{"bad", "", ""},
	}
	for _, c := range cases {
		if got := displayURL(c.addr, c.lan); got != c.want {
			t.Errorf("displayURL(%q, %q) = %q, want %q", c.addr, c.lan, got, c.want)
		}
	}
	if got := loopbackHostPort("0.0.0.0:9000"); got != "127.0.0.1:9000" {
		t.Errorf("loopbackHostPort = %q", got)
	}
}

func TestIsLauncherCommand(t *testing.T) {
	for _, args := range [][]string{{"minio-yu"}, {"minio-yu", "run"}, {"minio-yu", "service", "status"}, {"minio-yu", "setup"}, {"minio-yu", "passwd"}, {"minio-yu", "--help"}} {
		if !IsLauncherCommand(args) {
			t.Errorf("%v should be handled by the launcher", args)
		}
	}
	for _, args := range [][]string{{"minio-yu", "server", "./data"}, {"minio-yu", "--version"}, {"minio-yu", "admin"}} {
		if IsLauncherCommand(args) {
			t.Errorf("%v should go to minio", args)
		}
	}
}

func TestResolveHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(setup.KeyHome, filepath.Join(dir, "env"))
	if h, _ := ResolveHome(filepath.Join(dir, "flag")); h != filepath.Join(dir, "flag") {
		t.Errorf("flag should win, got %s", h)
	}
	if h, _ := ResolveHome(""); h != filepath.Join(dir, "env") {
		t.Errorf("YU_HOME should be used, got %s", h)
	}
	t.Setenv(setup.KeyHome, "")
	exe, _ := executable()
	if h, _ := ResolveHome(""); h != filepath.Dir(exe) {
		t.Errorf("default should be the exe dir, got %s", h)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
