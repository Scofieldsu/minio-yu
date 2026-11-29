# MinIO Yu 阶段 4：快捷脚本、桌面面板、构建发布与 CI 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 下载源码的用户双击 `scripts\yu.bat`（或桌面快捷方式打开的按钮面板）即可完成环境检查、构建、运行、系统服务管理与日常维护；维护者用一条命令生成 Windows / Linux 发布物，推送 `v*` tag 时 CI 自动生成草稿 Release。

**Architecture:** 构建逻辑集中在 `scripts/build-release.ps1` / `build-release.sh`（前端源码哈希没变就跳过前端构建，Windows 产物带图标与版本信息资源），菜单脚本 `yu.ps1` / `yu.sh` 与 CI 都调用它们。菜单的每一项都对应一个非交互动作 `-Run <动作>`，桌面面板 `yu-panel.ps1` 只是这些动作的按钮外壳。服务相关动作调用 exe 自带的 `service *` 子命令，脚本只负责提权和展示结果。

**Tech Stack:** Windows PowerShell 5.1（脚本须兼容，Pester 3.4 测试）、WinForms、bash、Go 1.26（`github.com/akavel/rsrc` v0.10.2 生成 `.syso`）、pnpm 9、GitHub Actions。

## Global Constraints

- 规范：`docs/superpowers/specs/2026-11-29-minio-yu-console-launcher-design.md` 第 5.4 节、第六章、第七章阶段 4（完成标志：菜单每一项实际跑通，生成发布物）。
- `scripts/yu.bat` 纯 ASCII、CRLF；不预先提权，参数原样透传给 `yu.ps1`，失败时保留窗口。
- `.ps1` 含中文，必须存为 **UTF-8 带 BOM**（Windows PowerShell 5.1 把无 BOM 文件按 GBK 读）；`.sh` 必须 LF。
- 菜单编号与规范第六章一致：环境 1–2、构建 3–5、运行 6–8、服务 S（s/p/r/v/i/u/a）、维护 9–13、0 退出。
- `-Run` 动作名与规范一致：`CheckEnv InstallDeps BuildWeb BuildExe Release Run Dev Open ServiceStart ServiceStop ServiceRestart ServiceStatus ServiceInstall ServiceUninstall AutostartOn AutostartOff Logs ResetPassword Backup Update Shortcut`。跑完即退，返回退出码（0 成功）。
- 日志：`scripts/logs/yu-<yyyyMMdd-HHmmss>.log`；运行目录默认仓库下 `run/`（`--home`），构建产物 `dist/local/`。
- 发布物：`dist/<版本>/minio-yu-<版本>-windows-amd64.exe`、`minio-yu-<版本>-linux-amd64.tar.gz`（二进制 + README，含 systemd 说明）、`SHA256SUMS.txt`。
- 构建参数：`-Version <版本>`；`-Quick` 只编本机平台到 `dist/local/`；`-Force` 强制重建前端。
- 本机 9000/9001 被无关的 NSSM `MinIO` 服务占用，不碰它；验证用 `.tmp/e2e/scripts-home`，端口 9251（Web）/ 9250（S3）。
- 构建环境同前：`TEMP/TMP/GOTMPDIR=<repo>\.tmp\build`、`GOPROXY=off`、`GOFLAGS=-mod=mod`；新依赖只能用本地模块缓存里已有的版本。
- 不提交 `.tmp/`、`dist/`、`run/`、`scripts/logs/`、`*.syso`、`pkg/yuconsoleassets/dist`、`.claude/`、`launcher/config.env`。
- 当前终端无管理员权限：服务类动作的端到端验证集中在一个提权批次里做（用户点一次 UAC），另外单独验证一次脚本自身的提权路径；验证完卸载服务。

