# MinIO Yu 阶段 3：单 exe 启动器 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 只发一个 `minio-yu.exe`：空目录双击 → 浏览器打开初始化向导 → 填管理员账号等初始值 → 同一个网址进入控制台；在「服务管理」页和托盘里启动 / 停止 / 重启 minio、开关开机自启（Windows 服务）。

**Architecture:** `main.go` 按第一个参数分流：启动器命令进 `internal/yulauncher`，其余（`server` 等）照旧交给 `minio.Main`。启动器把自己（同一个 exe）以 `server` 子命令拉起为 minio 子进程，控制台只监听 `127.0.0.1:<随机端口>`；启动器在唯一网址（默认 9001）上提供嵌入的 Vue 控制台、`/api/launcher/*`，并把 `/api/v1/*`、`/ws/*` 反向代理给子进程。Windows 下子进程放进 Job 对象，启动器被强杀时一并结束。开机自启 = Windows 服务启动类型（自动 / 手动），首次打开时用一次 UAC 安装服务并由服务接管。

**Tech Stack:** Go 1.26、`net/http/httputil.ReverseProxy`、`golang.org/x/sys/windows`（Job 对象、服务启动类型、ShellExecute runas）、`github.com/kardianos/service` v1.3.0、`github.com/getlantern/systray` v1.2.2、`golang.org/x/term`、madmin-go v3（优雅停止）；Vue 3 + Vben + Ant Design Vue 4 + vue-i18n。

**Global Constraints:**
- 规范：`docs/superpowers/specs/2026-11-29-minio-yu-console-launcher-design.md` 第二章、3.4（服务管理 / 配置 / 初始化向导）、第五章 5.1–5.3。
- 用户可见文案走 i18n（`yu.launcher.*`、`yu.setup.*`、`yu.service.*`）；后端错误信息用中文短句。
- 本机 9000/9001 被无关的 NSSM `MinIO` 服务占用，不碰它；本地验证不用 9001。阶段 2 的测试服务器在 9200/9201。
- 构建环境同前：`$env:TEMP=$env:TMP=$env:GOTMPDIR="<repo>\.tmp\build"`、`GOMODCACHE=$env:USERPROFILE\go\pkg\mod`、`GOCACHE=$env:LOCALAPPDATA\go-build`、`GOPROXY=off`、`GOFLAGS=-mod=mod`。新依赖已在本地模块缓存。
- 不提交 `.tmp/`、`dist/`、`run/`、`pkg/yuconsoleassets/dist`、`.claude/`、`launcher/config.env`、`launcher/logs/`。
- 当前终端没有管理员权限：安装服务 / 开机自启的端到端验证需要用户点一次 UAC，放在最后集中做，验证完卸载服务。

**与规范的差异（有意为之）：**
1. **双击不留黑窗**：exe 保持控制台子系统（`minio-yu server`、`service status` 在终端里正常输出）。双击时若控制台只属于本进程，就以 `DETACHED_PROCESS` 重新拉起自己（内部命令 `desktop`）后立即退出，窗口只闪一下；兼容 Windows Terminal（隐藏 conhost 窗口的做法对它无效）。
2. **启动器会话无状态**：`yu_launcher` Cookie = 到期时间 + HMAC（密钥由 root 账号密码派生）。启动器重启、切换到系统服务后会话仍有效；改 root 密码即全部失效；退出登录只清浏览器端 Cookie。
3. **「允许局域网访问」同时作用于 Web 与 S3 地址**（关闭时两者都改为 `127.0.0.1`；用户手填的具体网卡 IP 保持不变）。
4. **子进程设置 `MINIO_BROWSER_REDIRECT_URL` = 唯一网址**：浏览器误访问 S3 端口时跳到 9001，而不是不可达的内部端口；minio 启动日志里显示的控制台地址也随之正确。
5. **端口回退**：初始化模式下 9001 被占用就依次试 9002–9010，再不行用随机端口；向导默认值只给出空闲端口（本机已装 MinIO 的常见情况）。
6. **优雅停止走 admin 接口**：子进程没有控制台（`CREATE_NO_WINDOW`），CTRL_BREAK 送不到，改用 madmin `ServiceStopV2`，10 秒未退出再强杀。
7. **配置预览屏蔽密码**：`ConfigDiffView` 用的 `config.env` 文本里 `MINIO_ROOT_PASSWORD` 显示为 `******`。
8. **提权结果用文件回传**：`service enable --takeover` 把结果写到 `<home>/logs/service-switch.json`，桌面实例据此决定退出还是报错。

---

## 文件结构

