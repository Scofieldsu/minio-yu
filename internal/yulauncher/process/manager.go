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

// Package process 管理 minio 子进程：启动、优雅停止、重启、崩溃自动拉起。
package process

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"
)

// State 是子进程状态。
type State string

const (
	StateStopped  State = "stopped"
	StateStarting State = "starting" // 进程已启动，健康检查未通过
	StateRunning  State = "running"
	StateStopping State = "stopping"
	StateFailed   State = "failed" // 崩溃且不再自动重启，或无法启动
)

// maxRetries 是连续崩溃后自动重启的次数上限。
const maxRetries = 5

// Options 配置 Manager。函数型字段在每次启动时调用，保证读取到最新配置。
type Options struct {
	// Command 返回子进程可执行文件与参数。
	Command func() (path string, args []string, err error)
	WorkDir string
	Output  io.Writer
	// Env 返回子进程额外的环境变量；MINIO_CONSOLE_ADDRESS 由 Manager 追加。
	Env func() ([]string, error)
	// HealthURL 例如 http://127.0.0.1:9000/minio/health/live；为空时只检查控制台端口。
	HealthURL   func() string
	AutoRestart func() bool
	// AdminStop 请求子进程自行退出（minio 的 admin 接口）。
	AdminStop func(ctx context.Context) error
	// OnExit 在每次子进程退出后调用（测试与托盘刷新用），可为 nil。
	OnExit func()

	StopTimeout time.Duration // 等待优雅退出的时间，默认 10 秒
	StableAfter time.Duration // 运行超过该时长后崩溃，退避重新计数，默认 1 分钟
	MinBackoff  time.Duration // 默认 1 秒
	MaxBackoff  time.Duration // 默认 30 秒
}

// Status 是对外暴露的运行状态快照。
type Status struct {
	State     State     `json:"state"`
	PID       int       `json:"pid,omitempty"`
	StartedAt time.Time `json:"started_at,omitzero"`
	Restarts  int       `json:"restarts"`
	LastError string    `json:"last_error,omitempty"`
}

// Manager 管理单个 minio 子进程。
type Manager struct {
	opts Options

	mu          sync.Mutex
	cmd         *exec.Cmd
	done        chan struct{} // 当前进程退出时关闭
	want        bool          // 期望运行（用于区分崩溃和主动停止）
	state       State
	startedAt   time.Time
	lastErr     string
	consoleAddr string
	retries     int
	restarts    int
}

// New 创建 Manager。
func New(opts Options) *Manager {
	if opts.Output == nil {
		opts.Output = io.Discard
	}
	if opts.StopTimeout <= 0 {
		opts.StopTimeout = 10 * time.Second
	}
	if opts.StableAfter <= 0 {
		opts.StableAfter = time.Minute
	}
	if opts.MinBackoff <= 0 {
		opts.MinBackoff = time.Second
	}
	if opts.MaxBackoff <= 0 {
		opts.MaxBackoff = 30 * time.Second
	}
	if opts.AutoRestart == nil {
		opts.AutoRestart = func() bool { return false }
	}
	return &Manager{opts: opts, state: StateStopped}
}

func (m *Manager) logf(format string, args ...any) {
	fmt.Fprintf(m.opts.Output, "[launcher] "+format+"\n", args...)
}

// Start 启动 minio。已在运行时直接返回 nil。
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.want = true
	m.retries = 0
	return m.spawnLocked()
}