**与规范的差异（有意为之）：**
1. **新增 `minio-yu passwd [--home 目录]`**：菜单「重置管理员密码」与 `yu.sh` 共用，校验规则与向导一致。若有桌面 / 前台实例在用这个目录则拒绝（实例内存里的旧配置会在下次保存时覆盖新密码）；系统服务在运行时写入后提示重启服务。
2. **网页「退出程序」按钮**（仅桌面模式）：本机实测系统会拒绝托盘图标，此时用户只能用任务管理器结束桌面实例。新增 `POST /api/launcher/quit`。
3. **构建脚本多三个参数**：`-WebOnly`（菜单「构建前端」）、`-SkipWeb`（CI 用下载好的前端产物）、`-Targets windows,linux`（CI 每个任务只编自己的平台）。
4. **前台运行 / 开发模式后端在新窗口里运行**：菜单不被占住，可以同时打开控制台、看日志。exe 用 `cmd /c start` 拉起（CreateProcess），不用 `Start-Process`：本机对未签名 exe 走 ShellExecute 会先弹「打开文件 - 安全警告」。
5. **面板自己提权**：服务类按钮由面板进程直接以管理员身份运行 `yu.ps1 -Run ...`。面板是前台窗口，UAC 才会直接弹到最前（隐藏的子进程去提权只会在任务栏闪）。
6. **「启动服务」在未安装时先安装**：`service install`（会设为自动并启动）后再 `service disable` 改回手动，开机自启仍由 `a` 单独控制。
7. **看日志用自带的 tail 循环**（按 Q 返回菜单）：`Get-Content -Wait` 只能 Ctrl+C 退出，会把整个菜单一起结束。
8. **前端哈希的文件集合**：仓库内用 `git ls-files -co --exclude-standard web-console`（自动排除 `node_modules`、`dist` 等被忽略的文件），没有 git 时按目录遍历并排除同名目录。
9. **`scripts/` 下的行尾由 `.gitattributes` 固定**：`*.sh` LF、`*.bat` / `*.ps1` CRLF（仓库 `core.autocrlf=true`，否则 Git Bash 跑不了 CRLF 的 `.sh`）。

---

## 文件结构

**Go**
- `internal/yulauncher/passwd.go`：`ResetPassword(home, password string, probe InstanceProbe) (PasswdResult, error)`；`cli.go` 增加 `passwd` 子命令、`readSecret` 抽成函数供 `setup` / `passwd` 共用。
- `internal/yulauncher/web/server.go`：`Backend` 增加 `Quit() error`；`web/api.go` 增加 `/quit`；`backend.go`：`App.Quit`。
- `scripts/winres/main.go`、`versioninfo.go`、`versioninfo_test.go`：生成 `rsrc_windows_amd64.syso`（图标、清单、版本信息）。`go.mod` 加入 `github.com/akavel/rsrc v0.10.2`。

**前端**
- `web-console/src/api/launcher.ts`：`quitLauncher()`。
- `web-console/src/views/system/service/index.vue`：桌面模式显示「退出程序」，退出后整页显示结果。
- `web-console/src/locales/lang/{zh_CN,en}/yu.json`：`yu.service.quit*`。

**脚本**
- `scripts/build-release.ps1`（新）/ `scripts/build-release.sh`（重写）：前端哈希与跳过、`.syso`、`go build`、发布物、校验和、被占用 exe 的替换。
- `scripts/yu.bat`、`scripts/yu.ps1`：菜单与 `-Run` 动作。`yu.ps1` 被点源（`. yu.ps1`）时只定义函数、不进菜单，供测试。
- `scripts/yu-panel.ps1`：WinForms 按钮面板。
- `scripts/yu.sh`：Linux 菜单。
- `scripts/tests/build-release.Tests.ps1`、`scripts/tests/yu.Tests.ps1`：Pester 3.4。
- `.gitattributes`（新）、`.gitignore`（加 `scripts/logs/`）。

**CI 与文档**
- `.github/workflows/release.yml`（重写）。
- `docs/release-workflow.md`（重写）、`docs/launcher-design.md`（改为现行设计概要）、`README.md`（顶部加 MinIO Yu 快速开始）。

---

### Task 1：`minio-yu passwd`

**Files:** Create `internal/yulauncher/passwd.go`、`internal/yulauncher/passwd_test.go`；Modify `internal/yulauncher/cli.go`

**Interfaces:**
- Produces：`type InstanceProbe func(webAddr string) (mode string, running bool)`；`type PasswdResult struct{ ServiceRunning bool }`；`func ResetPassword(home, password string, probe InstanceProbe) (PasswdResult, error)`；CLI `minio-yu passwd [--home 目录]`（交互输入两次；stdin 非终端时按行读取，便于脚本与测试）。

- [ ] 写失败的测试：未初始化报错；密码不合规报错且文件不变；`probe` 返回 `desktop`/`foreground` 运行中时报错且文件不变；未运行时写入成功（重新 `config.Load` 读到新密码，其他行与注释不变）；`service` 运行中时写入成功且 `ServiceRunning=true`。
- [ ] 运行 `go test ./internal/yulauncher/ -run TestResetPassword`，确认失败（未定义）。
- [ ] 实现：`config.Load` → `config.ValidatePassword` → `probe(cfg.Get(config.KeyWebAddress))` → `cfg.Update({MINIO_ROOT_PASSWORD: p})`。默认 probe 复用单实例检测用的 ping（回环地址 + `/api/launcher/ping`，取 `mode`）。
- [ ] CLI：`passwd` 加入 `IsLauncherCommand`、`Main`、`usage`；两次输入不一致报错；成功后输出「已更新管理员密码」，系统服务在运行时提示「请重启系统服务使新密码生效：minio-yu service restart --home <目录>（需管理员）」，否则「下次启动时生效」。
- [ ] 测试通过；`go vet`（Windows / Linux）；提交 `feat(launcher): passwd command to reset the admin password`。