**后端（新增，`internal/yulauncher/`）**
- `app.go`：`Main(args) (code int, handled bool)` 命令分流、`--home` / `YU_HOME` 解析、`App`（实现 `web.Backend`）：配置、子进程、Web 入口、运行方式、初始化、保存配置、开机自启、换监听地址、退出。
- `app_windows.go` / `app_other.go`：双击重拉起、桌面会话判断、托盘语言、打开浏览器。
- `cli.go`：`run` / `desktop` / `setup` / `service *` / `version` / `help` 子命令。
- `config/`：从 `launcher/config` 移入。新增键 `YU_WEB_ADDRESS`、`YU_TRASH_RETENTION_DAYS`、`YU_AUDIT_RETENTION_DAYS`；`Migrate()` 旧配置迁移；`ChildEnv()`（过滤 `YU_`、透传两个保留天数、去掉 `MINIO_CONSOLE_ADDRESS`）；`Fields` ↔ 配置键互转；`Preview()`（屏蔽密码的写回预览）；`Create()` 首次写入带注释的模板；修 BOM 判断。
- `process/`：从 `launcher/process` 移入。子进程命令可配置（默认自身 exe + `server`），每次启动挑选内部控制台端口（`ConsoleAddr()`）；`AdminStop`；运行超过 1 分钟后崩溃则重置退避；Windows：`CREATE_NO_WINDOW` + Job 对象（`job_windows.go`）。
- `service/`：kardianos 封装（安装 / 卸载 / 启停 / 状态 / 在服务管理器下运行）；`starttype_windows.go`（低权限查询、修改启动类型）、`starttype_linux.go`（`systemctl is-enabled / enable / disable`）；`elevate_windows.go`（ShellExecute `runas`、等待指定 PID 退出）。
- `setup/`：向导默认值（空闲端口探测、home 可写检查）、请求校验、终端向导（`x/term` 隐藏密码输入）。
- `web/`：`server.go`（监听 / 换监听、路由分发、SPA 与 `/s/<code>`）、`proxy.go`（反向代理、登录拦截、503）、`session.go`（HMAC 会话）、`api.go`（`/api/launcher/*`）、`limiter.go`（登录失败限流）。
- `tray/`：`tray_windows.go`（systray 菜单）、`tray_other.go`（空实现）、`icon.ico`（由 `web-console/public/logo.png` 生成 16/24/32/48/64）。
- `internal/yunet/lanip.go`：`PickLANIP` / `PrimaryLANIP`（从 `cmd/yu-storage-shares.go` 移出，cmd 与启动器共用）。

**后端（修改 / 删除）**
- `main.go`：先问 `yulauncher.Main`，未处理再 `minio.Main`。
- `pkg/yuconsoleassets/assets.go`：新增 `Handler()`（SPA 回落 + `/s/<code>` 跳转），`cmd/yu-console-middleware.go` 与启动器共用。
- `go.mod` / `go.sum`：加入 systray、kardianos/service 及其间接依赖。
- 删除 `launcher/` 下的源码与 `go.mod` / `go.sum`（本地 `launcher/config.env`、`launcher/logs/` 不动）。

**前端（`web-console/src`）**
- `api/launcher.ts`：独立 axios 实例（baseURL `/api/launcher`）与全部接口类型。
- `enums/roleEnum.ts`：新增 `LAUNCHER`（持有启动器会话，即 root）。
- `api/sys/user.ts`：登录遇 503（minio 未运行）改走 `/api/launcher/login`；`getUserInfo` 合并 whoami 与 `/api/launcher/status`，minio 未运行时进入「仅服务管理」模式（`homePath=/system/service`）。
- `api/http.ts`：503 `minio_down` 统一提示（节流）。
- `router/guard/permissionGuard.ts`：首次导航前 `ping` 一次；未初始化强制 `/setup`，已初始化访问 `/setup` 回登录页。
- `router/routes/basic.ts`：`SETUP_ROUTE`（`/setup`，免登录、不进布局）。
- `router/routes/modules/system.ts`：新增「服务管理」`/system/service`（`LAUNCHER`），配置页对 `ADMIN` 或 `LAUNCHER` 可见。
- `views/setup/index.vue`：初始化向导。
- `views/system/service/index.vue`：状态条 + 启停重启 + 开机自启 + 实时日志（`LogViewer`，SSE）。
- `views/system/config/index.vue`：上半部 `config.env` 表单（`StickySaveBar` + `ConfigDiffView` + 保存并重启），下半部保留 MinIO 运行时配置（需要 `ADMIN` 且 minio 运行）。
- `locales/lang/{zh_CN,en}/yu.json`、`routes/yu.json`：新增文案。
- `vite.config.ts`：开发代理默认改为 `http://127.0.0.1:9001`（仍可用 `VITE_PROXY_TARGET` 覆盖）。

