# MinIO-Yu Launcher 设计文档

## 目标

提供开箱即用的 MinIO-Yu Console 启动器（方案 B），具备：
- **首次运行向导**：自动生成配置文件，随机密码
- **Web 管理页面**：修改配置、查看日志、重启服务
- **进程管理**：启动/停止/重启 minio 子进程，崩溃自动恢复
- **系统托盘**（Windows/macOS）：快捷菜单
- **系统服务**：注册为开机自启服务
- **跨平台**：Windows/Linux/macOS 支持
- **默认监听 0.0.0.0**：便于局域网访问

---

## 架构设计

### 总体架构

```
minio-yu-launcher (主进程)
├── CLI 模式
│   ├── run                    # 前台运行（带控制台输出）
│   ├── service install        # 安装系统服务
│   ├── service start/stop     # 控制服务
│   ├── config set KEY=VAL     # 修改配置
│   └── passwd USER            # 修改用户密码
├── GUI 模式 (无参数运行)
│   ├── Web 管理器 (:7878)     # 配置界面、日志查看
│   ├── 系统托盘 (Windows/macOS)
│   └── 进程管理
└── 子进程: minio server
    ├── 从 config.env 读取配置
    ├── 默认监听 0.0.0.0:9000/9001
    └── stdout/stderr 重定向到日志文件
```

### 目录结构

```
launcher/
├── go.mod                      # 独立 Go 模块
├── main.go                     # CLI 入口与路由
├── config/
│   ├── config.go               # 配置文件读写 (config.env)
│   ├── wizard.go               # 首次运行向导
│   └── validate.go             # 配置校验
├── process/
│   ├── manager.go              # minio 子进程管理
│   ├── restart.go              # 重启策略（含退避）
│   └── logs.go                 # 日志捕获与滚动
├── webui/
│   ├── server.go               # Web 服务器
│   ├── handlers.go             # API 处理器
│   ├── embed.go                # 嵌入静态资源
│   └── assets/                 # HTML/JS/CSS
│       ├── index.html
│       ├── app.js
│       └── style.css
├── tray/
│   ├── tray_windows.go         # Windows 系统托盘
│   ├── tray_darwin.go          # macOS 系统托盘
│   └── tray_linux.go           # Linux (no-op)
└── service/
    └── service.go              # 系统服务注册（kardianos/service）
```

---

## 核心功能设计

### 1. 配置管理

#### 配置文件：`config.env`

```env
# MinIO 服务配置（传递给 minio 进程）
MINIO_ROOT_USER=admin
MINIO_ROOT_PASSWORD=<随机生成>
MINIO_ADDRESS=0.0.0.0:9000
MINIO_CONSOLE_ADDRESS=0.0.0.0:9001
MINIO_VOLUMES=./data
MINIO_REGION_NAME=us-east-1
MINIO_BROWSER=on

# Launcher 配置（launcher 专用，不传给 minio）
YU_MANAGER_ADDRESS=127.0.0.1:7878
YU_AUTO_RESTART=true
YU_LOG_MAX_SIZE=50
```

**设计要点**：
- MinIO 原生支持 `MINIO_CONFIG_ENV_FILE` 环境变量加载
- `YU_` 前缀的配置项由 launcher 读取，不传递给子进程
- 密码生成：`crypto/rand` 生成 16 字节随机字符串（base64）
- 文件权限：Unix 0600，Windows DACL 限制为当前用户

#### 配置校验规则

| 配置项 | 校验规则 |
|--------|----------|
| MINIO_ROOT_PASSWORD | 至少 8 位，建议 12+ |
| MINIO_ADDRESS | 格式 `host:port`，端口范围 1-65535 |
| MINIO_CONSOLE_ADDRESS | 同上，且不能与 API 端口相同 |
| MINIO_VOLUMES | 路径存在或可创建 |
| YU_MANAGER_ADDRESS | 格式 `host:port`，建议 127.0.0.1（安全） |

#### 首次运行流程