### Task 2：桌面模式「退出程序」

**Files:** Modify `internal/yulauncher/web/server.go`、`web/api.go`、`web/api_test.go`（假后端）、`internal/yulauncher/backend.go`；前端 `api/launcher.ts`、`views/system/service/index.vue`、两份 `yu.json`

**Interfaces:**
- Produces：`POST /api/launcher/quit`（会话 + JSON + 同源），成功 `{ok:true}`；非桌面模式 409 `{code:"not_desktop"}`。`App.Quit()`：响应写出后约 300ms 调 `RequestQuit()`。前端 `quitLauncher(): Promise<void>`。

- [ ] 写失败的测试：无会话 401；无 JSON 415；非桌面模式 409；桌面模式 200 且假后端的 `Quit` 被调用。
- [ ] 实现后端；测试通过。
- [ ] 前端：服务管理页 `status.mode === 'desktop'` 时在操作区显示「退出程序」（危险样式，二次确认「退出后网页将无法访问，需重新双击 minio-yu.exe 启动」）；成功后整页换成 `a-result`「程序已退出」+ 提示「可关闭此页面；再次双击 minio-yu.exe 即可启动」。文案 `yu.service.quit / quitConfirm / quitConfirmDesc / quitDone / quitDoneHint` 中英文。
- [ ] `vue-tsc`（改动文件无新增错误）、eslint；浏览器里对桌面实例点一次退出，确认进程结束、页面显示结果；提交 `feat(launcher): quit the desktop instance from the service page`。

### Task 3：Windows 图标与版本信息资源

**Files:** Create `scripts/winres/main.go`、`scripts/winres/versioninfo.go`、`scripts/winres/versioninfo_test.go`；Modify `go.mod` / `go.sum`

**Interfaces:**
- Produces：`go run ./scripts/winres -version <版本> -out rsrc_windows_amd64.syso`（默认图标 `internal/yulauncher/tray/icon.ico`）。`func numericVersion(v string) [4]uint16`（`v1.2.3` → 1.2.3.0，`v1.2.3-rc.1` → 1.2.3.0，无法解析 → 0.0.0.0）；`func versionInfo(fields VersionFields) []byte`（`VS_VERSIONINFO` 二进制）。

- [ ] 写失败的测试：`numericVersion` 各种输入；`versionInfo` 结果首个 WORD 等于总长度、含 UTF-16 的 `VS_VERSION_INFO` 与 `FileDescription`、`VS_FIXEDFILEINFO` 签名 `0xFEEF04BD` 位于 4 字节对齐处、文件版本字段与 `numericVersion` 一致。
- [ ] 实现：`coff.NewRSRC()`；图标按 rsrc 的做法拆成 `RT_ICON` + `RT_GROUP_ICON`；清单（`asInvoker`、PerMonitorV2、Common Controls v6、Win10/11 supportedOS）`RT_MANIFEST` id 1；版本信息 `RT_VERSION` id 1（CompanyName/ProductName「MinIO Yu」、FileDescription「MinIO Yu 文件存储」、OriginalFilename「minio-yu.exe」、LegalCopyright「GNU AGPLv3」、FileVersion/ProductVersion = 版本字符串）。`go get github.com/akavel/rsrc@v0.10.2`（离线缓存）。
- [ ] 测试通过；生成 syso 并构建 exe，`(Get-Item exe).VersionInfo` 显示上述字段，`[Drawing.Icon]::ExtractAssociatedIcon` 取到图标；提交 `build: icon and version resources for the Windows exe`。

### Task 4：`build-release.ps1`

**Files:** Create `scripts/build-release.ps1`、`scripts/tests/build-release.Tests.ps1`、`.gitattributes`；Modify `.gitignore`

