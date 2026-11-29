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
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/minio/minio/internal/yulauncher/config"
	"github.com/minio/minio/internal/yulauncher/service"
	"github.com/minio/minio/internal/yulauncher/setup"
	"golang.org/x/term"
)

const usage = `MinIO Yu 文件存储

用法:
  minio-yu                      Windows 双击：后台运行并显示托盘；Linux：同 run
  minio-yu run [--home 目录]     前台运行（Ctrl+C 退出）
  minio-yu setup [--home 目录]   在终端完成初始化（无桌面环境时使用）
  minio-yu passwd [--home 目录]  重置管理员密码（需先退出桌面 / 前台运行的程序）
  minio-yu service <操作> [--home 目录]
      install     安装为系统服务并启动（开机自启，需管理员/root）
      uninstall   卸载系统服务
      start | stop | restart | status
      enable      开启开机自启（未安装时自动安装）
      disable     关闭开机自启
  minio-yu version              显示版本
  minio-yu server ...           直接运行 MinIO（高级用法）

目录:
  --home 指定配置、数据与日志所在目录；默认取环境变量 YU_HOME，再默认为程序所在目录。
`

// IsLauncherCommand 报告参数是否由启动器处理；其余交给 minio。
func IsLauncherCommand(args []string) bool {
	if len(args) < 2 {
		return true
	}
	switch args[1] {
	case "run", "desktop", "setup", "passwd", "service", "version", "help", "-h", "--help":
		return true
	}
	return false
}

// Main 处理启动器命令。handled 为 false 时由调用方交给 minio。
func Main(args []string) (code int, handled bool) {
	if !IsLauncherCommand(args) {
		return 0, false
	}
	if len(args) < 2 {
		return runDefault(), true
	}
	rest := args[2:]
	switch args[1] {
	case "run":
		return cmdRun(rest), true
	case "desktop":
		return cmdDesktop(rest), true
	case "setup":
		return cmdSetup(rest), true
	case "passwd":
		return cmdPasswd(rest), true
	case "service":
		return cmdService(rest), true
	case "version":
		fmt.Printf("minio-yu %s (%s/%s)\n", Version, runtime.GOOS, runtime.GOARCH)
		return 0, true
	default:
		fmt.Print(usage)
		return 0, true
	}
}

// ResolveHome 按 --home、YU_HOME、程序所在目录的顺序决定 home。
func ResolveHome(flagHome string) (string, error) {
	home := flagHome
	if home == "" {
		home = os.Getenv(setup.KeyHome)
	}
	if home == "" {
		exe, err := executable()
		if err != nil {
			return "", err
		}
		home = filepath.Dir(exe)
	}
	return filepath.Abs(home)
}

type cliFlags struct {
	home     string
	service  bool
	takeover int
	args     []string
}

func parseFlags(name string, args []string) (cliFlags, error) {
	var f cliFlags
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&f.home, "home", "", "")
	fs.BoolVar(&f.service, "service", false, "")
	fs.IntVar(&f.takeover, "takeover", 0, "")
	if err := fs.Parse(args); err != nil {
		return f, err
	}
	f.args = fs.Args()
	var err error
	f.home, err = ResolveHome(f.home)
	return f, err
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "错误:", err)
	return 1
}

func runDefault() int {
	home, err := ResolveHome("")
	if err != nil {
		return fail(err)
	}
	if runtime.GOOS == "windows" && service.Interactive() {
		if ownsConsole() {
			exe, err := executable()
			if err == nil && relaunchDetached(exe, []string{"desktop", "--home", home}) == nil {
				return 0
			}
		}
		return runDesktop(home, os.Stdout)
	}
	return runForeground(home)
}

func cmdRun(args []string) int {
	f, err := parseFlags("run", args)
	if err != nil {
		return fail(err)
	}
	if f.service {
		return runService(f.home)
	}
	return runForeground(f.home)
}

func cmdDesktop(args []string) int {
	f, err := parseFlags("desktop", args)
	if err != nil {
		return fail(err)
	}
	return runDesktop(f.home, nil)
}