func (m *Manager) spawnLocked() error {
	if m.cmd != nil {
		return nil
	}
	path, args, err := m.opts.Command()
	if err != nil {
		return m.failLocked(fmt.Errorf("找不到 minio 可执行文件: %w", err))
	}
	if _, err := os.Stat(path); err != nil {
		return m.failLocked(fmt.Errorf("找不到 minio 可执行文件 %s: %w", path, err))
	}
	env, err := m.opts.Env()
	if err != nil {
		return m.failLocked(fmt.Errorf("读取配置失败: %w", err))
	}
	consoleAddr, err := freeLoopbackAddr()
	if err != nil {
		return m.failLocked(fmt.Errorf("分配内部端口失败: %w", err))
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = m.opts.WorkDir
	cmd.Env = append(append(os.Environ(), env...), "MINIO_CONSOLE_ADDRESS="+consoleAddr)
	cmd.Stdout = m.opts.Output
	cmd.Stderr = m.opts.Output
	setProcAttr(cmd)
	if err := cmd.Start(); err != nil {
		return m.failLocked(fmt.Errorf("启动 minio 失败: %w", err))
	}
	if err := afterStart(cmd); err != nil {
		m.logf("无法把 minio 加入进程组（启动器异常退出时可能残留）: %v", err)
	}

	done := make(chan struct{})
	m.cmd, m.done, m.consoleAddr = cmd, done, consoleAddr
	m.state, m.startedAt, m.lastErr = StateStarting, time.Now(), ""
	m.logf("minio 已启动 (pid %d)", cmd.Process.Pid)
	go m.wait(cmd, done)
	go m.probe(cmd, consoleAddr)
	return nil
}

func (m *Manager) failLocked(err error) error {
	m.state, m.lastErr = StateFailed, err.Error()
	m.logf("%v", err)
	return err
}

// wait 等待进程退出，处理自动重启。
func (m *Manager) wait(cmd *exec.Cmd, done chan struct{}) {
	err := cmd.Wait()
	close(done)
	if m.opts.OnExit != nil {
		defer m.opts.OnExit()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd != cmd {
		return
	}
	m.cmd, m.consoleAddr = nil, ""
	if !m.want {
		m.state = StateStopped
		m.logf("minio 已停止")
		return
	}
	if time.Since(m.startedAt) >= m.opts.StableAfter {
		m.retries = 0
	}
	m.lastErr = fmt.Sprintf("进程意外退出: %v", err)
	m.logf("%s", m.lastErr)
	if !m.opts.AutoRestart() || m.retries >= maxRetries {
		m.state = StateFailed
		m.logf("不再自动重启")
		return
	}
	m.retries++
	delay := min(m.opts.MinBackoff<<(m.retries-1), m.opts.MaxBackoff)
	m.state = StateStopped
	m.logf("将在 %s 后重启（第 %d 次）", delay, m.retries)
	time.AfterFunc(delay, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.want && m.cmd == nil {
			m.restarts++
			m.spawnLocked()
		}
	})
}

// probe 等健康检查通过、控制台端口可连接后标记为运行中；进程退出或被替换时放弃。
func (m *Manager) probe(cmd *exec.Cmd, consoleAddr string) {
	client := &http.Client{Timeout: 2 * time.Second}
	healthy := false
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		m.mu.Lock()
		current := m.cmd == cmd
		m.mu.Unlock()
		if !current {
			return
		}
		if !healthy {
			url := ""
			if m.opts.HealthURL != nil {
				url = m.opts.HealthURL()
			}
			healthy = url == "" || checkHealth(client, url)
			if !healthy {
				continue
			}
		}
		conn, err := net.DialTimeout("tcp", consoleAddr, time.Second)
		if err != nil {
			continue
		}
		conn.Close()
		m.markRunning(cmd)
		return
	}
}

func checkHealth(client *http.Client, url string) bool {
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (m *Manager) markRunning(cmd *exec.Cmd) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd == cmd && m.state == StateStarting {
		m.state = StateRunning
		m.logf("健康检查通过")
	}
}

// Stop 停止 minio：先请求优雅退出，超时后强制结束。
func (m *Manager) Stop(ctx context.Context) error {
	m.mu.Lock()
	m.want = false
	cmd, done := m.cmd, m.done
	if cmd == nil {
		if m.state != StateFailed {
			m.state = StateStopped
		}
		m.mu.Unlock()
		return nil
	}
	m.state = StateStopping
	m.mu.Unlock()

	if m.opts.AdminStop != nil {
		ctx2, cancel := context.WithTimeout(ctx, m.opts.StopTimeout)
		err := m.opts.AdminStop(ctx2)
		if err == nil {
			select {
			case <-done:
				cancel()
				return nil
			case <-ctx2.Done():
			}
		} else {
			m.logf("请求 minio 退出失败: %v", err)
		}
		cancel()
	}
	stopProcess(cmd.Process)
	select {
	case <-done:
		return nil
	case <-time.After(5 * time.Second):
	}
	m.logf("强制结束 minio")
	cmd.Process.Kill()
	<-done
	return nil
}

// Restart 重启 minio。
func (m *Manager) Restart(ctx context.Context) error {
	if err := m.Stop(ctx); err != nil {
		return err
	}
	return m.Start()
}

// Status 返回状态快照。
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := Status{State: m.state, Restarts: m.restarts, LastError: m.lastErr}
	if m.cmd != nil && m.cmd.Process != nil {
		s.PID = m.cmd.Process.Pid
		s.StartedAt = m.startedAt
	}
	return s
}

// ConsoleAddr 返回 minio 控制台的内部地址；未处于运行中时为空。
func (m *Manager) ConsoleAddr() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state != StateRunning {
		return ""
	}
	return m.consoleAddr
}

func freeLoopbackAddr() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer ln.Close()
	return ln.Addr().String(), nil
}