```go
// config/wizard.go
func RunWizard() error {
    // 1. 检测 config.env 是否存在
    if fileExists("config.env") {
        return nil
    }
    
    // 2. 生成随机密码
    password, _ := generatePassword(16)
    
    // 3. 创建默认配置
    cfg := Config{
        RootUser:         "admin",
        RootPassword:     password,
        APIAddress:       "0.0.0.0:9000",
        ConsoleAddress:   "0.0.0.0:9001",
        Volumes:          "./data",
        ManagerAddress:   "127.0.0.1:7878",
        AutoRestart:      true,
    }
    
    // 4. 写入文件
    if err := cfg.Save("config.env"); err != nil {
        return err
    }
    
    // 5. 显示凭据（仅控制台模式）
    fmt.Printf("\n✓ 配置文件已创建\n")
    fmt.Printf("  用户名: %s\n", cfg.RootUser)
    fmt.Printf("  密码: %s\n", cfg.RootPassword)
    fmt.Printf("\n请妥善保存密码！\n")
    fmt.Printf("Web 管理器: http://%s\n\n", cfg.ManagerAddress)
    
    return nil
}
```

---

### 2. 进程管理

#### minio 子进程启动

```go
// process/manager.go
type Manager struct {
    cmd         *exec.Cmd
    logWriter   *LogWriter
    restarter   *Restarter
    stopChan    chan struct{}
}

func (m *Manager) Start(cfg *config.Config) error {
    // 1. 设置环境变量
    env := cfg.ToEnv()  // 过滤 YU_ 前缀
    env = append(env, "MINIO_CONFIG_ENV_FILE=config.env")
    
    // 2. 创建命令
    m.cmd = exec.Command("./minio", "server")
    m.cmd.Env = env
    
    // 3. 重定向输出到日志
    m.cmd.Stdout = m.logWriter
    m.cmd.Stderr = m.logWriter
    
    // 4. 平台特定设置
    m.setupPlatformSpecific()  // Windows: CREATE_NO_WINDOW, Linux: Pdeathsig
    
    // 5. 启动
    if err := m.cmd.Start(); err != nil {
        return err
    }
    
    // 6. 监控退出
    go m.watchExit()
    
    return nil
}
```

#### 平台特定处理

**Windows**：
- 使用 `syscall.SysProcAttr` 设置 `CREATE_NO_WINDOW` 标志
- 子进程加入 Job Object（`CREATE_JOB_OBJECT`）
- 设置 `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` 确保父进程退出时清理子进程

**Linux/macOS**：
- 设置 `Pdeathsig = syscall.SIGKILL`（Go 1.12+）
- 确保父进程退出时子进程自动终止

#### 优雅停止

```go
func (m *Manager) Stop() error {
    // 1. 尝试通过 madmin API 优雅停止
    if err := m.stopViaAPI(); err == nil {
        // 等待最多 15 秒
        done := make(chan error)
        go func() {
            done <- m.cmd.Wait()
        }()
        
        select {
        case <-done:
            return nil
        case <-time.After(15 * time.Second):
            // 超时，继续下一步
        }
    }
    
    // 2. Unix: 发送 SIGTERM
    if runtime.GOOS != "windows" {
        m.cmd.Process.Signal(syscall.SIGTERM)
        select {
        case <-time.After(5 * time.Second):
        }
    }
    
    // 3. 强制终止
    return m.cmd.Process.Kill()
}

func (m *Manager) stopViaAPI() error {
    // 使用 madmin-go 调用 ServiceAction(ServiceActionOpts{Action: "stop"})
    client, _ := madmin.New(cfg.APIAddress, cfg.RootUser, cfg.RootPassword, false)
    _, err := client.ServiceAction(context.Background(), madmin.ServiceActionOpts{
        Action: madmin.ServiceActionValueStop,
    })
    return err
}
```

#### 崩溃重启策略

```go
// process/restart.go
type Restarter struct {
    maxRetries   int
    backoff      time.Duration
    maxBackoff   time.Duration
    retryCount   int
    lastCrash    time.Time
}

func (r *Restarter) ShouldRestart() bool {
    // 如果距离上次崩溃超过 1 分钟，重置计数器
    if time.Since(r.lastCrash) > time.Minute {
        r.retryCount = 0
    }
    
    // 达到最大重试次数
    if r.retryCount >= r.maxRetries {
        return false
    }
    
    r.retryCount++
    r.lastCrash = time.Now()
    
    // 指数退避：1s, 2s, 4s, 8s, 16s
    delay := r.backoff * time.Duration(1<<uint(r.retryCount-1))
    if delay > r.maxBackoff {
        delay = r.maxBackoff
    }
    
    time.Sleep(delay)
    return true
}
```

