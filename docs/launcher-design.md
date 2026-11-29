# MinIO Yu 启动器设计概要

本文概述现行实现。完整设计见 [superpowers/specs/2026-11-29-minio-yu-console-launcher-design.md](superpowers/specs/2026-11-29-minio-yu-console-launcher-design.md)，构建与发布见 [release-workflow.md](release-workflow.md)。

## 一个程序，一个网址

`minio-yu`（Windows 上是 `minio-yu.exe`）同时是启动器和 MinIO 服务端：

```
minio-yu（启动器）
├─ :9001  唯一网址（YU_WEB_ADDRESS）
│   ├─ /                  Vue 控制台（嵌入程序）
│   ├─ /api/launcher/*    启动器接口：初始化、登录、状态、启停、开机自启、配置、日志
│   └─ /api/v1/*  /ws/*   反向代理到 minio 内部控制台（127.0.0.1 随机端口）
├─ :9000  S3 API（MINIO_ADDRESS，供 mc / SDK 使用）
└─ 子进程：minio-yu server …（崩溃后退避重启；Windows 上放进 Job 对象，启动器退出时一并结束）
```

用户只需要访问 9001：文件存储、分享、用户与策略、服务管理都在同一个页面里，上传下载也经这个端口。

## 命令

| 命令 | 作用 |
| --- | --- |
| `minio-yu`（Windows 双击） | 桌面模式：后台运行并显示托盘，打开浏览器；已有实例在运行时只打开浏览器 |
| `minio-yu run [--home 目录]` | 直接运行，日志输出到终端，Ctrl+C 退出（Linux 无参数时同此） |
| `minio-yu setup [--home 目录]` | 在终端里完成初始化（无桌面环境的服务器用） |
| `minio-yu passwd [--home 目录]` | 重置管理员密码 |
| `minio-yu service install\|uninstall\|start\|stop\|restart\|status\|enable\|disable [--home 目录]` | 系统服务管理；`enable` / `disable` 即开机自启开关（Windows 需要管理员，Linux 需要 root） |
| `minio-yu version` | 版本 |
| `minio-yu server …` | 直接运行 MinIO（高级用法） |

## 运行目录

`--home` 决定一切文件的位置；不写时取环境变量 `YU_HOME`，再默认为程序所在目录。

```
<home>/
├── config.env      配置（含管理员密码）
├── data/           默认数据目录（MINIO_VOLUMES=./data）
└── logs/
    ├── minio.log     MinIO 输出
    └── launcher.log  启动器日志
```

源码快捷脚本默认使用仓库下的 `run/`，另外会在其中生成 `backup/`（备份的配置）；Linux 的 `yu.sh` 后台运行时还有 `logs/run.out` 和 `yu-run.pid`。

## 首次运行

找不到 `config.env` 时进入初始化模式：网页只在 `127.0.0.1:9001` 上提供向导（只接受本机请求），填写管理员账号、密码、数据目录、Web 与 S3 端口、是否允许局域网访问、是否开机自启。提交后写入 `config.env`、启动 MinIO 并按新地址重新监听。远程服务器用 `minio-yu setup`，或经 SSH 隧道打开向导。

## 配置 `config.env`

| 键 | 默认值 | 说明 |
| --- | --- | --- |
| `MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD` | 向导填写 | 管理员账号 |
| `MINIO_VOLUMES` | `./data` | 相对路径按运行目录解析 |
| `MINIO_ADDRESS` | `0.0.0.0:9000` | S3 API |
| `YU_WEB_ADDRESS` | `0.0.0.0:9001` | 唯一网址；不允许局域网访问时为 `127.0.0.1:9001` |
| `YU_AUTO_RESTART` | `true` | MinIO 崩溃后自动重启 |
| `YU_OPEN_BROWSER` | `true` | 桌面模式启动时打开浏览器 |
| `YU_LOG_MAX_MB` | `50` | 日志滚动大小 |
| `YU_TRASH_RETENTION_DAYS` / `YU_AUDIT_RETENTION_DAYS` | `7` / `90` | 回收站、操作记录保留天数 |

文件格式与 MinIO 的 env 文件相同（`#` 注释、`export` 前缀、成对引号），网页修改配置时保留原有注释和顺序。旧版启动器的配置（`MINIO_CONSOLE_ADDRESS`、`YU_MANAGER_ADDRESS`）在首次读取时自动迁移。

## 运行方式与开机自启

| 运行方式 | 怎么启动 | 怎么停止 |
| --- | --- | --- |
| 桌面程序（Windows） | 双击 exe | 托盘「退出」或网页「服务管理」→「退出程序」 |
| 直接运行 | `minio-yu run` | Ctrl+C（Linux 上 SIGTERM 同样会正常退出） |
| 系统服务 | `service install` / `start`，或网页打开开机自启 | `service stop`，或网页「服务管理」 |

