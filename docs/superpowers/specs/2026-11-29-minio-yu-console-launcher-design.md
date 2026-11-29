# MinIO Yu：前端重做、文件存储、单 exe 启动器与快捷脚本 设计文档

**日期：** 2026-11-29
**状态：** 已确认设计，待审阅
**替代：** `2026-11-21-yu-console-redesign.md` 的前端技术栈部分（React → Vue）、`docs/launcher-design.md` 的双 exe / 双端口方案

---

## 一、目标

1. **前端重做**：参照 rpa-test-automation 的界面风格与主题，重做 minio-yu 的 Web 控制台。
2. **文件存储**：把 rpa-test-automation「文件存储」页的功能搬到 minio-yu，后端用 Go 实现。
3. **开箱即用**：用户下载一个 exe，双击后在浏览器里设置初始值，即可使用；可在页面上启动 / 停止 / 重启服务、开关开机自启。
4. **源码快捷启动**：下载源码的用户通过快捷脚本完成环境检查、构建、运行、服务管理等，脚本提供与 rpa-test-automation 相同风格的多功能菜单。
5. **打包优化**：单文件发布，前端未改动时跳过前端构建，提供只编 Windows 的快速模式。

### 非目标

- macOS 支持（托盘需在 Mac 上原生编译，暂不做）。
- 多节点分布式部署下元数据的强一致（按单节点设计，用命名空间锁兜底）。
- UPX 压缩 exe（易被杀毒软件误报）。
- rpa 存储页里与 RPA 安装包相关的功能：平台标记、安装包版本检查。

### 已确认的决策

| 议题 | 决定 |
| --- | --- |
| 前端技术栈 | 基于 `github-yu/at-web-theme-kit/starter` 重做：Vue 3 + Vben Admin 2.11.5 + Ant Design Vue |
| 访问入口与发布形态 | 只发一个 `minio-yu.exe`；唯一网址（默认 9001）承载初始化向导、控制台、服务管理 |
| 平台 | Windows 完整支持；Linux 基础支持（无托盘、systemd、bash 菜单）；不做 macOS |
| Windows 开机自启 | 注册为 Windows 服务，开关对应服务启动类型（自动 / 手动） |
| 界面语言 | 中英文切换，默认中文 |

---

## 二、总体架构

### 2.1 进程与端口

同一个 `minio-yu.exe` 有两种运行模式：

```
minio-yu.exe（启动器模式：无参数 / run / run --service）
├─ :9001  唯一网址（YU_WEB_ADDRESS）
│   ├─ /                    Vue 控制台（嵌入 exe 一份，SPA 路由回落 index.html）
│   ├─ /s/<code>            公开分享页（SPA 路由）
│   ├─ /api/launcher/*      启动器自身接口
│   └─ /api/v1/*  /ws/*     反向代理到 minio 内部控制台 127.0.0.1:<内部端口>
├─ :9000  S3 API（MINIO_ADDRESS，minio 直接监听，供 mc / SDK 使用）
└─ 子进程：minio-yu.exe server <卷> --address <S3> --console-address 127.0.0.1:<内部端口>
```

- 启动器给子进程的环境变量里强制设置 `MINIO_CONSOLE_ADDRESS=127.0.0.1:<内部端口>`、`MINIO_BROWSER=on`；内部端口每次启动时在本机随机选取空闲端口。
- 反向代理附带 `X-Forwarded-For` / `X-Forwarded-Proto` / `X-Forwarded-Host`，minio 侧只在对端是回环地址时信任这些头。
- 上传、下载都经控制台接口在进程内流式处理，浏览器只需访问 9001。

### 2.2 首次运行

- 找不到 `config.env` 时进入**初始化模式**：Web 入口只监听 `127.0.0.1:9001`，`/api/launcher/setup*` 只接受回环地址请求，浏览器自动打开 `/setup`。
- 向导字段：管理员账号、密码（两次）、数据目录（默认 exe 旁 `data`）、Web 端口（9001）、S3 端口（9000）、允许局域网访问（默认开，对应 `0.0.0.0`）、开机自启（默认关）。
- 提交后：校验 → 写 `config.env` → 启动 minio → 按新地址重新监听 → 前端跳转登录页。勾选了开机自启则随后走 4.3 的流程。
- 无桌面的 Linux 用 `minio-yu setup` 在终端里填写同样的字段。