---

### 3. Web 管理器

#### API 端点设计

| 端点 | 方法 | 功能 |
|------|------|------|
| `/` | GET | 管理页面（HTML） |
| `/api/auth/login` | POST | 登录验证 |
| `/api/config` | GET | 读取配置 |
| `/api/config` | PUT | 修改配置 |
| `/api/restart` | POST | 重启 minio 服务 |
| `/api/logs` | GET | 实时日志（Server-Sent Events） |
| `/api/status` | GET | 服务状态 |

#### 认证与鉴权

```go
// webui/handlers.go
func handleLogin(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    json.NewDecoder(r.Body).Decode(&req)
    
    // 读取配置中的 root 凭据
    cfg, _ := config.Load("config.env")
    
    // 常量时间比较（防御时序攻击）
    userMatch := subtle.ConstantTimeCompare([]byte(req.Username), []byte(cfg.RootUser)) == 1
    passMatch := subtle.ConstantTimeCompare([]byte(req.Password), []byte(cfg.RootPassword)) == 1
    
    if !userMatch || !passMatch {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }
    
    // 生成会话 token（crypto/rand）
    token := generateSessionToken()
    sessionStore.Set(token, time.Now().Add(24 * time.Hour))
    
    // 设置 HttpOnly Cookie
    http.SetCookie(w, &http.Cookie{
        Name:     "session",
        Value:    token,
        HttpOnly: true,
        Secure:   false,  // 本地 HTTP
        SameSite: http.SameSiteStrictMode,
        Path:     "/",
        MaxAge:   86400,  // 24h
    })
    
    json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

// 中间件：验证会话
func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        cookie, err := r.Cookie("session")
        if err != nil {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        expiry, ok := sessionStore.Get(cookie.Value)
        if !ok || time.Now().After(expiry) {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        next.ServeHTTP(w, r)
    })
}
```

#### 实时日志推送（SSE）

```go
func handleLogs(w http.ResponseWriter, r *http.Request) {
    // 设置 SSE 头
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")
    
    flusher, _ := w.(http.Flusher)
    
    // 订阅日志流
    logChan := logWriter.Subscribe()
    defer logWriter.Unsubscribe(logChan)
    
    for {
        select {
        case line := <-logChan:
            fmt.Fprintf(w, "data: %s\n\n", line)
            flusher.Flush()
        case <-r.Context().Done():
            return
        }
    }
}
```

---

### 4. 系统托盘

#### Windows/macOS 实现

```go
// tray/tray_windows.go
//go:build windows || darwin

package tray

import (
    "github.com/getlantern/systray"
)

func Start(cfg *config.Config, stopChan chan struct{}) {
    systray.Run(func() {
        systray.SetTitle("MinIO Yu")
        systray.SetTooltip("MinIO Yu Console")
        
        mConsole := systray.AddMenuItem("打开控制台", "")
        mManager := systray.AddMenuItem("管理器", "")
        systray.AddSeparator()
        mQuit := systray.AddMenuItem("退出", "")
        
        for {
            select {
            case <-mConsole.ClickedCh:
                openBrowser("http://" + cfg.ConsoleAddress)
            case <-mManager.ClickedCh:
                openBrowser("http://" + cfg.ManagerAddress)
            case <-mQuit.ClickedCh:
                close(stopChan)
                systray.Quit()
                return
            }
        }
    }, func() {})
}
```

#### Linux 实现（no-op）

```go
// tray/tray_linux.go
//go:build linux

package tray

func Start(cfg *config.Config, stopChan chan struct{}) {
    // Linux 不提供托盘，依赖 Web 管理器
}
```

---

### 5. 系统服务

#### 服务定义

```go
// service/service.go
type program struct {
    exit chan struct{}
}

func (p *program) Start(s service.Service) error {
    go p.run()
    return nil
}

func (p *program) run() {
    // 加载配置
    cfg, _ := config.Load("config.env")
    
    // 启动 Web 管理器
    go webui.StartServer(cfg)
    
    // 启动 minio 子进程
    mgr := process.NewManager()
    mgr.Start(cfg)
    
    <-p.exit
}

func (p *program) Stop(s service.Service) error {
    close(p.exit)
    return nil
}

func InstallService() error {
    svcConfig := &service.Config{
        Name:        "MinIOYu",
        DisplayName: "MinIO Yu Console",
        Description: "MinIO Object Storage with Yu Console",
        Executable:  os.Args[0],
        Arguments:   []string{"service", "run"},
    }
    
    prg := &program{}
    s, err := service.New(prg, svcConfig)
    if err != nil {
        return err
    }
    
    return s.Install()
}
```

