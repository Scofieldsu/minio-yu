# MinIO Yu 构建与发布

MinIO Yu 整个服务就是一个程序：启动器、Web 控制台（前端嵌入在程序里）和 MinIO 服务端都在同一个可执行文件中。

## 发布物

| 文件 | 内容 |
| --- | --- |
| `minio-yu-<版本>-windows-amd64.exe` | Windows 单文件程序，带图标和版本信息，下载后双击即可运行 |
| `minio-yu-<版本>-linux-amd64.tar.gz` | 目录 `minio-yu-<版本>-linux-amd64/`，内含 `minio-yu`（0755）和 `README.md`（快速开始与 systemd 用法） |
| `SHA256SUMS.txt` | 上面两个文件的 SHA256，`sha256sum -c SHA256SUMS.txt` 校验 |

## 构建要求

| 工具 | 版本 | 用途 |
| --- | --- | --- |
| Go | ≥ 1.24（`go.mod` 指定 toolchain） | 编译程序，不需要 CGO，Windows 上可交叉编译 Linux 版 |
| Node.js | ≥ 18.12 | 构建前端 |
| pnpm | ≥ 9.0.2（`web-console/package.json` 固定 9.0.4） | 前端依赖 |
| Git | 任意较新版本 | 计算版本号、前端源码哈希 |

Windows 用 Windows PowerShell 5.1 自带的环境即可；Linux 需要 bash、GNU tar、coreutils。
源码快捷菜单里的「1 环境自检」「2 安装或修复依赖」可以检查并安装这些工具。

## 本地构建

两个脚本流程、参数和产物一致：Windows 用 `scripts/build-release.ps1`，Linux（或 Git Bash）用 `scripts/build-release.sh`。

```powershell
.\scripts\build-release.ps1 -Quick              # 本机调试版 → dist\local\minio-yu.exe
.\scripts\build-release.ps1 -Version v1.0.0     # 发布 → dist\v1.0.0\
```

```bash
scripts/build-release.sh --quick                # 本机调试版 → dist/local/minio-yu
scripts/build-release.sh --version v1.0.0       # 发布 → dist/v1.0.0/
```

| PowerShell | bash | 作用 |
| --- | --- | --- |
| `-Version <版本>` | `--version <版本>`（或直接写版本号） | 版本号写进程序（`minio-yu version`、exe 版本信息）。不写时为 `dev-<提交号>`，有未提交改动再加 `-dirty` |
| `-Quick` | `--quick` | 只编本机平台到 `dist/local/` |
| `-Force` | `--force` | 强制重新构建前端 |
| `-WebOnly` | `--web-only` | 只构建前端 |
| `-SkipWeb` | `--skip-web` | 使用已有的 `pkg/yuconsoleassets/dist`（CI 下载的前端产物） |
| `-Targets windows,linux` | `--targets windows,linux` | 发布模式下要编的平台，默认两个都编 |

构建步骤：

1. **前端**：对 `web-console/` 的源码文件（`git ls-files`，排除 `node_modules`、`dist` 等）计算 SHA256，与 `pkg/yuconsoleassets/.build-hash` 相同且 `pkg/yuconsoleassets/dist/index.html` 存在时跳过；否则执行 `pnpm build:embed`，产物复制到 `pkg/yuconsoleassets/dist` 并嵌入程序。两个脚本的哈希算法相同，可以交替使用。
2. **Windows 资源**：`go run ./scripts/winres` 生成图标、版本信息和清单（`rsrc_windows_amd64.syso`，构建完删除）。
3. **编译**：`go build -trimpath -ldflags "-s -w -X github.com/minio/minio/internal/yulauncher.Version=<版本>"`。
4. **打包**：Linux 版打成 tar.gz（权限和属主写进归档，Windows 上打包也正确）；生成 `SHA256SUMS.txt`。

目标 exe 正在运行时无法覆盖，脚本会把旧文件改名为 `.old` 并提示，退出旧程序、重新运行即可使用新版本。

