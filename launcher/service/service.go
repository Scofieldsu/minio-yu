// Package service 把 launcher 注册为系统服务：
// Windows 服务、Linux systemd、macOS launchd（用户级 LaunchAgent）。
package service

import (
	"context"
	"fmt"
	"runtime"

	"github.com/kardianos/service"
)

const (
	Name        = "minio-yu"
	DisplayName = "MinIO Yu"
	Description = "MinIO Yu 对象存储（由 minio-yu launcher 管理）"
)

// ServiceArgs 是服务模式下传给 launcher 的参数。
var ServiceArgs = []string{"run", "--service"}

type program struct {
	run    func(ctx context.Context) error
	cancel context.CancelFunc
	done   chan struct{}
}

func (p *program) Start(service.Service) error {
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel, p.done = cancel, make(chan struct{})
	go func() {
		defer close(p.done)
		if err := p.run(ctx); err != nil {
			fmt.Println("[service]", err)
		}
	}()
	return nil
}

func (p *program) Stop(service.Service) error {
	if p.cancel != nil {
		p.cancel()
		<-p.done // 等 minio 优雅退出后再报告已停止
	}
	return nil
}

func newService(exe, workDir string, run func(context.Context) error) (service.Service, error) {
	opts := service.KeyValue{}
	if runtime.GOOS == "darwin" {
		opts["UserService"] = true // 无需 sudo，登录后自启
	}
	if runtime.GOOS == "linux" {
		opts["Restart"] = "on-failure"
		opts["LimitNOFILE"] = 65536
	}
	cfg := &service.Config{
		Name:             Name,
		DisplayName:      DisplayName,
		Description:      Description,
		Executable:       exe,
		Arguments:        ServiceArgs,
		WorkingDirectory: workDir,
		Option:           opts,
	}
	if run == nil {
		run = func(context.Context) error { return nil }
	}
	return service.New(&program{run: run}, cfg)
}

// Run 在服务管理器下运行（阻塞，直到服务被停止）。
func Run(exe, workDir string, run func(context.Context) error) error {
	s, err := newService(exe, workDir, run)
	if err != nil {
		return err
	}
	return s.Run()
}

// Control 执行 install / uninstall / start / stop / restart。
func Control(exe, workDir, action string) error {
	s, err := newService(exe, workDir, nil)
	if err != nil {
		return err
	}
	return service.Control(s, action)
}

// Status 返回服务状态的中文描述。
func Status(exe, workDir string) (string, error) {
	s, err := newService(exe, workDir, nil)
	if err != nil {
		return "", err
	}
	st, err := s.Status()
	if err == service.ErrNotInstalled {
		return "未安装", nil
	}
	if err != nil {
		return "", err
	}
	switch st {
	case service.StatusRunning:
		return "运行中", nil
	case service.StatusStopped:
		return "已停止", nil
	default:
		return "未知", nil
	}
}

// Interactive 报告当前是否在交互式会话中（而非由服务管理器启动）。
func Interactive() bool { return service.Interactive() }