---

## 命令行接口

### CLI 命令结构

```bash
# 前台运行（默认）
minio-yu
minio-yu run

# 服务管理
minio-yu service install
minio-yu service uninstall
minio-yu service start
minio-yu service stop
minio-yu service restart
minio-yu service status

# 配置管理
minio-yu config set MINIO_ADDRESS=0.0.0.0:9100
minio-yu config get MINIO_ADDRESS
minio-yu config show

# 密码管理
minio-yu passwd admin  # 交互式修改密码
```

### main.go 路由

```go
func main() {
    if len(os.Args) < 2 {
        runGUI()
        return
    }
    
    switch os.Args[1] {
    case "run":
        runForeground()
    case "service":
        handleService()
    case "config":
        handleConfig()
    case "passwd":
        handlePasswd()
    default:
        printUsage()
    }
}
```

---

## 日志管理

### 日志文件结构

```
logs/
├── minio-yu.log          # 当前日志
├── minio-yu.log.1        # 旧日志（滚动）
├── minio-yu.log.2
└── ...
```

### 日志滚动策略

```go
// process/logs.go
type LogWriter struct {
    file        *os.File
    maxSize     int64  // 50MB
    maxBackups  int    // 保留 5 个
    subscribers []chan string
}

func (w *LogWriter) Write(p []byte) (n int, err error) {
    // 1. 写入文件
    n, err = w.file.Write(p)
    
    // 2. 检查文件大小
    if w.shouldRotate() {
        w.rotate()
    }
    
    // 3. 推送给订阅者
    line := string(p)
    for _, ch := range w.subscribers {
        select {
        case ch <- line:
        default:  // 非阻塞
        }
    }
    
    return n, err
}

func (w *LogWriter) rotate() {
    // 关闭当前文件
    w.file.Close()
    
    // 移动旧文件：.log → .log.1 → .log.2 → ...
    for i := w.maxBackups - 1; i >= 1; i-- {
        oldPath := fmt.Sprintf("logs/minio-yu.log.%d", i)
        newPath := fmt.Sprintf("logs/minio-yu.log.%d", i+1)
        os.Rename(oldPath, newPath)
    }
    os.Rename("logs/minio-yu.log", "logs/minio-yu.log.1")
    
    // 创建新文件
    w.file, _ = os.OpenFile("logs/minio-yu.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
}
```

---

## 构建与打包

### 构建脚本：`build.sh`

```bash
#!/usr/bin/env bash
set -e

VERSION=${1:-dev}
PLATFORMS="windows/amd64 linux/amd64 darwin/amd64 darwin/arm64"

cd launcher

# 1. 构建前端（如果存在）
if [ -d "../web-console" ]; then
    echo "构建前端..."
    cd ../web-console
    npm ci
    npm run build
    cd ../launcher
fi

# 2. 交叉编译 launcher
for platform in $PLATFORMS; do
    GOOS=${platform%/*}
    GOARCH=${platform#*/}
    
    output="minio-yu-launcher-${GOOS}-${GOARCH}"
    if [ "$GOOS" = "windows" ]; then
        output+=".exe"
    fi
    
    echo "构建 $platform..."
    env CGO_ENABLED=0 GOOS=$GOOS GOARCH=$GOARCH \
        go build -trimpath -ldflags "-s -w -X main.version=$VERSION" \
        -o "../dist/$output"
done

echo "✓ 构建完成，输出目录: dist/"
```

### 打包脚本：`package.sh`