- 同一运行目录（同一端口）只能有一个实例，启动前用 `/api/launcher/ping` 检测。
- 网页上的「停止」只停 MinIO，启动器和网页保持可用，方便再次启动。
- **Windows 开机自启 = Windows 服务**（`minio-yu`，LocalSystem）。在网页或托盘打开时弹一次 UAC：安装服务并设为自动启动，桌面实例让出端口后退出，网页自动重连到服务。关闭开机自启只把启动类型改为手动，本次继续运行。
- **Linux 开机自启 = systemd**（`minio-yu.service`）：`systemctl enable / disable`；没有托盘。

## 源码快捷脚本

| 文件 | 用途 |
| --- | --- |
| `scripts/yu.bat` | Windows 双击打开菜单（转调 `yu.ps1`） |
| `scripts/yu.ps1` | 菜单：环境检查、安装依赖、构建、运行、开发模式、服务管理（只有服务操作单独请求管理员权限）、日志、重置密码、备份、更新代码、桌面快捷方式；`-Run <动作>` 非交互执行 |
| `scripts/yu-panel.ps1` | 桌面快捷方式打开的控制面板：状态、启动 / 停止 / 重启服务、打开控制台、构建并运行、打开完整菜单 |
| `scripts/yu.sh` | Linux 菜单，编号与 Windows 版一致；运行改为后台运行（另有 `Stop`），服务管理经 `sudo` 调用 systemd |
| `scripts/build-release.ps1` / `.sh` | 构建与打包（见 release-workflow.md） |

菜单编号与 `-Run` 动作名：

| 菜单 | 动作 | 说明 |
| --- | --- | --- |
| 1 | `CheckEnv` | 环境自检：Go / Node / pnpm / Git 版本、端口占用、磁盘空间（有未通过项时退出码为 1） |
| 2 | `InstallDeps` | 安装或修复依赖（Windows 用 winget；Linux 给出包管理器命令） |
| 3 | `BuildWeb` | 构建前端 |
| 4 | `BuildExe` | 快速构建本机版本到 `dist/local/` |
| 5 | `Release` | 打包发布（`-Version` 指定版本号） |
| 6 | `Run` | Windows：新窗口直接运行；Linux：后台运行，再选一次可停止 |
| — | `Stop` | 仅 Linux：停止后台运行的实例 |
| 7 | `Dev` | 开发模式：后端 + Vite 热更新 |
| 8 | `Open` | 在浏览器打开控制台 |
| S → s / p / r / v | `ServiceStart` / `ServiceStop` / `ServiceRestart` / `ServiceStatus` | 系统服务启动（未安装时先安装，开机自启保持关闭）/ 停止 / 重启 / 状态 |
| S → i / u | `ServiceInstall` / `ServiceUninstall` | 安装（并开启开机自启）/ 卸载系统服务 |
| S → a | `AutostartOn` / `AutostartOff` | 开机自启开关 |
| 9 | `Logs` | 查看实时日志 |
| 10 | `ResetPassword` | 重置管理员密码（服务在运行时提示重启） |
| 11 | `Backup` | 备份 `config.env` 到 `<运行目录>/backup/` |
| 12 | `Update` | `git pull --ff-only` 后重新构建 |
| 13 | `Shortcut` | 仅 Windows：创建打开控制面板的桌面快捷方式 |

通用参数：`-HomeDir`（运行目录，默认 `<仓库>/run`）、`-Exe`（程序路径）、`-Version`、`-LogFile`；`yu.sh` 也接受 `--home` 等写法。

脚本日志在 `scripts/logs/`。测试：`Invoke-Pester scripts\tests`、`bash scripts/tests/yu.test.sh`。

## 代码位置

```
main.go                      第一个参数是启动器命令时交给 yulauncher，其余交给 MinIO
internal/yulauncher/
├── cli.go                   命令解析
├── app.go / backend.go      启动器主流程、单实例、运行方式切换
├── desktop.go / autostart.go 桌面模式、开机自启切换
├── config/                  config.env 读写、默认值、校验、迁移
├── process/                 MinIO 子进程（退避重启、Job 对象、日志滚动）
├── web/                     网页入口：静态资源、/api/launcher/*、反向代理、登录
├── setup/                   网页向导与终端向导
├── service/                 Windows 服务 / systemd
└── tray/                    Windows 托盘
pkg/yuconsoleassets/         嵌入的前端产物
web-console/                 前端源码（Vue）
scripts/winres/              Windows 图标与版本信息资源生成
```
