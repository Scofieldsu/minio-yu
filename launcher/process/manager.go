// Package process 管理 minio 子进程：启动、优雅停止、重启、崩溃自动拉起。
package process

import (
	"context"
	"errors"
	"fmt"
	"io"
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
	StateFailed   State = "failed" // 崩溃且不再自动重启
)

// Options 配置 Manager。函数型字段在每次启动时调用，保证读取到最新配置。
type Options struct {
	MinioPath   string
	WorkDir     string
	Output      io.Writer
	Env         func() ([]string, error) // 子进程额外环境变量
	HealthURL   func() string            // 例如 http://127.0.0.1:9000/minio/health/live
	AutoRestart func() bool
	AdminStop   func(ctx context.Context) error // Windows 上优雅停止用（admin API）
}

// Status 是对外暴露的运行状态快照。
type Status struct {
	State     State     `json:"state"`
	PID       int       `json:"pid,omitempty"`
	StartedAt time.Time `json:"startedAt,omitempty"`
	Restarts  int       `json:"restarts"`
	LastError string    `json:"lastError,omitempty"`
}

// Manager 管理单个 minio 子进程。
type Manager struct {
	opts Options

	mu        sync.Mutex
	cmd       *exec.Cmd
	done      chan struct{} // 当前进程退出时关闭
	want      bool          // 期望运行（用于区分崩溃和主动停止）
	state     State
	startedAt time.Time
	lastErr   string
	backoff   backoff
	restarts  int
}

// New 创建 Manager。
func New(opts Options) *Manager {
	if opts.Output == nil {
		opts.Output = io.Discard
	}
	return &Manager{opts: opts, state: StateStopped, backoff: backoff{min: time.Second, max: 30 * time.Second}}
}

// Start 启动 minio。已在运行时直接返回 nil。
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.want = true
	m.backoff.reset()
	return m.spawnLocked()
}

func (m *Manager) spawnLocked() error {
	if m.cmd != nil {
		return nil
	}
	if _, err := os.Stat(m.opts.MinioPath); err != nil {
		return m.failLocked(fmt.Errorf("找不到 minio 可执行文件 %s: %w", m.opts.MinioPath, err))
	}
	env, err := m.opts.Env()
	if err != nil {
		return m.failLocked(fmt.Errorf("读取配置失败: %w", err))
	}
	cmd := exec.Command(m.opts.MinioPath, "server")
	cmd.Dir = m.opts.WorkDir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = m.opts.Output
	cmd.Stderr = m.opts.Output
	setProcAttr(cmd)
	if err := cmd.Start(); err != nil {
		return m.failLocked(fmt.Errorf("启动 minio 失败: %w", err))
	}
	afterStart(cmd)

	done := make(chan struct{})
	m.cmd, m.done = cmd, done
	m.state, m.startedAt, m.lastErr = StateStarting, time.Now(), ""
	fmt.Fprintf(m.opts.Output, "[launcher] minio 已启动 (pid %d)\n", cmd.Process.Pid)
	go m.wait(cmd, done)
	go m.probe(cmd)
	return nil
}

func (m *Manager) failLocked(err error) error {
	m.state, m.lastErr = StateFailed, err.Error()
	fmt.Fprintf(m.opts.Output, "[launcher] %v\n", err)
	return err
}

// wait 等待进程退出，处理自动重启。
func (m *Manager) wait(cmd *exec.Cmd, done chan struct{}) {
	err := cmd.Wait()
	close(done)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd != cmd {
		return
	}
	m.cmd = nil
	if !m.want {
		m.state = StateStopped
		fmt.Fprintf(m.opts.Output, "[launcher] minio 已停止\n")
		return
	}
	m.lastErr = fmt.Sprintf("进程意外退出: %v", err)
	fmt.Fprintf(m.opts.Output, "[launcher] %s\n", m.lastErr)
	if !m.opts.AutoRestart() || !m.backoff.retry() {
		m.state = StateFailed
		fmt.Fprintf(m.opts.Output, "[launcher] 不再自动重启\n")
		return
	}
	delay := m.backoff.next()
	m.state = StateStopped
	fmt.Fprintf(m.opts.Output, "[launcher] 将在 %s 后重启（第 %d 次）\n", delay, m.backoff.count)
	time.AfterFunc(delay, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.want && m.cmd == nil {
			m.restarts++
			m.spawnLocked()
		}
	})
}

// probe 健康检查。
func (m *Manager) probe(cmd *exec.Cmd) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	url := m.opts.HealthURL()
	if url == "" {
		m.markRunning(cmd)
		return
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if resp, err := http.Get(url); err == nil {
				resp.Body.Close()
				if resp.StatusCode == 200 {
					m.markRunning(cmd)
					return
				}
			}
		}
	}
}

func (m *Manager) markRunning(cmd *exec.Cmd) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd == cmd {
		m.state = StateRunning
		fmt.Fprintf(m.opts.Output, "[launcher] 健康检查通过\n")
	}
}

// Stop 停止 minio。
func (m *Manager) Stop(ctx context.Context) error {
	m.mu.Lock()
	m.want = false
	cmd, done := m.cmd, m.done
	if cmd == nil {
		m.mu.Unlock()
		return nil
	}
	m.state = StateStopping
	m.mu.Unlock()
	if m.opts.AdminStop != nil {
		ctx2, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if err := m.opts.AdminStop(ctx2); err == nil {
			select {
			case <-done:
				return nil
			case <-ctx2.Done():
			}
		}
	}
	stopProcess(cmd.Process)
	select {
	case <-done:
		return nil
	case <-time.After(5 * time.Second):
		cmd.Process.Kill()
		<-done
		return errors.New("force killed")
	}
}

// Restart 重启。
func (m *Manager) Restart(ctx context.Context) error {
	if err := m.Stop(ctx); err != nil {
		return err
	}
	time.Sleep(500 * time.Millisecond)
	return m.Start()
}

// Status 返回状态快照。
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := Status{State: m.state, Restarts: m.restarts, LastError: m.lastErr, StartedAt: m.startedAt}
	if m.cmd != nil && m.cmd.Process != nil {
		s.PID = m.cmd.Process.Pid
	}
	return s
}

type backoff struct {
	min, max time.Duration
	count    int
	last     time.Time
}

func (b *backoff) reset() {
	if time.Since(b.last) > time.Minute {
		b.count = 0
	}
}

func (b *backoff) retry() bool {
	b.count++
	b.last = time.Now()
	return b.count <= 5
}

func (b *backoff) next() time.Duration {
	d := b.min * time.Duration(1<<uint(b.count-1))
	if d > b.max {
		d = b.max
	}
	return d
}