```bash
#!/usr/bin/env bash
set -e

VERSION=${1:-dev}
TARGETS="windows-amd64 linux-amd64 darwin-amd64 darwin-arm64"

cd dist

for target in $TARGETS; do
    os=${target%-*}
    arch=${target#*-}
    
    echo "打包 $target..."
    
    # 创建打包目录
    mkdir -p "minio-yu-$target"
    
    # 复制 launcher
    if [ "$os" = "windows" ]; then
        cp "minio-yu-launcher-$os-$arch.exe" "minio-yu-$target/minio-yu.exe"
        # 复制 minio.exe (假设已从主项目构建)
        cp "../minio.exe" "minio-yu-$target/"
    else
        cp "minio-yu-launcher-$os-$arch" "minio-yu-$target/minio-yu"
        chmod +x "minio-yu-$target/minio-yu"
        # 复制 minio
        cp "../minio" "minio-yu-$target/"
        chmod +x "minio-yu-$target/minio"
    fi
    
    # 复制配置模板和文档
    cp ../config.env.example "minio-yu-$target/"
    cp ../README-BUNDLE.md "minio-yu-$target/README.md"
    cp ../LICENSE "minio-yu-$target/"
    
    # 打包
    if [ "$os" = "windows" ]; then
        zip -r "minio-yu-$target.zip" "minio-yu-$target"
    else
        tar -czf "minio-yu-$target.tar.gz" "minio-yu-$target"
    fi
    
    # 清理
    rm -rf "minio-yu-$target"
done

echo "✓ 打包完成"
```

### GitHub Actions 工作流