---

## 接口约定（前后端共同遵守）

`/api/launcher/*`，JSON；错误体 `{error, code?}`。

| 方法 | 路径 | 鉴权 | 请求 | 响应 |
| --- | --- | --- | --- | --- |
| GET | `/ping` | 无 | | `{app:"minio-yu", initialized, version, mode}`，`mode` ∈ `desktop`/`foreground`/`service` |
| GET | `/setup/defaults` | 回环 + 未初始化 | | `{user, volumes, volumes_resolved, web_port, s3_port, lan, autostart, home, home_writable, service_supported}` |
| POST | `/setup` | 回环 + 未初始化 | `{user, password, volumes, web_port, s3_port, lan, autostart}` | `{web_port, switching, switch_error}`；校验失败 400 `{error, field}` |
| POST | `/login` | 无（限流） | `{accessKey, secretKey}` | 204 + `yu_launcher` Cookie；401 / 429 |
| POST | `/logout` | 无 | | 204，清 Cookie |
| GET | `/status` | 会话 | | 见下 |
| POST | `/start` `/stop` `/restart` | 会话 | | `{status}`；`/restart` 额外 `{web_port}`（Web 地址变了会换监听） |
| PUT | `/autostart` | 会话 | `{enabled}` | `{autostart, switching}`；UAC 被拒 409 `{code:"elevation_cancelled"}` |
| GET | `/config` | 会话 | | `{fields, raw, home}` |
| PUT | `/config?dry_run=1` | 会话 | `{fields}` | `{raw}`（预览，不保存） |
| PUT | `/config` | 会话 | `{fields}` | `{restart_required, changed:[字段名]}`；校验失败 400 `{error, field}` |
| GET | `/logs` | 会话 | | SSE：先推最近 500 行，之后实时；事件 `data: <一行>` |

`status`：`{state, pid, started_at, uptime_sec, restarts, last_error, version, mode, web_url, s3_url, lan_ip, autostart, service_installed, service_supported, switching, switch_error, home}`；`state` ∈ `running`/`starting`/`stopping`/`stopped`/`failed`。

`fields`：`{web_port, s3_port, lan, volumes, auto_restart, open_browser, trash_retention_days, audit_retention_days, log_max_mb}`。

代理与拦截：
- 未初始化：`/api/v1/*` 返回 503 `{code:"not_initialized"}`。minio 未运行或启动中：503 `{code:"minio_down"}`。
- `POST /api/v1/login`：转发；上游 2xx 且凭证等于 root 时追加 `yu_launcher` Cookie。`POST /api/v1/logout`：总是清 `yu_launcher`；minio 运行时转发，否则直接 200。
- 转发时用 `Rewrite` + `SetXForwarded()`（入站 `X-Forwarded-*` 被丢弃，客户端无法伪造 IP），保留原始 `Host`。

---

### Task 1：配置包（TDD）

**Files:** Create `internal/yulauncher/config/{config.go,create.go,validate.go,fields.go,config_test.go}`

- [ ] 写测试：BOM 文件解析；`Migrate`（`MINIO_CONSOLE_ADDRESS=0.0.0.0:9001` + `YU_MANAGER_ADDRESS` → `YU_WEB_ADDRESS=0.0.0.0:9001`、管理器行删除、控制台行变注释，其余注释与顺序不变，第二次调用无改动）；`ChildEnv`（过滤 `YU_`、保留两个天数键、去掉 `MINIO_CONSOLE_ADDRESS`、相对 `MINIO_VOLUMES` 按 home 解析）；`Fields` 往返（`lan=false` → 两个地址改 `127.0.0.1`；具体 IP 保留）；`Validate`（端口相同、端口越界、用户名过短、密码过短、天数非正）；`Preview` 屏蔽密码且不落盘；`Create` 生成的文件能被 `Load` 读回。
- [ ] 跑测试确认失败 → 移植并实现 → 测试通过。

### Task 2：进程管理（TDD）

**Files:** Create `internal/yulauncher/process/{manager.go,logs.go,proc_windows.go,proc_unix.go,job_windows.go,job_other.go,manager_test.go,job_windows_test.go}`

