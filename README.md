<div align="center">

<img src="docs/images/logo.svg" width="96" alt="MinIO Yu">

# MinIO Yu

**下载一个 exe，双击就有自己的文件存储。**

基于 MinIO 的私有文件存储服务，自带中文网页管理界面。<br>
文件管理与预览、分享链接、回收站、用户权限、服务启停，全部在浏览器里完成。

[![Release](https://img.shields.io/github/v/release/Scofieldsu/minio-yu?include_prereleases&sort=semver)](https://github.com/Scofieldsu/minio-yu/releases)
[![Downloads](https://img.shields.io/github/downloads/Scofieldsu/minio-yu/total)](https://github.com/Scofieldsu/minio-yu/releases)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux-blue)](#快速开始)
[![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Vue](https://img.shields.io/badge/Vue-3-4FC08D?logo=vuedotjs&logoColor=white)](web-console/package.json)
[![License](https://img.shields.io/badge/license-AGPL--3.0-green)](LICENSE)

[快速开始](#快速开始) · [功能](#功能) · [截图](#截图) · [从源码运行](#从源码运行) · [常见问题](#常见问题) · [文档](#文档)

<img src="docs/images/hero.webp" alt="MinIO Yu 文件存储页面" width="100%">

</div>

## 为什么是 MinIO Yu

MinIO 是成熟的 S3 兼容对象存储，但对多数人来说门槛不低：要在命令行启动、控制台是英文的、文件按「桶 / 对象」组织。MinIO Yu 在它之上做了三件事：

- **一个文件就够了。** 启动器、网页控制台和 MinIO 服务端都在同一个可执行文件里，不需要 Docker、数据库或其他运行时。
- **像网盘一样好用。** 中文界面，文件夹、拖拽上传、在线预览、分享链接、回收站，不懂对象存储也能上手。
- **运维也在网页里。** 首次运行有向导；启动、停止、重启、开机自启、实时日志、修改配置都不用碰命令行。

原有的 S3 接口照常可用，`mc`、各语言 SDK 和其他 S3 工具可以直接连接。

## 功能

**文件存储**

- 存储桶和文件夹管理，拖拽上传文件和文件夹
- 移动、复制、重命名、批量删除；多个文件打包成 zip 下载
- 在线预览图片、视频、音频、PDF 和文本，文本自动识别 GBK 编码
- 筛选当前目录，回车搜索全部子目录或全部存储桶
- 存储桶容量和文件数统计

**分享与回收站**

- 为文件或文件夹生成分享链接，可设提取码和有效期，访客不需要账号
- 「我的分享」集中查看和管理分享链接
- 删除的文件先进回收站，可以恢复，默认保留 7 天
- 操作记录：上传、删除、分享等操作可按存储桶、操作人、文件查询，默认保留 90 天

**访问控制**

- 用户、组、策略和访问密钥管理
- 普通用户只看到自己有权限的存储桶

**服务管理**

- 网页上启动、停止、重启 MinIO，查看运行状态和实时日志
- 一键开机自启：Windows 上切换为系统服务，Linux 上使用 systemd，不登录桌面也能运行
- 在线修改端口、局域网访问、数据目录、保留天数等启动配置，以及 MinIO 运行时配置
- Windows 托盘菜单；MinIO 意外退出后自动重启

**界面**

- 首次运行向导：管理员账号、数据目录、端口、局域网访问、开机自启
- 四套主题：晴空、曜石（深色）、水墨、绯红
- 中文 / English 一键切换

## 快速开始

### Windows

1. 从 [Releases](https://github.com/Scofieldsu/minio-yu/releases) 下载 `minio-yu-<版本>-windows-amd64.exe`，放到一个固定的目录（如 `D:\minio-yu`），配置、数据和日志都会保存在这个目录里。
2. 双击运行（SmartScreen 提示时点「更多信息」→「仍要运行」）。浏览器会打开初始化页面：设置管理员账号和密码、数据目录、端口（默认网页 9001、S3 9000）、是否允许局域网访问、是否开机自启。
3. 完成后用管理员账号登录 `http://127.0.0.1:9001`；局域网内其他电脑访问 `http://<本机 IP>:9001`（Windows 防火墙询问时选择允许）。

<table>
  <tr>
    <td width="33%"><img src="docs/images/setup-account.webp" alt="设置管理员账号"></td>
    <td width="33%"><img src="docs/images/setup-storage.webp" alt="设置存储与网络"></td>
    <td width="33%"><img src="docs/images/setup-ready.webp" alt="初始化完成"></td>
  </tr>
  <tr>
    <td align="center">① 设置管理员账号</td>
    <td align="center">② 数据目录、端口与局域网访问</td>
    <td align="center">③ 完成，进入控制台</td>
  </tr>
</table>

之后：

- **启动 / 停止 / 重启**：网页「系统 → 服务管理」，或右下角托盘菜单。
- **开机自启**：在「服务管理」或托盘里打开（弹一次管理员授权），程序会切换为 Windows 系统服务，不登录也会运行。
- **命令行**：`minio-yu.exe service status|start|stop|restart|enable|disable|uninstall`（管理员终端），`minio-yu.exe passwd` 重置管理员密码，`minio-yu.exe --help` 查看全部命令。

### Linux

```bash
tar -xzf minio-yu-<版本>-linux-amd64.tar.gz
cd minio-yu-<版本>-linux-amd64

./minio-yu setup --home ~/minio-yu   # 在终端里完成初始化（只需一次）
./minio-yu run --home ~/minio-yu     # 前台运行，Ctrl+C 退出
```

安装为 systemd 服务（开机自启）：

```bash
sudo mkdir -p /opt/minio-yu && sudo cp minio-yu /opt/minio-yu/
sudo /opt/minio-yu/minio-yu setup --home /opt/minio-yu
sudo /opt/minio-yu/minio-yu service install --home /opt/minio-yu   # 安装、设为开机自启并启动
```

服务的启停、日志和密码重置见包内的 `README.md`。

### 命令一览

| 命令 | 作用 |
| --- | --- |
| `minio-yu`（Windows 双击） | 桌面模式：后台运行并显示托盘，打开浏览器 |
| `minio-yu run [--home 目录]` | 直接运行，日志输出到终端 |
| `minio-yu setup [--home 目录]` | 在终端里完成初始化（无桌面的服务器用） |
| `minio-yu passwd [--home 目录]` | 重置管理员密码 |
| `minio-yu service install\|uninstall\|start\|stop\|restart\|status\|enable\|disable` | 系统服务管理；`enable` / `disable` 即开机自启开关 |
| `minio-yu version` | 查看版本 |

`--home` 决定配置、数据和日志的位置；不写时依次使用环境变量 `YU_HOME`、程序所在目录。

## 截图

<table>
  <tr>
    <td width="50%"><img src="docs/images/dashboard.webp" alt="概览"></td>
    <td width="50%"><img src="docs/images/preview.webp" alt="图片预览"></td>
  </tr>
  <tr>
    <td align="center">概览：存储桶、文件数与容量</td>
    <td align="center">在线预览图片、视频、音频和 PDF</td>
  </tr>
  <tr>
    <td><img src="docs/images/preview-text.webp" alt="文本预览"></td>
    <td><img src="docs/images/share.webp" alt="创建分享"></td>
  </tr>
  <tr>
    <td align="center">文本预览与文件详情</td>
    <td align="center">创建分享链接：提取码与有效期</td>
  </tr>
  <tr>
    <td><img src="docs/images/share-guest-code.webp" alt="访客输入提取码"></td>
    <td><img src="docs/images/share-guest.webp" alt="访客下载页"></td>
  </tr>
  <tr>
    <td align="center">访客打开链接，输入提取码</td>
    <td align="center">访客下载页，无需登录</td>
  </tr>
  <tr>
    <td><img src="docs/images/trash.webp" alt="回收站"></td>
    <td><img src="docs/images/shares.webp" alt="我的分享"></td>
  </tr>
  <tr>
    <td align="center">回收站：误删可恢复</td>
    <td align="center">我的分享</td>
  </tr>
  <tr>
    <td><img src="docs/images/users.webp" alt="用户管理"></td>
    <td><img src="docs/images/audit.webp" alt="操作记录"></td>
  </tr>
  <tr>
    <td align="center">用户与权限</td>
    <td align="center">操作记录</td>
  </tr>
  <tr>
    <td><img src="docs/images/service.webp" alt="服务管理"></td>
    <td><img src="docs/images/config.webp" alt="系统配置"></td>
  </tr>
  <tr>
    <td align="center">服务管理：状态、访问地址、开机自启、实时日志</td>
    <td align="center">系统配置：端口、局域网访问、数据目录、保留天数</td>
  </tr>
  <tr>
    <td><img src="docs/images/login.webp" alt="登录页"></td>
    <td><img src="docs/images/english.webp" alt="英文界面"></td>
  </tr>
  <tr>
    <td align="center">登录页</td>
    <td align="center">English 界面</td>
  </tr>
</table>

**四套主题**，在右上角随时切换：

<img src="docs/images/themes.webp" alt="晴空、曜石、水墨、绯红四套主题" width="100%">

## 从源码运行

需要 Go ≥ 1.24、Node.js ≥ 18.12、pnpm ≥ 9、Git（菜单里的「环境自检」「安装或修复依赖」会检查并帮你安装）。

```bash
git clone https://github.com/Scofieldsu/minio-yu.git
cd minio-yu
```

- **Windows**：双击 `scripts\yu.bat` 打开菜单——构建、运行、开发模式、系统服务管理、日志、重置密码、备份配置、更新代码都在里面；「13 创建桌面快捷方式」生成一个控制面板，常用操作一键完成。
- **Linux**：`scripts/yu.sh`，编号与 Windows 版一致，系统服务对应 systemd。
- 非交互执行单个动作：`scripts\yu.bat -Run BuildExe`、`scripts/yu.sh -Run Run`（动作列表见[启动器设计概要](docs/launcher-design.md#源码快捷脚本)）。

<table>
  <tr>
    <td width="66%"><img src="docs/images/menu.webp" alt="yu.bat 快捷菜单"></td>
    <td width="34%"><img src="docs/images/panel.webp" alt="桌面控制面板"></td>
  </tr>
  <tr>
    <td align="center"><code>scripts\yu.bat</code> 快捷菜单</td>
    <td align="center">桌面快捷方式打开的控制面板</td>
  </tr>
</table>

源码方式默认使用仓库下的 `run/` 作为运行目录，可以用 `-HomeDir` 指定其他目录。

## 构建与发布

```powershell
.\scripts\build-release.ps1 -Quick              # 本机调试版 → dist\local\minio-yu.exe
.\scripts\build-release.ps1 -Version v1.0.0     # Windows exe + Linux tar.gz + SHA256SUMS → dist\v1.0.0\
```

Linux 或 Git Bash 用 `scripts/build-release.sh`，参数相同（`--quick`、`--version`）。前端没有改动时自动跳过前端构建。

推送 `v*` 标签会触发 GitHub Actions：构建前端、Windows exe 和 Linux 包，跑测试和冒烟检查，然后创建草稿 Release。

```bash
git tag v1.0.0 && git push origin v1.0.0
```

详见[构建与发布](docs/release-workflow.md)。

## 常见问题

<details>
<summary><b>9001 端口被占用了怎么办？</b></summary>

首次运行时如果 9001 被占用，程序会自动换一个空闲端口打开初始化页面，在向导里填一个可用的端口即可。已经初始化过的，在「系统 → 系统配置」修改 Web 端口，或编辑运行目录下 `config.env` 的 `YU_WEB_ADDRESS`，重启后生效。

</details>

<details>
<summary><b>忘记管理员密码了？</b></summary>

先退出正在运行的程序（托盘「退出」），然后在程序目录打开终端执行 `.\minio-yu.exe passwd`（运行目录不是程序目录时加 `--home <目录>`）。以系统服务运行时不用退出，重置后重启服务生效。源码方式用菜单「10 重置管理员密码」。

</details>

<details>
<summary><b>文件存在哪里？怎么备份？</b></summary>

都在运行目录（默认是程序所在目录）里：`config.env` 是配置（含管理员密码），`data/` 是文件数据，`logs/` 是日志。数据目录可以在向导或「系统配置」里改到其他磁盘。

`data/` 里是 MinIO 的存储格式，不是原始文件，请通过网页或 S3 工具读写。备份时先停止服务，再复制整个运行目录。

</details>

<details>
<summary><b>怎么升级到新版本？</b></summary>

1. 退出程序：托盘「退出」或「服务管理 → 退出程序」；以系统服务运行时，在管理员终端执行 `minio-yu.exe service stop`。
2. 用新版本的 exe 覆盖旧文件。建议保持原来的文件名（如统一命名为 `minio-yu.exe`），系统服务记录的是安装时的程序路径。
3. 重新启动（双击，或 `minio-yu.exe service start`）。配置和数据不受影响。

</details>

<details>
<summary><b>局域网里的其他电脑打不开？</b></summary>

1. 在「系统 → 系统配置」确认已打开「允许局域网访问」（修改后需要重启）。
2. 确认 Windows 防火墙已放行。第一次运行时防火墙询问请选择允许；错过了可以在管理员 PowerShell 里执行：

   ```powershell
   New-NetFirewallRule -DisplayName "MinIO Yu" -Direction Inbound -Action Allow -Program "D:\minio-yu\minio-yu.exe"
   ```

3. 使用「服务管理」页「访问地址」里显示的局域网地址。

</details>

<details>
<summary><b>提示「程序所在目录不可写」？</b></summary>

程序会把配置和数据写在自己所在的目录。请把 exe 放到当前用户可写的目录（如 `D:\minio-yu` 或用户目录下），不要放在 `C:\Program Files`；部分安全软件会阻止未签名的程序在系统盘根目录下写文件，换个目录即可。也可以用 `--home` 另外指定运行目录。

</details>

<details>
<summary><b>下载的 exe 被 SmartScreen 拦截？</b></summary>

exe 没有代码签名，Windows 会提示「已保护你的电脑」。点「更多信息」→「仍要运行」即可。可以用 Release 里的 `SHA256SUMS.txt` 校验文件（`Get-FileHash minio-yu-*.exe`）。

</details>

<details>
<summary><b>能用 S3 工具连接吗？</b></summary>

可以。S3 接口默认在 9000 端口，账号用管理员账号或在「访问控制 → 访问密钥」里创建的密钥：

```bash
mc alias set yu http://127.0.0.1:9000 <账号> <密码>
mc ls yu
```

</details>

## 文档

- [启动器设计概要](docs/launcher-design.md)：命令、运行目录、`config.env`、运行方式与开机自启、源码快捷脚本
- [构建与发布](docs/release-workflow.md)：构建要求、本地构建、CI、版本号、验收清单
- [控制台与启动器设计](docs/superpowers/specs/2026-11-29-minio-yu-console-launcher-design.md)：完整设计文档

## 致谢与上游

MinIO Yu 基于 [MinIO](https://github.com/minio/minio)，存储引擎和 S3 接口来自上游。上游仓库已停止维护，原 README 存档在 [docs/minio-upstream-README.md](docs/minio-upstream-README.md)。

前端基于 [at-web-theme-kit](https://github.com/Scofieldsu/at-web-theme-kit) 的起步工程与四套主题，界面风格与文件存储页参考 [at-web](https://github.com/Scofieldsu/at-web)，使用 [Vue 3](https://vuejs.org/)、[Vite](https://vitejs.dev/) 和 [Ant Design Vue](https://antdv.com/)。

## 许可证

与上游相同，以 [GNU AGPL v3](LICENSE) 发布。