### 2.3 统一登录与权限

- 前端登录调用 `/api/v1/login`（经代理到 minio console）。启动器拦截这个请求：转发成功且凭证等于 `config.env` 中的 root 账号时，额外下发启动器会话 Cookie `yu_launcher`（HttpOnly、SameSite=Strict、24 小时）。
- minio 未运行时，`/api/v1/login` 无法转发，前端改调 `/api/launcher/login`，启动器用 `config.env` 校验 root 账号；此时前端只展示「服务管理」页。
- `/api/launcher/*`（除 `ping`、`setup*`、`login`）要求 `yu_launcher` 会话。
- 普通 IAM 用户只拿到 console 的 `token` Cookie，能用文件存储等功能，权限由 MinIO 策略决定。
- 「管理员」在 minio 侧定义为：root 账号，或拥有 `consoleAdmin` 策略的用户。

### 2.4 配置文件 `config.env`

位置：`--home` 指定的目录（默认 exe 所在目录）。保留现有格式与注释保留写回逻辑。

| 键 | 默认值 | 说明 |
| --- | --- | --- |
| `MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD` | 向导填写 | 管理员账号 |
| `MINIO_VOLUMES` | `./data` | 相对路径按 home 目录解析 |
| `MINIO_ADDRESS` | `0.0.0.0:9000` | S3 API |
| `YU_WEB_ADDRESS` | `0.0.0.0:9001` | 唯一网址；关闭局域网访问时为 `127.0.0.1:9001` |
| `YU_AUTO_RESTART` | `true` | minio 崩溃自动重启 |
| `YU_OPEN_BROWSER` | `true` | 桌面模式启动时打开浏览器 |
| `YU_LOG_MAX_MB` | `50` | 日志滚动大小 |
| `YU_TRASH_RETENTION_DAYS` | `7` | 回收站保留天数，启动器透传给 minio 子进程 |
| `YU_AUDIT_RETENTION_DAYS` | `90` | 操作记录保留天数，透传给 minio 子进程 |

除上表中两个透传键外，`YU_` 前缀的键不传给子进程。

**旧配置迁移**（读到旧键时自动执行一次并写回）：`YU_WEB_ADDRESS` 取旧的 `MINIO_CONSOLE_ADDRESS`（保持用户收藏的网址可用）；删除 `YU_MANAGER_ADDRESS`；`MINIO_CONSOLE_ADDRESS` 一行改为注释并说明已由启动器接管。

---

## 三、前端

### 3.1 底座与目录

把 `at-web-theme-kit/starter` 复制为 `web-console/`，替换现有 React 代码（旧代码保留在阶段 0 的快照提交中），删除示例页与本地 mock。

```
web-console/src/
├── api/            console.ts  yu.ts  storage.ts  launcher.ts
├── views/
│   ├── dashboard/                 概览
│   ├── storage/                   文件存储（移植自 rpa，含 components/、useUploadQueue.ts、utils.ts）
│   ├── iam/  users/ groups/ policies/ access-keys/
│   ├── system/  service/ config/
│   ├── setup/                     初始化向导
│   ├── share/                     公开分享页
│   └── sys/login/                 登录页（kit 版本，改为 Access Key / Secret Key）
├── locales/lang/  zh_CN/  en/
└── router/routes/modules/  dashboard.ts storage.ts iam.ts system.ts
```

- 构建：`pnpm build` 输出 `web-console/dist`，构建脚本复制到 `pkg/yuconsoleassets/dist`（已 gitignore，保留 `.gitkeep`）。
- 开发：`pnpm dev`，Vite 把 `/api`、`/ws` 代理到 `http://127.0.0.1:9001`。

### 3.2 主题与语言