**Interfaces:**
- Produces（点源可用的函数）：`Get-WebSourceHash -WebDir <dir>` → 小写十六进制；`Invoke-WebBuild [-Force]` → `$true` 表示实际构建了；`Invoke-ExeBuild -GOOS -GOARCH -Out -Version`（Windows 目标先生成 syso）；`Move-LockedFile -Path`（目标被运行中的进程占用时改名为 `.old`）。参数：`-Version`、`-Quick`、`-Force`、`-WebOnly`、`-SkipWeb`、`-Targets`。
- 哈希算法（`.sh` 必须一致）：文件集合按相对路径（`/` 分隔）序数排序，每个文件一行 `<sha256>  <相对路径>\n`，再对全部行求 SHA256。结果写入 `pkg/yuconsoleassets/dist/.build-hash`。
- 版本默认值：`dev-<短提交号>`，有未提交改动加 `-dirty`。

- [ ] 写失败的 Pester 测试：同一目录两次哈希一致；改一个文件内容哈希变化；`node_modules`、`dist` 下的文件不影响哈希；`Move-LockedFile` 对以 `FileShare.Delete` 打开（模拟运行中的 exe）的文件能改名让位。
- [ ] 实现；测试通过（`Invoke-Pester scripts/tests/build-release.Tests.ps1`）。
- [ ] 实测：`-Quick`（前端未变，跳过前端，生成 `dist/local/minio-yu.exe`）；`-Quick -Force`（重建前端）；`-Version v0.4.0-test`（windows exe + linux tar.gz + SHA256SUMS）。`.gitattributes`、`.gitignore`；提交 `build: build-release.ps1 with frontend skip and single-exe release`。

### Task 5：`build-release.sh`

**Files:** Modify（重写）`scripts/build-release.sh`

- [ ] 重写为与 ps1 相同的流程与参数（`--version --quick --force --web-only --skip-web --targets`）；Linux 打包 tar.gz（二进制 + README，含 systemd 说明）；`sha256sum` 生成校验和。
- [ ] `bash -n`；在 Git Bash 中对同一工作区比较 `.sh` 与 `.ps1` 计算的前端哈希一致；Git Bash 下跑一次发布构建，产物与 ps1 版同名同结构；提交 `build: rewrite build-release.sh for the single exe`。

### Task 6：`yu.bat` + `yu.ps1`

**Files:** Create `scripts/yu.bat`、`scripts/yu.ps1`、`scripts/tests/yu.Tests.ps1`

**Interfaces:**
- Consumes：`build-release.ps1`（Task 4）、`minio-yu passwd`（Task 1）、`service *` 子命令。
- Produces：`yu.ps1 [-Run <动作>] [-Home <目录>] [-Exe <路径>] [-ShortcutDir <目录>] [-LogFile <路径>]`；点源可用的函数 `Read-EnvFile`、`Get-LocalUrl`、`Get-InstanceInfo`（ping，返回 `mode/initialized` 或 `$null`）、`Test-Admin`、`Invoke-Elevated`。

- [ ] 写失败的 Pester 测试：`Read-EnvFile`（注释、引号、空行、BOM）；`Get-LocalUrl`（`0.0.0.0:9001` → `http://127.0.0.1:9001`，`192.168.1.5:9001` 保持，缺省 9001）；动作名解析（菜单键 → `-Run` 动作）；点源不进菜单。
- [ ] 实现 `yu.bat`（ASCII，`%~dp0yu.ps1`，`-ExecutionPolicy Bypass`，失败 `pause`）。
- [ ] 实现 `yu.ps1`：UTF-8 输出、日志、分组菜单（✓ / ✗ 结果）、各动作：
  - `CheckEnv`：Go ≥ 1.24、Node ≥ 18.12、pnpm ≥ 9.0.2、Git、前端依赖已安装、exe 已构建、Web/S3 端口（取配置或默认值，被占用时显示进程名）、磁盘剩余 ≥ 2 GB、系统服务状态（信息项）。
  - `InstallDeps`：缺 Go / Node 时 `winget install -e --id GoLang.Go / OpenJS.NodeJS.LTS` 并刷新 PATH；缺 pnpm 时 `npm install -g pnpm@9`；`pnpm install --frozen-lockfile`。
  - `BuildWeb` / `BuildExe` / `Release`：调用 `build-release.ps1`（`-WebOnly` / `-Quick` / 询问版本号）。
  - `Run`：未构建先构建；`cmd /c start` 在新窗口运行 `minio-yu run --home`，等到 ping 通（或初始化模式的网址出现）再返回。
  - `Dev`：新窗口跑后端，等 ping 通后在当前窗口 `pnpm dev`（`VITE_PROXY_TARGET` = 后端 Web 地址）。
  - `Open`：按配置打开网址，实例未运行时提示。
  - 服务类：`ServiceStatus` 不提权；其余非管理员时 `Invoke-Elevated` 以管理员运行自身同一动作（`-Wait`，回显子进程日志，传递退出码）。`ServiceStart` 未安装时先 `install` 再 `disable`；已有桌面 / 前台实例占用同一目录时拒绝启动服务。
  - `Logs`：tail `logs/minio.log`（交互模式可选 `launcher.log`），按 Q 返回。
  - `ResetPassword`：`minio-yu passwd --home`；系统服务在运行时提权重启服务。
  - `Backup`：`config.env` 复制到 `<home>/backup/config-<时间>.env`。
  - `Update`：无上游分支时明确报错；`git pull --ff-only`；有更新才重新构建（`-Quick`）。
  - `Shortcut`：桌面快捷方式「MinIO Yu」→ `powershell -STA -WindowStyle Hidden -File yu-panel.ps1`，图标取仓库内 `icon.ico`；已存在且一致则跳过（`-ShortcutDir` 供测试）。