```yaml
# .github/workflows/release-launcher.yml
name: Release Launcher

on:
  push:
    tags:
      - 'v*'

jobs:
  build-frontend:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: '20'
      - run: |
          cd web-console
          npm ci
          npm run build
      - uses: actions/upload-artifact@v4
        with:
          name: frontend
          path: pkg/yuconsoleassets/dist/

  build-minio:
    needs: build-frontend
    strategy:
      matrix:
        include:
          - os: ubuntu-latest
            goos: linux
            goarch: amd64
          - os: ubuntu-latest
            goos: windows
            goarch: amd64
          - os: macos-latest
            goos: darwin
            goarch: amd64
          - os: macos-latest
            goos: darwin
            goarch: arm64
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.24'
      - uses: actions/download-artifact@v4
        with:
          name: frontend
          path: pkg/yuconsoleassets/dist/
      - name: Build minio
        env:
          GOOS: ${{ matrix.goos }}
          GOARCH: ${{ matrix.goarch }}
        run: |
          make build
          mv minio minio-${{ matrix.goos }}-${{ matrix.goarch }}
          if [ "${{ matrix.goos }}" = "windows" ]; then
            mv minio-${{ matrix.goos }}-${{ matrix.goarch }} minio-${{ matrix.goos }}-${{ matrix.goarch }}.exe
          fi
      - uses: actions/upload-artifact@v4
        with:
          name: minio-${{ matrix.goos }}-${{ matrix.goarch }}
          path: minio-*

  build-launcher:
    strategy:
      matrix:
        include:
          - os: ubuntu-latest
            goos: linux
            goarch: amd64
          - os: ubuntu-latest
            goos: windows
            goarch: amd64
          - os: macos-latest
            goos: darwin
            goarch: amd64
          - os: macos-latest
            goos: darwin
            goarch: arm64
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.24'
      - name: Build launcher
        working-directory: launcher
        env:
          GOOS: ${{ matrix.goos }}
          GOARCH: ${{ matrix.goarch }}
        run: |
          go build -trimpath -ldflags "-s -w" -o launcher-${{ matrix.goos }}-${{ matrix.goarch }}
          if [ "${{ matrix.goos }}" = "windows" ]; then
            mv launcher-${{ matrix.goos }}-${{ matrix.goarch }} launcher-${{ matrix.goos }}-${{ matrix.goarch }}.exe
          fi
      - uses: actions/upload-artifact@v4
        with:
          name: launcher-${{ matrix.goos }}-${{ matrix.goarch }}
          path: launcher/launcher-*

  package:
    needs: [build-minio, build-launcher]
    runs-on: ubuntu-latest
    strategy:
      matrix:
        target:
          - { os: windows, arch: amd64, ext: exe }
          - { os: linux, arch: amd64, ext: '' }
          - { os: darwin, arch: amd64, ext: '' }
          - { os: darwin, arch: arm64, ext: '' }
    steps:
      - uses: actions/checkout@v4
      - uses: actions/download-artifact@v4
      - name: Package
        run: |
          mkdir -p "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}"
          
          # 复制二进制
          if [ "${{ matrix.target.ext }}" = "exe" ]; then
            cp "minio-${{ matrix.target.os }}-${{ matrix.target.arch }}/minio-${{ matrix.target.os }}-${{ matrix.target.arch }}.exe" \
               "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}/minio.exe"
            cp "launcher-${{ matrix.target.os }}-${{ matrix.target.arch }}/launcher-${{ matrix.target.os }}-${{ matrix.target.arch }}.exe" \
               "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}/minio-yu.exe"
          else
            cp "minio-${{ matrix.target.os }}-${{ matrix.target.arch }}/minio-${{ matrix.target.os }}-${{ matrix.target.arch }}" \
               "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}/minio"
            cp "launcher-${{ matrix.target.os }}-${{ matrix.target.arch }}/launcher-${{ matrix.target.os }}-${{ matrix.target.arch }}" \
               "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}/minio-yu"
            chmod +x "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}/minio"
            chmod +x "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}/minio-yu"
          fi
          
          # 复制文档和配置模板
          cp config.env.example "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}/"
          cp README-BUNDLE.md "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}/README.md"
          cp LICENSE "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}/"
          
          # 打包
          if [ "${{ matrix.target.ext }}" = "exe" ]; then
            zip -r "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}.zip" \
               "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}"
          else
            tar -czf "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}.tar.gz" \
               "minio-yu-${{ matrix.target.os }}-${{ matrix.target.arch }}"
          fi
      - uses: actions/upload-artifact@v4
        with:
          name: package-${{ matrix.target.os }}-${{ matrix.target.arch }}
          path: minio-yu-*.*

  release:
    needs: package
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v4
        with:
          pattern: package-*
          merge-multiple: true
      - uses: softprops/action-gh-release@v1
        with:
          files: minio-yu-*.*
          body: |
            ## MinIO-Yu 开箱即用版本
            
            下载适合您操作系统的包，解压后运行 `minio-yu` 即可。
            
            - **Windows**: minio-yu-windows-amd64.zip
            - **Linux**: minio-yu-linux-amd64.tar.gz
            - **macOS Intel**: minio-yu-darwin-amd64.tar.gz
            - **macOS Apple Silicon**: minio-yu-darwin-arm64.tar.gz
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

---

## 技术栈

| 组件 | 技术选型 | 理由 |
|------|---------|------|
| 语言 | Go 1.24+ | 跨平台，无运行时依赖 |
| 子进程管理 | os/exec | 标准库 |
| 系统服务 | kardianos/service | 跨平台服务注册 |
| 系统托盘 | getlantern/systray | 纯 Go（macOS 需 CGO） |
| Web 框架 | net/http | 标准库 |
| 配置管理 | 自实现 | 兼容 MinIO env 格式 |
| 日志 | 自实现 + io.Writer | 滚动日志 |
| 密码学 | crypto/rand, crypto/subtle | 标准库 |

---

## 默认配置

```env
# MinIO 服务（默认监听 0.0.0.0）
MINIO_ROOT_USER=admin
MINIO_ROOT_PASSWORD=<随机16字符>
MINIO_ADDRESS=0.0.0.0:9000
MINIO_CONSOLE_ADDRESS=0.0.0.0:9001
MINIO_VOLUMES=./data
MINIO_BROWSER=on

# Launcher 管理器（仅本地访问）
YU_MANAGER_ADDRESS=127.0.0.1:7878
YU_AUTO_RESTART=true
YU_LOG_MAX_SIZE=50
YU_LOG_MAX_BACKUPS=5
```

**安全说明**：
- MinIO 服务默认监听 0.0.0.0，便于局域网访问
- Launcher 管理器默认监听 127.0.0.1，防止配置界面暴露到公网
- 首次运行生成随机密码，提示用户保存

---

## 下一步实施

1. **创建 launcher/ 模块** → 初始化 go.mod，定义目录结构
2. **实现配置管理** → config/config.go, wizard.go
3. **实现进程管理** → process/manager.go, logs.go
4. **实现 Web 管理器** → webui/server.go, handlers.go, 嵌入前端资源
5. **实现系统托盘** → tray/tray_*.go（Windows/macOS/Linux）
6. **实现系统服务** → service/service.go
7. **编写 CLI 入口** → main.go
8. **编写构建脚本** → build.sh, package.sh
9. **编写 GitHub Actions** → .github/workflows/release-launcher.yml
10. **本地测试** → 构建并运行，验证启动/配置/重启/日志
11. **文档编写** → README-BUNDLE.md, 更新主 README

是否立即开始实施？