- 四套主题全部保留：晴空（默认）、曜石、水墨、绯红。顶栏主题切换，登录页、初始化向导、公开分享页都跟随主题。页面严格遵守 kit 的 `docs/02-core-rules.md`（颜色只写令牌、卡片无阴影、单一根元素等）。
- 中英文切换：顶栏语言选择器，默认中文，选择保存在本地。所有页面文案进语言包，包括移植的存储页（rpa 原代码中文写死，需抽取）和公开分享页。

### 3.3 菜单

| 一级菜单 | 色相 | 内容 | 可见范围 |
| --- | --- | --- | --- |
| 概览 | indigo | 服务状态（仅 root）、容量、桶数 / 对象数、最近操作 | 所有人（普通用户只看到自己可见的桶与自己的操作） |
| 文件存储 | green | 移植的 rpa 存储页，取代现有「存储桶」页 | 所有人，按 MinIO 策略过滤 |
| 访问控制 | violet | 中心页：用户 / 组 / 策略 / 访问密钥 四个标签，迁移现有 React 页 | 管理员 |
| 系统 | blue | 服务管理、配置 | 启动器会话（root） |

### 3.4 关键页面

- **文件存储**：左侧桶列表（新建、删除需输入桶名确认）；右侧面包屑 + 文件表格；拖拽上传队列与冲突处理（跳过 / 覆盖 / 换名）；新建文件夹、移动 / 复制 / 重命名、属性；文本与图片预览；打包下载；分享弹窗与「我的分享」抽屉；全局搜索；容量统计；回收站抽屉；操作记录抽屉（管理员看全部）。
- **服务管理**：状态条（运行状态、运行时长、版本、S3 与 Web 地址、运行方式：桌面 / 系统服务），右侧启动 / 停止 / 重启；「开机自启」开关（触发 UAC 时给出提示）；实时日志用 kit 的 `LogViewer`。minio 停止时这是唯一可用页面。
- **配置**：上半部分是 `config.env` 表单（端口、数据目录、局域网访问、自动重启、回收站与操作记录保留天数），有修改时出现 `StickySaveBar`，保存前用 `ConfigDiffView` 展示改动，并提示「需要重启才能生效」，可一键保存并重启；下半部分是 MinIO 运行时配置（从现有 Settings 页迁移，如区域）。
- **初始化向导** `/setup`：单页表单，字段见 2.2；已初始化时访问自动跳转登录页。
- **公开分享页** `/s/:code`：免登录；有密码时先输入密码；文件夹分享可逐级浏览；单文件下载与打包下载；过期或已撤销时给出明确提示。

---

## 四、文件存储后端（Go，运行在 minio 进程内）

### 4.1 代码位置

`cmd/yu-storage-*.go`（需要访问对象层与 IAM 内部能力，所以放在 `cmd` 包），在 `handleYuAPI` 中分流：`/api/v1/yu/share/*` 在鉴权之前处理（公开），`/api/v1/yu/storage/*` 在鉴权之后处理。

| 文件 | 职责 |
| --- | --- |
| `yu-storage-api.go` | 路由、请求解析、统一错误 |
| `yu-storage-objects.go` | 列表、上传、下载、文件夹、存在性检查与重名建议、移动 / 复制 / 重命名、属性、文本预览 |
| `yu-storage-trash.go` | 回收站：移入、列表、恢复、彻底删除、清空、过期清理 |
| `yu-storage-shares.go` | 分享记录与公开访问 |
| `yu-storage-zip.go` | 打包范围校验、一次性令牌、流式 zip |
| `yu-storage-jobs.go` | 后台任务与进度 |
| `yu-storage-audit.go` | 操作记录写入（缓冲批量落盘）与查询 |
| `yu-storage-meta.go` | 元数据读写（封装 `readConfig` / `saveConfig` + 命名空间锁） |

### 4.2 权限模型

- 普通操作用登录用户的 STS 临时凭证（console 会话 `claims`）创建 minio-go 客户端，访问本机 S3 端点，权限完全由 MinIO 策略决定。
- 操作人标识取 `claims.AccountAccessKey`。
- 需要系统权限的操作（写入 / 读取回收站桶、公开分享的下载）用进程内 root 凭证执行，并在执行前做明确的范围校验（见 4.4、4.5）。