func runForeground(home string) int {
	a, err := NewApp(home, ModeForeground, os.Stdout)
	if err != nil {
		return fail(err)
	}
	if err := a.Launch(); err != nil {
		var ar *AlreadyRunningError
		if errors.As(err, &ar) {
			fmt.Println(err)
			return 0
		}
		return fail(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a.Wait(ctx)
	a.Shutdown()
	return 0
}

func runService(home string) int {
	exe, err := executable()
	if err != nil {
		return fail(err)
	}
	err = service.New(exe, home).Run(func(ctx context.Context) error {
		a, err := NewApp(home, ModeService, nil)
		if err != nil {
			return err
		}
		if err := a.Launch(); err != nil {
			return err
		}
		a.Wait(ctx)
		a.Shutdown()
		return nil
	})
	if err != nil {
		return fail(err)
	}
	return 0
}

func cmdSetup(args []string) int {
	f, err := parseFlags("setup", args)
	if err != nil {
		return fail(err)
	}
	cfgPath := filepath.Join(f.home, "config.env")
	if _, err := os.Stat(cfgPath); err == nil {
		fmt.Printf("已完成初始化（%s）。如需重新初始化，请先删除该文件。\n", cfgPath)
		return 1
	}
	in := bufio.NewReader(os.Stdin)
	fmt.Printf("MinIO Yu 初始化（目录：%s）\n\n", f.home)
	initial, err := setup.RunTerminal(in, os.Stdout, setup.Env{Home: f.home, ServiceSupported: service.Supported()}, secretReader(in))
	if err != nil {
		return fail(err)
	}
	if err := config.Create(cfgPath, initial); err != nil {
		return fail(err)
	}
	exe, _ := executable()
	fmt.Printf("\n配置已写入 %s\n\n", cfgPath)
	fmt.Printf("前台运行:           %s run --home %s\n", exe, f.home)
	if runtime.GOOS == "windows" {
		fmt.Printf("安装为系统服务:     （管理员终端）%s service install --home %s\n", exe, f.home)
	} else {
		fmt.Printf("安装为系统服务:     sudo %s service install --home %s\n", exe, f.home)
	}
	fmt.Printf("浏览器访问:         %s\n", displayURL(initial.WebAddress, "")+"/")
	return 0
}

// secretReader 在终端里隐藏输入；stdin 不是终端（脚本管道）时按行读取。
func secretReader(in *bufio.Reader) func() (string, error) {
	return func() (string, error) {
		if term.IsTerminal(int(os.Stdin.Fd())) {
			b, err := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Println()
			return string(b), err
		}
		line, err := in.ReadString('\n')
		if err != nil && line == "" {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
}

func cmdPasswd(args []string) int {
	f, err := parseFlags("passwd", args)
	if err != nil {
		return fail(err)
	}
	readSecret := secretReader(bufio.NewReader(os.Stdin))
	fmt.Printf("重置管理员密码（目录：%s）\n新密码: ", f.home)
	p1, err := readSecret()
	if err != nil {
		return fail(err)
	}
	fmt.Print("再次输入: ")
	p2, err := readSecret()
	if err != nil {
		return fail(err)
	}
	if p1 != p2 {
		return fail(errors.New("两次输入的密码不一致"))
	}
	res, err := ResetPassword(f.home, p1, probeLauncher)
	if err != nil {
		return fail(err)
	}
	fmt.Println("已更新管理员密码")
	if res.ServiceRunning {
		exe, _ := executable()
		fmt.Printf("请重启系统服务使新密码生效：%s service restart --home %s（需管理员）\n", exe, f.home)
	} else {
		fmt.Println("下次启动时生效")
	}
	return 0
}

func cmdService(args []string) int {
	if len(args) == 0 {
		fmt.Print(usage)
		return 2
	}
	action := args[0]
	f, err := parseFlags("service "+action, args[1:])
	if err != nil {
		return fail(err)
	}
	exe, err := executable()
	if err != nil {
		return fail(err)
	}
	svc := service.New(exe, f.home)
	hasConfig := func() bool {
		_, err := os.Stat(filepath.Join(f.home, "config.env"))
		return err == nil
	}
	switch action {
	case "install":
		if !hasConfig() {
			return fail(fmt.Errorf("尚未初始化，请先运行 %s setup --home %s", filepath.Base(exe), f.home))
		}
		if err := svc.Install(true); err != nil {
			return fail(err)
		}
		if err := svc.Start(); err != nil {
			return fail(fmt.Errorf("服务已安装，但启动失败：%w", err))
		}
		fmt.Printf("已安装并启动系统服务 %s（开机自启）\n", service.DefaultName)
	case "uninstall":
		if err := svc.Uninstall(); err != nil {
			return fail(err)
		}
		fmt.Printf("已卸载系统服务 %s\n", service.DefaultName)
	case "start", "stop", "restart":
		op := map[string]func() error{"start": svc.Start, "stop": svc.Stop, "restart": svc.Restart}[action]
		if err := op(); err != nil {
			return fail(err)
		}
		fmt.Println("完成")
	case "status":
		st, err := svc.Query()
		if err != nil {
			return fail(err)
		}
		fmt.Printf("服务名:   %s\n已安装:   %v\n运行中:   %v\n开机自启: %v\n", service.DefaultName, st.Installed, st.Running, st.Autostart)
	case "enable":
		return serviceEnable(svc, f, hasConfig())
	case "disable":
		if err := svc.SetAutostart(false); err != nil {
			return fail(err)
		}
		fmt.Println("已关闭开机自启")
	default:
		fmt.Print(usage)
		return 2
	}
	return 0
}

// serviceEnable 安装服务或把启动类型改为自动。带 --takeover 时由桌面实例提权调用：
// 写入结果文件，等待桌面实例退出后启动服务。
func serviceEnable(svc *service.Manager, f cliFlags, hasConfig bool) int {
	st, err := svc.Query()
	switch {
	case err != nil:
	case !st.Installed && !hasConfig:
		err = errors.New("尚未初始化")
	case !st.Installed:
		err = svc.Install(true)
	default:
		err = svc.SetAutostart(true)
	}
	if f.takeover > 0 {
		writeSwitchResult(f.home, err)
	}
	if err != nil {
		return fail(err)
	}
	fmt.Println("已开启开机自启")
	if f.takeover <= 0 {
		return 0
	}
	if err := service.WaitPID(f.takeover, 2*time.Minute); err != nil {
		// 桌面实例已同意退出却迟迟不退：强制结束它，避免服务装好了却没人运行
		if err := service.KillPID(f.takeover); err != nil {
			return fail(err)
		}
		if err := service.WaitPID(f.takeover, 15*time.Second); err != nil {
			return fail(err)
		}
	}
	if st, err := svc.Query(); err == nil && !st.Running {
		if err := svc.Start(); err != nil {
			return fail(err)
		}
	}
	return 0
}