- [ ] 写测试（测试二进制自身充当子进程，`YU_TEST_CHILD=sleep|crash|exit0`）：启动 → running（无健康检查地址时立即 running）→ Stop → stopped；崩溃自动重启并计数；`AutoRestart=false` 时崩溃 → failed；`ConsoleAddr()` 每次启动是空闲的回环端口并写进子进程环境；`AdminStop` 成功时不强杀；Windows：Job 关闭后子进程随之结束。
- [ ] 实现：`Options.Command func() (path string, args []string)`、`Options.Env func(consoleAddr string) ([]string, error)`；`spawnLocked` 挑端口；`wait` 中运行超过 1 分钟则重置退避；`afterStart` 在 Windows 上加入 Job。
- [ ] 测试通过（含 `-race` 跑一次 process 包）。

### Task 3：系统服务与提权（TDD + 手工）

**Files:** Create `internal/yulauncher/service/{service.go,starttype_windows.go,starttype_linux.go,starttype_other.go,elevate_windows.go,elevate_other.go,service_test.go}`

- [ ] 测试：服务参数为 `run --service --home <home>`、工作目录为 home；`ParseStartType`；Windows 上对不存在的服务名 `Installed()` 为 false、`Autostart()` 返回未安装；只读查询内置 `EventLog` 服务启动类型为自动。
- [ ] 实现：`Manager{Exe, Home}` 的 `Install(auto)`、`Uninstall`、`Start`、`Stop`、`Restart`、`Status() (installed, running)`、`Autostart()`、`SetAutostart(bool)`、`Run(fn)`；Windows 查询用 `SC_MANAGER_CONNECT` + `SERVICE_QUERY_CONFIG`（无需管理员），修改用 `SERVICE_CHANGE_CONFIG`；`RunElevated(exe, args, dir)`（`ShellExecute runas`，用户取消返回 `ErrElevationCancelled`）；`WaitPID(pid, timeout)`。
- [ ] 测试通过。

### Task 4：Web 入口（TDD）

**Files:** Create `internal/yulauncher/web/{server.go,proxy.go,session.go,api.go,limiter.go,web_test.go}`；Modify `pkg/yuconsoleassets/assets.go`、`cmd/yu-console-middleware.go`

- [ ] 写测试（假 `Backend` + `httptest` 上游）：路由分发（`/` 与前端路由回落 index.html、`/assets/*` 长缓存、`/s/<code>` 302、非法分享码 404）；未初始化时 `/api/v1/*` 503 `not_initialized`、`/setup*` 只接受回环（非回环 403）；已初始化时 `/setup*` 409；minio 未运行 503 `minio_down`；代理带 `X-Forwarded-For` 且丢弃客户端伪造值、保留 Host、流式透传；`/api/v1/login` 成功且为 root → 有 `yu_launcher`，非 root 或失败 → 无；`/api/v1/logout` 清 Cookie；会话 Cookie 篡改 / 过期 / 改密码后失效；`/api/launcher/status` 无会话 401；`/login` 连续失败 10 次 429；`/logs` SSE 先推最近行；`/config?dry_run=1` 不调用保存。
- [ ] 实现；`yuconsoleassets.Handler()` 替换 `cmd` 里的 `yuSPAHandler` 与分享跳转（cmd 现有测试保持通过）。
- [ ] 测试通过。

### Task 5：初始化、应用主流程、托盘、命令分流（TDD + 手工）

**Files:** Create `internal/yulauncher/{app.go,app_windows.go,app_other.go,cli.go,app_test.go}`、`setup/{setup.go,terminal.go,setup_test.go}`、`tray/{tray_windows.go,tray_other.go,icon.ico}`、`internal/yunet/{lanip.go,lanip_test.go}`；Modify `main.go`、`cmd/yu-storage-shares.go`（改用 `yunet`）、`go.mod`、`go.sum`；Delete `launcher/` 源码