- [ ] Pester 通过；提交 `feat(scripts): yu.bat / yu.ps1 menu with -Run actions`。

### Task 7：桌面面板 `yu-panel.ps1`

**Files:** Create `scripts/yu-panel.ps1`

- [ ] 实现：无边框可拖动窗口，配色取 kit 晴空（`web-console/src/design/themes/sky.less` 的主色）；顶部状态行每 3 秒 ping 一次（运行中 / 已停止 / 初始化中 + 网址 + 运行方式）；按钮：启动服务、停止服务、重启服务、打开控制台、构建并运行、打开完整菜单；执行中显示「正在执行…」，结束显示 ✓ / ✗ 与退出码、失败时可点开日志。服务类按钮由面板直接 `Start-Process -Verb RunAs`。
- [ ] 截图检查外观；用 UI Automation 点「打开控制台」「构建并运行」验证结果提示；提交 `feat(scripts): desktop panel`。

### Task 8：`yu.sh`

**Files:** Create `scripts/yu.sh`

- [ ] 实现与 Windows 版编号一致的菜单（去掉 13 桌面快捷方式）；`-Run` 同名动作；服务类用 `sudo <exe> service ...`（systemd）；`InstallDeps` 检测包管理器给出安装命令、pnpm 走 npm、`pnpm install`；`Open` 用 `xdg-open`（无则打印网址）。
- [ ] `bash -n`；Git Bash 下跑 `CheckEnv`、`BuildExe`、`Backup`、`Open`（systemd 相关在 Linux 上验证，本机无 WSL，记录为待验证）；提交 `feat(scripts): yu.sh menu for Linux`。

### Task 9：CI `release.yml`

**Files:** Modify（重写）`.github/workflows/release.yml`

- [ ] 任务：`web`（pnpm 9、Node 20，`pnpm build:embed`，上传 `pkg/yuconsoleassets/dist`）→ `windows`（下载前端；`build-release.ps1 -Version $v -SkipWeb -Targets windows`；`minio-yu.exe version`；`go test ./internal/yulauncher/...`）与 `linux`（下载前端；`build-release.sh --version $v --skip-web --targets linux`；`bash -n scripts/*.sh`；`scripts/yu.sh -Run CheckEnv`；`go test ./internal/yulauncher/...`）→ `release`（合并产物、重新生成 `SHA256SUMS.txt`、草稿 Release）。触发：`v*` tag 与手动（输入版本号）。
- [ ] 用 `web-console/node_modules` 里的 YAML 解析器检查语法；提交 `ci: release workflow for the single exe`（推送与实际运行需用户确认）。

### Task 10：文档

**Files:** Modify `docs/release-workflow.md`、`docs/launcher-design.md`、`README.md`

- [ ] `release-workflow.md`：构建要求、`build-release` 参数与产物、CI 流程、发布清单、验收步骤。
- [ ] `launcher-design.md`：现行单 exe 设计概要（命令、运行方式、目录、开机自启），指向规范。
- [ ] `README.md` 顶部：下载 exe 快速开始；源码用户 `scripts\yu.bat` / `scripts/yu.sh`；提交 `docs: single-exe release workflow and quick start`。

### Task 11：端到端验收

- [ ] `yu.ps1` 菜单每一项、每个 `-Run` 动作在 `.tmp/e2e/scripts-home`（端口 9251/9250）实际执行一遍，记录结果；服务类动作在一个提权批次内顺序执行（用户点一次 UAC），再单独验证一次非管理员下的自动提权（用户再点一次）。
- [ ] 面板按钮、桌面快捷方式（写到临时目录）验证。
- [ ] 发布物：exe 版本信息与图标、tar.gz 内容、校验和。
- [ ] 卸载测试服务（`sc query minio-yu` → 1060），清理临时文件，提交收尾修复。