### 4.3 接口

已登录接口，前缀 `/api/v1/yu/storage`（以 `_` 开头的段不可能是合法桶名，不会与桶名冲突）：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET / POST | `/buckets` | 桶列表（隐藏 `yu-trash`）/ 新建桶 |
| DELETE | `/buckets/{name}?confirm=` | 删桶：confirm 必须等于桶名，文件先进回收站 |
| GET | `/{bucket}/objects?prefix=` | 列出文件与文件夹 |
| PUT | `/{bucket}/upload?path=` | 流式上传，请求体即文件内容 |
| GET | `/{bucket}/download?path=&inline=` | 流式下载；inline=1 用于预览 |
| DELETE | `/{bucket}/objects` | 删除（移入回收站），body `{paths}` |
| POST | `/{bucket}/folder` | 新建文件夹 |
| POST | `/{bucket}/exists` | 已存在项与不重名建议 |
| POST | `/{bucket}/move` | 移动 / 复制，body `{items, dest_bucket, copy}` |
| POST | `/{bucket}/rename` | 重命名 |
| GET | `/{bucket}/stat?path=` / `/{bucket}/text?path=` | 属性 / 文本预览（超过 1 MB 截断，二进制不预览） |
| POST | `/{bucket}/zip` | 校验打包范围，返回一次性下载地址 |
| GET | `/_zip/{token}` | 流式下载 zip |
| POST | `/{bucket}/shares` | 创建分享 |
| GET / DELETE | `/_shares?mine=1` / `/_shares/{code}` | 分享列表 / 撤销 |
| GET | `/_search?q=&bucket=` | 文件名搜索，最多 500 条 |
| GET | `/_stats` | 容量统计 |
| GET | `/_jobs/{id}` | 后台任务进度 |
| GET / DELETE | `/_trash` | 回收站列表 / 清空 |
| POST | `/_trash/{id}/restore` | 恢复，body `{mode: "" \| "rename" \| "overwrite"}` |
| DELETE | `/_trash/{id}` | 彻底删除单条 |
| GET | `/_audit?bucket=&user=&action=&q=&limit=` | 操作记录 |