- [ ] 写测试：命令分流（无参数 / `run` / `desktop` / `setup` / `service x` / `version` / `help` 由启动器处理，`server` 等不处理）；home 解析优先级（`--home` > `YU_HOME` > exe 目录）；`setup.Validate`（字段错误带 `field`、端口被占、端口相同、数据目录不可写、home 不可写）；`setup.Defaults` 跳过被占端口；`App.Setup` 写出配置并启动子进程（假进程）；`App.SaveFields` 返回 `restart_required`；`App.webAddrChanged`。
- [ ] 实现 `App`：`Run(ctx)`（无配置进初始化模式：只听回环、端口回退、打开 `/#/setup`；有配置则迁移、启动 minio、监听 `YU_WEB_ADDRESS`）、单实例（ping 到 `app=minio-yu` 则打开浏览器退出）、`Setup`、`SaveFields`、`Restart`（必要时换监听）、`SetAutostart`（服务模式直接改启动类型；桌面模式 `runas service enable --takeover <pid> --home <home>`，轮询 `service-switch.json`，成功则停 minio、关 Web、退出）、日志（`logs/minio.log` 与 `logs/launcher.log`）。
- [ ] 实现命令：`run [--service]`、`desktop`、`setup`（终端向导）、`service install|uninstall|start|stop|restart|status|enable|disable [--takeover pid]`、`version`、`help`。
- [ ] 托盘：打开控制台、启动 / 停止 / 重启（按状态启用 / 禁用）、开机自启（勾选）、退出；中文 / 英文按系统界面语言；每 2 秒刷新。
- [ ] 合并依赖、删除 `launcher/` 源码，`go build ./...`、`go vet ./internal/yulauncher/...`，全部测试通过，`gofmt`（LF 规范化后检查）。

### Task 6：前端接口层、角色、登录与路由

**Files:** Create `web-console/src/api/launcher.ts`；Modify `enums/roleEnum.ts`、`api/sys/user.ts`、`api/http.ts`、`router/guard/permissionGuard.ts`、`router/routes/basic.ts`、`router/routes/index.ts`、`router/routes/modules/system.ts`、`store/modules/user.ts`（`homePath`）、`vite.config.ts`、语言包

- [ ] 实现上面「前端」列出的改动；`vue-tsc` 不新增错误。

### Task 7：初始化向导页

**Files:** Create `web-console/src/views/setup/index.vue`

- [ ] 单卡片表单（跟随主题与语言，右上角主题 / 语言切换）：管理员账号、密码两次（强度提示）、数据目录（显示解析后的绝对路径）、Web 端口、S3 端口、允许局域网访问、开机自启（说明会弹 UAC）；home 不可写时整页提示把 exe 移到固定目录；提交后显示进度（写配置 → 启动服务 → 跳转），`switching` 时显示「正在切换到系统服务」并轮询 ping；端口变化时跳到新端口的登录页。

### Task 8：服务管理页与配置页

**Files:** Create `web-console/src/views/system/service/index.vue`；Modify `web-console/src/views/system/config/index.vue`

- [ ] 服务管理：状态条（状态点、运行时长、PID、版本、Web / S3 地址可复制、运行方式、重启次数、最近错误），启动 / 停止 / 重启（停止二次确认），开机自启开关（桌面模式打开时提示 UAC 与切换过程；切换中遮罩 + 轮询 ping，恢复后刷新），实时日志 `LogViewer`（SSE，断线重连，最多 2000 行）。每 3 秒刷新状态。
- [ ] 配置页上半部：表单（Web 端口、S3 端口、局域网访问、数据目录、自动重启、启动时打开浏览器、回收站保留天数、操作记录保留天数、日志滚动大小），有改动出现 `StickySaveBar`；保存弹窗内 `ConfigDiffView`（dry_run 预览），可「保存」或「保存并重启」；改了数据目录提示不会迁移已有数据；Web 端口变化后跳到新端口。下半部保留 MinIO 运行时配置（仅 `ADMIN` 且 minio 运行时显示）。

### Task 9：构建与端到端验证

- [ ] `pnpm build:embed` → `go build -trimpath -ldflags "-X github.com/minio/minio/internal/yulauncher.Version=<ver>" -o dist\local\minio-yu.exe .`
- [ ] 接口冒烟（`.tmp/e2e/launcher-smoke.cjs`）：空目录运行 `minio-yu.exe run --home <空目录>` → ping 未初始化 → defaults 跳过被占端口 → 非法提交 400 → 正确提交 → 换监听 → 代理登录拿到两种 Cookie → 存储接口上传 / 下载经代理可用 → stop 后 `/api/v1/*` 503、launcher 登录可用 → start / restart → 改配置 dry_run / 保存 → 再次运行同一 home 时单实例检测生效。
- [ ] 浏览器（Playwright）：向导页（四套主题抽查、中英文）→ 登录 → 服务管理页停 / 启 / 日志 → 配置页保存预览 → 存储页上传下载；截图存 `.tmp/e2e/shots/40-*.png`。
- [ ] 双击模式：`Start-Process minio-yu.exe`（无参数）→ 控制台窗口消失、托盘出现、浏览器打开向导（截图托盘菜单）。
- [ ] 需要用户点 UAC：开机自启打开 → 服务安装为自动并接管 → ping `mode=service` → 关闭 → 启动类型手动 → `service uninstall` 清理。
- [ ] 提交。