源码快捷菜单里对应的是「3 构建前端」「4 构建 exe」「5 打包发布」，也可以 `scripts\yu.bat -Run BuildExe` / `scripts/yu.sh -Run Release -Version v1.0.0` 非交互执行。

## CI

`.github/workflows/release.yml`，推送 `v*` 标签或在 Actions 页手动运行（填版本号）时触发：

| 任务 | 运行环境 | 内容 |
| --- | --- | --- |
| 前端 | ubuntu | 校验版本号；`pnpm build:embed`；上传前端产物 |
| Windows exe | windows | 下载前端产物；`build-release.ps1 -SkipWeb -Targets windows`；检查 `version` 输出与 exe 版本信息；以 `scripts/fakeexplorer` 编译的 `explorer.exe` 为父进程运行，确认双击启动不被拦截；`go test ./internal/yulauncher/... ./scripts/winres/...`；Pester 脚本测试 |
| Linux tar.gz | ubuntu | 下载前端产物；`bash -n` 与 `scripts/tests/yu.test.sh`；`build-release.sh --skip-web --targets linux`；解包后检查 `version`，用 `yu.sh` 跑 `CheckEnv`、`Run`、`Stop`；`go test ./internal/yulauncher/...` |
| 草稿 Release | ubuntu | 合并两个平台的产物，重新生成 `SHA256SUMS.txt`，创建草稿 Release（版本号带 `-` 时标为预发布） |

Release 是草稿，在 GitHub 上检查后手动发布。

## 版本号

- `v1.0.0` 正式版，`v1.0.0-rc.1` / `v1.0.0-beta.1` 预发布。
- `dev-<提交号>[-dirty]` 是本地构建的默认版本号。
- 只能包含字母、数字和 `. _ + -`，以字母或数字开头。exe 版本信息里的数字版本取前 4 段数字，预发布版本带「预发布」标记。

## 发布清单

1. 本地 `scripts\yu.bat -Run CheckEnv`、Go 测试与脚本测试通过（`Invoke-Pester scripts\tests`、`bash scripts/tests/yu.test.sh`）。
2. 本地 `build-release -Version v1.0.0-rc.1` 构建一次，按下面的「验收」检查。
3. 打标签并推送：`git tag v1.0.0 && git push origin v1.0.0`。
4. 等 CI 完成，下载草稿 Release 的产物再验收一次。
5. 编辑 Release 说明，发布。

## 验收

Windows：

1. exe 属性 → 详细信息：产品名称 MinIO Yu，产品版本为发布版本号；资源管理器里显示程序图标。
2. 放到一个空目录双击：浏览器打开初始化向导，填写后能登录，托盘图标出现。
3. 「服务管理」页打开开机自启（会弹一次 UAC），切换到系统服务后网页自动重连；关闭开机自启、命令行 `minio-yu.exe service uninstall` 卸载。

Linux：

```bash
sha256sum -c SHA256SUMS.txt
tar -tvzf minio-yu-v1.0.0-linux-amd64.tar.gz   # minio-yu 为 -rwxr-xr-x，属主 root/root
tar -xzf minio-yu-v1.0.0-linux-amd64.tar.gz && cd minio-yu-v1.0.0-linux-amd64
./minio-yu version
./minio-yu setup --home /tmp/yu && ./minio-yu run --home /tmp/yu
```

## 疑难解答

| 现象 | 处理 |
| --- | --- |
| 改了前端但程序里还是旧页面 | 加 `-Force` / `--force`，或删除 `pkg/yuconsoleassets/.build-hash` |
| 提示「…正在运行，旧文件已改名为 …old」 | 正常现象：退出正在运行的 MinIO Yu 后重新运行 |
| PowerShell 提示禁止运行脚本 | 用 `scripts\yu.bat`（内部以 `-ExecutionPolicy Bypass` 调用） |
| `-SkipWeb` 报缺少前端产物 | 先不带 `-SkipWeb` 构建一次，或执行「3 构建前端」 |
| 下载的 exe 被 SmartScreen 拦截 | exe 未签名：点「更多信息」→「仍要运行」 |
