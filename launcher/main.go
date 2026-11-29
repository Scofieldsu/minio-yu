// MinIO Yu Launcher — 管理 minio 子进程，提供 Web 界面与系统服务。
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/minio/minio/launcher/config"
	"github.com/minio/minio/launcher/process"
	"github.com/minio/minio/launcher/service"
	"github.com/minio/minio/launcher/tray"
	"github.com/minio/minio/launcher/webui"
)

// version 由构建脚本通过 -ldflags "-X main.version=..." 注入。
var version = "dev"

var (
	baseDir    string
	minioPath  string
	configPath string
	logPath    string
)

func init() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	exe, _ = filepath.EvalSymlinks(exe)
	baseDir = filepath.Dir(exe)
	minioPath = filepath.Join(baseDir, "minio"+exeSuffix())
	configPath = filepath.Join(baseDir, "config.env")
	logPath = filepath.Join(baseDir, "logs", "minio.log")
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func main() {
	if len(os.Args) < 2 {
		runInteractive()
		return
	}
	switch os.Args[1] {
	case "run":
		runCLI()
	case "service":
		if len(os.Args) < 3 {
			fmt.Println("用法: minio-yu service [install|uninstall|start|stop|restart|status]")
			os.Exit(1)
		}
		handleService(os.Args[2])
	case "version":
		fmt.Printf("minio-yu version %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
	case "help", "--help", "-h":
		printHelp()
	default:
		fmt.Printf("未知命令: %s\n", os.Args[1])
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Printf(`MinIO Yu Launcher %s

用法:
  minio-yu              前台运行（Windows 启动托盘，其他系统打开浏览器）
  minio-yu run          前台运行（总是打印日志到控制台）
  minio-yu run --service  服务模式（系统服务调用）
  minio-yu service install   安装为系统服务
  minio-yu service uninstall 卸载系统服务
  minio-yu service start     启动服务
  minio-yu service stop      停止服务
  minio-yu service restart   重启服务
  minio-yu service status    查看服务状态
  minio-yu version      显示版本
  minio-yu help         显示此帮助

文件位置:
  配置: %s
  日志: %s
`, version, configPath, logPath)
}

func runInteractive() {
	if runtime.GOOS == "windows" && service.Interactive() {
		runWithTray()
	} else {
		runCLI()
	}
}

func runWithTray() {
	cfg, _, err := loadOrCreateConfig()
	if err != nil {
		log.Println("加载配置失败:", err)
		return
	}
	managerURL := makeURL(cfg.Get(config.KeyManagerAddress), "http")
	consoleURL := makeURL(cfg.Get(config.KeyConsoleAddress), "http")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		if err := runForeground(ctx, nil); err != nil {
			log.Println(err)
		}
	}()
	time.Sleep(time.Second)
	tray.Run(func(openConsole, openManager, quit func() <-chan struct{}) {
		for {
			select {
			case <-ctx.Done():
				return
			case <-openConsole():
				openBrowser(consoleURL)
			case <-openManager():
				openBrowser(managerURL)
			case <-quit():
				cancel()
				tray.Quit()
				return
			}
		}
	})
	time.Sleep(time.Second)
}

func runCLI() {
	serviceMode := false
	for _, arg := range os.Args {
		if arg == "--service" {
			serviceMode = true
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	echo := os.Stdout
	if serviceMode {
		echo = nil // 服务模式下不输出到控制台
	}
	if err := runForeground(ctx, echo); err != nil {
		log.Fatal(err)
	}
}

func runForeground(ctx context.Context, echo *os.File) error {
	cfg, isFirstRun, err := loadOrCreateConfig()
	if err != nil {
		return err
	}
	if err := checkSingleInstance(cfg.Get(config.KeyManagerAddress)); err != nil {
		return err
	}
	hub, err := process.NewLogHub(logPath, 50, 5, echo)
	if err != nil {
		return err
	}
	defer hub.Close()
	mgr := process.New(process.Options{
		MinioPath: minioPath,
		WorkDir:   baseDir,
		Output:    hub,
		Env:       func() ([]string, error) { return cfg.ToEnvSlice(), nil },
		HealthURL: func() string {
			return "http://" + loopbackHostPort(cfg.Get(config.KeyAPIAddress), "127.0.0.1") + "/minio/health/live"
		},
		AutoRestart: func() bool { return cfg.GetBool(config.KeyAutoRestart) },
	})
	if err := mgr.Start(); err != nil {
		return err
	}
	defer mgr.Stop(context.Background())
	srv := webui.New(cfg.Get(config.KeyManagerAddress), cfg, mgr, hub)
	if err := srv.Start(); err != nil {
		return err
	}
	defer srv.Shutdown(context.Background())

	managerURL := makeURL(cfg.Get(config.KeyManagerAddress), "http")
	consoleURL := makeURL(cfg.Get(config.KeyConsoleAddress), "http")

	if isFirstRun && echo != nil {
		fmt.Printf("\n[首次运行] MinIO Yu 已启动\n")
		fmt.Printf("  用户名: %s\n", cfg.Get(config.KeyRootUser))
		fmt.Printf("  密码: %s\n", cfg.Get(config.KeyRootPassword))
		fmt.Printf("\nWeb 控制台: %s\n", consoleURL)
		fmt.Printf("管理器: %s\n\n", managerURL)
		if cfg.GetBool(config.KeyOpenBrowser) {
			openBrowser(managerURL)
		}
	}
	<-ctx.Done()
	return nil
}

func loadOrCreateConfig() (*config.Config, bool, error) {
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		pwd, err := config.CreateDefault(configPath)
		if err != nil {
			return nil, false, err
		}
		cfg, err := config.Load(configPath)
		if err != nil {
			return nil, false, err
		}
		_ = pwd // 密码已写入 config.env，首次打印从 cfg 读取
		return cfg, true, nil
	}
	cfg, err := config.Load(configPath)
	return cfg, false, err
}

func checkSingleInstance(managerAddr string) error {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://" + loopbackHostPort(managerAddr, "127.0.0.1") + "/api/status")
	if err == nil {
		resp.Body.Close()
		fmt.Println("launcher 已在运行，打开浏览器...")
		openBrowser(makeURL(managerAddr, "http"))
		os.Exit(0)
	}
	return nil
}

// loopbackHostPort 把监听地址转成本机可访问的 host:port。
// "0.0.0.0:9002"、":9002"、"[::]:9002" 中的通配地址替换为 fallback。
func loopbackHostPort(addr, fallback string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = fallback
	}
	return net.JoinHostPort(host, port)
}

// makeURL 由监听地址生成浏览器可打开的 URL。
func makeURL(addr, scheme string) string {
	return scheme + "://" + loopbackHostPort(addr, "localhost")
}

func handleService(action string) {
	exe, _ := os.Executable()
	exe, _ = filepath.EvalSymlinks(exe)
	workDir := filepath.Dir(exe)
	switch action {
	case "install":
		if err := service.Control(exe, workDir, "install"); err != nil {
			log.Fatalf("安装服务失败: %v", err)
		}
		fmt.Println("已安装系统服务")
	case "uninstall":
		if err := service.Control(exe, workDir, "uninstall"); err != nil {
			log.Fatalf("卸载服务失败: %v", err)
		}
		fmt.Println("已卸载系统服务")
	case "start", "stop", "restart":
		if err := service.Control(exe, workDir, action); err != nil {
			log.Fatalf("控制服务失败: %v", err)
		}
		fmt.Printf("已执行: %s\n", action)
	case "status":
		st, err := service.Status(exe, workDir)
		if err != nil {
			log.Fatalf("查询状态失败: %v", err)
		}
		fmt.Printf("服务状态: %s\n", st)
	default:
		log.Fatalf("未知服务操作: %s", action)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start()
}

