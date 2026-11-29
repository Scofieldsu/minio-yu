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

package process

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// 测试二进制自身充当 minio 子进程，行为由 YU_TEST_CHILD 决定：
//
//	serve        监听 MINIO_CONSOLE_ADDRESS，把环境变量写到 YU_TEST_OUT，出现 YU_TEST_STOP 文件时正常退出
//	crash        立即以退出码 3 退出
//	crash-later  运行 200ms 后以退出码 3 退出
func TestMain(m *testing.M) {
	switch os.Getenv("YU_TEST_CHILD") {
	case "":
		os.Exit(m.Run())
	case "serve":
		ln, err := net.Listen("tcp", os.Getenv("MINIO_CONSOLE_ADDRESS"))
		if err != nil {
			os.Exit(4)
		}
		defer ln.Close()
		if out := os.Getenv("YU_TEST_OUT"); out != "" {
			os.WriteFile(out, []byte(strings.Join(os.Environ(), "\n")), 0o600)
		}
		stop := os.Getenv("YU_TEST_STOP")
		for {
			if _, err := os.Stat(stop); err == nil {
				os.Exit(0)
			}
			time.Sleep(20 * time.Millisecond)
		}
	case "crash":
		os.Exit(3)
	case "crash-later":
		time.Sleep(200 * time.Millisecond)
		os.Exit(3)
	}
}

type harness struct {
	dir  string
	stop string
	out  string
}

func newHarness(t *testing.T) *harness {
	dir := t.TempDir()
	return &harness{dir: dir, stop: filepath.Join(dir, "stop"), out: filepath.Join(dir, "env.txt")}
}

func (h *harness) options(t *testing.T, mode string, autoRestart bool) Options {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return Options{
		Command: func() (string, []string, error) { return exe, []string{"-test.run=^$"}, nil },
		WorkDir: h.dir,
		Env: func() ([]string, error) {
			return []string{"YU_TEST_CHILD=" + mode, "YU_TEST_OUT=" + h.out, "YU_TEST_STOP=" + h.stop}, nil
		},
		AutoRestart: func() bool { return autoRestart },
		AdminStop: func(context.Context) error {
			return os.WriteFile(h.stop, nil, 0o600)
		},
		MinBackoff:  10 * time.Millisecond,
		MaxBackoff:  50 * time.Millisecond,
		StopTimeout: 3 * time.Second,
	}
}

func waitState(t *testing.T, m *Manager, want State, timeout time.Duration) Status {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		st := m.Status()
		if st.State == want {
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("state = %s (last error %q), want %s", st.State, st.LastError, want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestStartRunningStop(t *testing.T) {
	h := newHarness(t)
	m := New(h.options(t, "serve", true))
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	st := waitState(t, m, StateRunning, 10*time.Second)
	if st.PID == 0 {
		t.Fatal("running status without pid")
	}
	addr := m.ConsoleAddr()
	host, _, err := net.SplitHostPort(addr)
	if err != nil || host != "127.0.0.1" {
		t.Fatalf("ConsoleAddr = %q", addr)
	}
	env, err := os.ReadFile(h.out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(env), "MINIO_CONSOLE_ADDRESS="+addr) {
		t.Fatalf("child env lacks console address %s", addr)
	}

	start := time.Now()
	if err := m.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("graceful stop took %s", time.Since(start))
	}
	if st := m.Status(); st.State != StateStopped || st.PID != 0 {
		t.Fatalf("after stop: %+v", st)
	}
	if m.ConsoleAddr() != "" {
		t.Fatal("ConsoleAddr should be empty when stopped")
	}
}

func TestConsoleAddrChangesPerStart(t *testing.T) {
	h := newHarness(t)
	m := New(h.options(t, "serve", true))
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	waitState(t, m, StateRunning, 10*time.Second)
	first := m.ConsoleAddr()
	os.Remove(h.stop)
	if err := m.Restart(context.Background()); err != nil {
		t.Fatal(err)
	}
	os.Remove(h.stop)
	waitState(t, m, StateRunning, 10*time.Second)
	if m.ConsoleAddr() == "" || m.ConsoleAddr() == first {
		// 随机端口理论上可能重复，但连续两次相同几乎不可能
		t.Fatalf("console addr not re-picked: %s -> %s", first, m.ConsoleAddr())
	}
	m.Stop(context.Background())
}

func TestCrashAutoRestartThenFail(t *testing.T) {
	h := newHarness(t)
	m := New(h.options(t, "crash", true))
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	st := waitState(t, m, StateFailed, 15*time.Second)
	if st.Restarts != maxRetries {
		t.Fatalf("restarts = %d, want %d", st.Restarts, maxRetries)
	}
	if st.LastError == "" {
		t.Fatal("failed state without last error")
	}
}

func TestCrashWithoutAutoRestart(t *testing.T) {
	h := newHarness(t)
	m := New(h.options(t, "crash", false))
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	st := waitState(t, m, StateFailed, 10*time.Second)
	if st.Restarts != 0 {
		t.Fatalf("restarts = %d, want 0", st.Restarts)
	}
}

func TestStableRunResetsBackoff(t *testing.T) {
	h := newHarness(t)
	opts := h.options(t, "crash-later", true)
	opts.StableAfter = 100 * time.Millisecond
	var crashes atomic.Int32
	opts.OnExit = func() { crashes.Add(1) }
	m := New(opts)
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(15 * time.Second)
	for crashes.Load() <= maxRetries+1 {
		if m.Status().State == StateFailed {
			t.Fatal("gave up although every run was stable")
		}
		if time.Now().After(deadline) {
			t.Fatalf("only %d crashes observed", crashes.Load())
		}
		time.Sleep(20 * time.Millisecond)
	}
	m.Stop(context.Background())
	if st := m.Status(); st.State != StateStopped {
		t.Fatalf("after stop: %+v", st)
	}
}

func TestStartMissingExecutable(t *testing.T) {
	m := New(Options{
		Command:     func() (string, []string, error) { return filepath.Join(t.TempDir(), "nope.exe"), nil, nil },
		Env:         func() ([]string, error) { return nil, nil },
		AutoRestart: func() bool { return true },
	})
	if err := m.Start(); err == nil {
		t.Fatal("Start() = nil, want error")
	}
	if st := m.Status(); st.State != StateFailed || st.LastError == "" {
		t.Fatalf("status = %+v", st)
	}
}