公开接口，前缀 `/api/v1/yu/share`：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/{code}?prefix=` | 分享信息与文件列表（有密码时需先验证） |
| POST | `/{code}/verify` | 校验密码，下发 `yu_share_<code>` Cookie |
| GET | `/{code}/download?path=` | 下载分享范围内的单个文件 |
| GET | `/{code}/zip?prefix=` | 打包下载分享范围内的内容 |

### 4.4 回收站

- 专用桶 `yu-trash`，首次使用时创建，控制台中隐藏。
- 删除流程：root 客户端把对象复制到 `yu-trash/<条目ID>/<原路径>` → 用户自己的客户端删除原对象；删除被拒（403）则撤回已复制的对象并返回 403。
- 条目记录：ID、类型（文件 / 文件夹 / 整桶）、原桶、原路径、大小、对象数、删除人、删除时间、到期时间。
- 可见范围：普通用户只看到自己删除的条目；管理员看到全部。恢复与彻底删除只能由删除人本人或管理员发起。
- 恢复：原位置空闲则直接恢复；被占用时由前端选择换名恢复或覆盖。
- 过期清理：minio 进程内每小时扫描一次，删除超过 `YU_TRASH_RETENTION_DAYS` 的条目。

### 4.5 分享

- 记录：分享码（随机 10 位）、桶、条目列表、基准前缀、创建人、创建时间、到期时间（1 天 / 7 天 / 30 天 / 永久）、密码（bcrypt 哈希）、下载次数、最近访问时间。
- 创建时用创建人的客户端 Stat 每个条目，确认有读取权限。
- 公开访问时只放行落在分享条目范围内的路径（防止 `..` 与前缀越界），用 root 客户端读取；过期或已撤销返回 410。
- 普通用户管理自己的分享，管理员可查看和撤销全部分享。

### 4.6 元数据存储

- 回收站索引、分享记录存为 `.minio.sys/config/yu/trash.json`、`.../yu/shares.json`，通过 `readConfig` / `saveConfig` 读写，修改时持有命名空间锁，进程内另加互斥锁。
- 操作记录按天存 `.../yu/audit/<YYYY-MM-DD>.jsonl`：内存缓冲，每 5 秒或满 200 条批量写入；按 `YU_AUDIT_RETENTION_DAYS` 清理旧文件。
- 记录内容：时间、动作、操作人、IP（取代理头）、桶、路径列表、数量、补充说明。动作包括 upload、download、delete、restore、purge、move、copy、rename、mkdir、create_bucket、delete_bucket、share_create、share_revoke、share_download。
- 查询范围：管理员查询全部；普通用户只能查到自己的记录（服务端强制，忽略 `user` 参数）。

### 4.7 其他

- **后台任务**：删除、移动、复制、恢复、删桶统一走任务；等待 3 秒内完成则直接返回结果，否则返回任务号，前端轮询。任务在内存中保留 10 分钟。
- **打包下载**：令牌 60 秒有效、一次性，记录申请人凭证；用申请人的客户端读取对象，边读边写 zip。
- **容量统计**：用 MinIO 数据用量扫描结果（每个桶的大小与对象数，含 `yu-trash`），有几分钟延迟，页面注明「统计更新于 …」。
- **搜索**：只在当前用户 `ListBuckets` 能看到的桶内递归列举并按文件名不区分大小写匹配，超过 500 条标记截断。

---

## 五、启动器与打包

### 5.1 代码结构

`launcher/` 并入主模块，删除 `launcher/go.mod`，依赖 `getlantern/systray`、`kardianos/service` 加入主 `go.mod`。

```
internal/yulauncher/
├── config/    config.env 读写、默认值、校验、旧配置迁移
├── process/   minio 子进程管理（退避重启、Job 对象、日志滚动）
├── web/       Web 入口：静态资源、/api/launcher/*、反向代理、登录拦截
├── setup/     初始化（Web 向导接口 + 终端向导）
├── service/   Windows 服务 / systemd（安装、卸载、启停、启动类型）
├── tray/      Windows 托盘（其他平台为空实现）
└── app.go     启动器主流程
```

`main.go` 按第一个参数分流：

| 命令 | 作用 |
| --- | --- |
| （无参数） | Windows 桌面：带托盘运行；服务已在运行则直接打开浏览器 |
| `run [--service] [--home <目录>]` | 前台运行 / 由系统服务调用 |
| `setup [--home <目录>]` | 终端初始化 |
| `service install\|uninstall\|start\|stop\|restart\|status\|enable\|disable` | 系统服务管理；enable / disable 设置开机自启 |
| `version` | 版本信息 |
| 其他（`server` 等） | 交给 `minio.Main` |

`--home` 也可用环境变量 `YU_HOME` 指定，决定 `config.env`、默认数据目录、`logs/` 的位置；安装服务时写入服务参数。

### 5.2 启动器接口 `/api/launcher/*`

| 方法 | 路径 | 鉴权 | 说明 |
| --- | --- | --- | --- |
| GET | `/ping` | 无 | 是否已初始化、版本；也用于单实例检测 |
| GET / POST | `/setup/defaults` / `/setup` | 仅回环且未初始化 | 向导默认值 / 提交初始化 |
| POST | `/login` / `/logout` | 无 / 会话 | root 登录（minio 停止时使用）/ 退出 |
| GET | `/status` | 会话 | minio 状态（运行 / 停止 / 启动中 / 崩溃）、PID、运行时长、版本、地址、运行方式、是否开机自启、服务是否已安装 |
| POST | `/start` `/stop` `/restart` | 会话 | 控制 minio 子进程 |
| PUT | `/autostart` | 会话 | `{enabled}`，见 5.3 |
| GET / PUT | `/config` | 会话 | 读取 / 校验并保存 `config.env` |
| GET | `/logs` | 会话 | SSE 实时日志（先推最近 500 行） |

### 5.3 运行方式与开机自启

- **进程管理**沿用现有实现：崩溃退避重启（1s 起，最长 30s，1 分钟内稳定运行则重置）、日志滚动（`logs/minio.log`、`logs/launcher.log`）。
- **新增 Windows Job 对象**（`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`）：现有实现没有这一步，启动器被强制结束时 minio 子进程会残留并占住端口，下次启动报端口被占用。
- **单实例**：启动前请求 `/api/launcher/ping`，已有实例则打开浏览器后退出。
- **停止只停 minio**：启动器与 Web 入口保持运行。退出启动器通过托盘「退出」或停止系统服务。
- **Windows 开机自启**对应服务启动类型：
  - 打开：未安装服务时，以 `runas` 拉起 `minio-yu.exe service enable --takeover <当前PID> --home <目录>`（一次 UAC）。该命令安装服务并设为「自动」，写入状态文件后等待当前桌面实例退出，再启动服务。桌面实例看到安装成功后停止 minio、释放端口并退出；前端显示「正在切换到系统服务」，轮询 `/api/launcher/ping` 直到重连。已安装时只修改启动类型。
  - 关闭：启动类型改为「手动」，本次继续运行。服务自身以 LocalSystem 运行，修改启动类型不需要 UAC。
  - 彻底卸载服务通过命令行 `service uninstall` 或快捷脚本。
- **Linux**：开机自启对应 `systemctl enable / disable`；没有托盘。
- **托盘菜单**（仅 Windows 桌面模式）：打开控制台、启动 / 停止 / 重启、开机自启（勾选项）、退出。
- **目录不可写**：exe 所在目录（或 `--home`）不可写时，向导提示把 exe 移到固定目录（如 `D:\minio-yu`）后再运行。

### 5.4 构建与发布

- `scripts/build-release.ps1`（Windows）与 `scripts/build-release.sh`（Linux）流程一致：
  1. 构建前端：对 `web-console/` 源码与锁文件计算哈希，与 `pkg/yuconsoleassets/dist/.build-hash` 一致则跳过。
  2. 复制产物到 `pkg/yuconsoleassets/dist`。
  3. Windows 生成图标与版本信息资源（`.syso`，已 gitignore）。
  4. `go build -trimpath -ldflags "-s -w -X ..."` 生成单个可执行文件。
  5. 生成 `SHA256SUMS.txt`。
- 参数：`-Version <版本>`；`-Quick` 只编 Windows 到 `dist/local/`；`-Force` 强制重建前端。
- 发布物：
  - Windows：`minio-yu-<版本>-windows-amd64.exe`（单文件，可直接下载）。
  - Linux：`minio-yu-<版本>-linux-amd64.tar.gz`（二进制 + README，内含 systemd 说明）。
- `.github/workflows/release.yml`：前端构建一次后供 Windows、Linux 两个任务使用，推送 `v*` tag 时生成草稿 Release。

---

## 六、源码快捷脚本

结构对照 rpa-test-automation 的 `setup.bat` → `setup.ps1` → `service-panel.ps1`。

- **`scripts/yu.bat`**：纯 ASCII（避免 GBK 代码页解析中文出错），双击进入菜单，参数原样透传给 `yu.ps1`，失败时保留窗口。不预先提权。
- **`scripts/yu.ps1`**：分组编号菜单，执行结果用 ✓ / ✗ 显示，日志写到 `scripts/logs/yu-<时间>.log`。只有服务相关动作单独以管理员身份拉起自身执行。

```
【环境】 1) 环境自检（Go / Node / pnpm / Git / 端口占用 / 磁盘空间）
         2) 安装或修复依赖（winget 安装 Go 和 Node，启用 pnpm，安装前端依赖）
【构建】 3) 构建前端      4) 构建 exe（快速：只编 Windows，前端没改则跳过）
         5) 打包发布（Windows + Linux + 校验和）
【运行】 6) 前台运行（控制台看日志）   7) 开发模式（Vite 热更新 + 后端）
         8) 打开控制台
【服务】 S) 服务管理：s 启动 / p 停止 / r 重启 / v 状态 / i 安装 / u 卸载 / a 开机自启开关
【维护】 9) 查看实时日志   10) 重置管理员密码   11) 备份配置
         12) 更新代码（git pull 后重新构建）   13) 创建桌面快捷方式
         0) 退出
```

- 非交互入口 `-Run <动作>`：`CheckEnv`、`InstallDeps`、`BuildWeb`、`BuildExe`、`Release`、`Run`、`Dev`、`Open`、`ServiceStart`、`ServiceStop`、`ServiceRestart`、`ServiceStatus`、`ServiceInstall`、`ServiceUninstall`、`AutostartOn`、`AutostartOff`、`Logs`、`ResetPassword`、`Backup`、`Update`、`Shortcut`。供桌面面板与 CI 调用，跑完即退出并返回退出码。
- **`scripts/yu-panel.ps1`**：桌面快捷方式打开的 WinForms 按钮面板，按钮为启动服务、停止、重启、打开控制台、构建并运行、打开完整菜单；配色取 kit 晴空主题；执行中显示进度提示，结束后显示成功或失败及退出码。
- **`scripts/yu.sh`**：Linux bash 菜单，编号与 Windows 版一致，去掉桌面快捷方式与面板相关项；服务管理对应 systemd。
- **运行目录**：脚本默认以仓库下的 `run/` 作为 `--home`（加入 `.gitignore`），构建产物在 `dist/local/`。

---

## 七、实施阶段

| 阶段 | 内容 | 完成标志 |
| --- | --- | --- |
| 0 | 给 minio-yu 现有未提交改动打快照提交（排除 `.tmp/`、`dist/`） | 工作区干净 |
| 1 | 前端底座：kit、四套主题、中英文、登录、访问控制四页、MinIO 配置页 | 在现有 minio 上登录并完成 IAM 管理 |
| 2 | 文件存储：Go 后端、存储页、公开分享页 | 存储页全部功能可用，单元测试通过 |
| 3 | 单 exe 启动器：合并模块、反向代理、初始化向导、服务管理页、托盘、开机自启 | 空目录双击 exe 走完端到端流程 |
| 4 | 快捷脚本、桌面面板、构建发布脚本、CI | 菜单每一项实际跑通，生成发布物 |

## 八、测试与验收

- **Go 单元测试**：回收站移入失败回滚与冲突恢复、分享路径放行与越界拦截、打包范围计算、重名建议、配置迁移、首次运行只接受回环请求、代理路由与登录拦截、命令分流。
- **前端**：`vue-tsc` 类型检查 + 构建；浏览器中四套主题 × 中英文逐页检查，按 kit 自检清单过一遍。
- **端到端**（Windows）：空目录双击 exe → 初始化向导 → 登录 → 上传 / 下载 / 预览 / 分享（含密码与过期）/ 删除与恢复 / 打包下载 → 停止、启动、重启 → 打开与关闭开机自启（检查服务启动类型）→ 再次双击 exe 只打开浏览器。
- **脚本**：`yu.ps1` 每个菜单项与 `-Run` 动作实际执行一遍；`yu.sh` 在 Linux 上执行环境检查、构建、运行、systemd 管理。

## 九、风险

| 风险 | 影响 | 应对 |
| --- | --- | --- |
| Vben 构建慢、内存占用高 | 构建时间长 | 前端未改动时跳过；快速模式只编 Windows |
| console v1.7.7 接口与 WebSocket 经代理后的兼容性 | 登录或实时功能异常 | 阶段 3 先做代理并回归登录、对象浏览、日志 |
| 服务以 LocalSystem 运行，访问不到网络盘或用户目录下的某些路径 | 服务模式启动失败 | 向导与配置页对数据目录做可访问性检查并提示 |
| 元数据按单节点设计 | 多节点并发写可能冲突 | 命名空间锁兜底，文档注明 |
| 同一 exe 自我拉起子进程 | 任务管理器中出现两个同名进程 | 子进程命令行带 `server`，托盘与服务管理页显示 PID |
