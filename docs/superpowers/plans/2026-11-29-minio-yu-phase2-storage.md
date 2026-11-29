# MinIO Yu 阶段 2：文件存储 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 把 rpa-test-automation 的「文件存储」页完整搬进 minio-yu：Go 后端跑在 minio 进程内（`/api/v1/yu/storage/*` 与公开的 `/api/v1/yu/share/*`），前端移植 rpa 的存储页与全部弹窗/抽屉，新增免登录的公开分享页 `/s/:code`。

**Architecture:** 后端放在 `cmd/yu-storage-*.go`。普通操作用登录用户 STS 凭证的 minio-go 客户端访问本机 S3（权限完全由 MinIO 策略决定）；回收站读写、公开分享下载用 root 凭证客户端，执行前做范围校验。对象操作经一个窄接口 `yuS3` 调用，单元测试用内存实现。回收站索引、分享记录、操作记录存 `.minio.sys/config/yu/`。上传/下载经控制台同源流式转发（替代 rpa 的 presigned URL），浏览器带 cookie 即可。前端从 rpa `web-vben/src/views/rpa/storage/*` 移植，文案全部走 i18n。

**Tech Stack:** Go 1.26、minio-go v7.0.91、`golang.org/x/text`（GB18030 解码）、`archive/zip`；Vue 3 + Vben + Ant Design Vue 4 + vue-i18n。

**Global Constraints:**
- 规范：`docs/superpowers/specs/2026-11-29-minio-yu-console-launcher-design.md` 第三章 3.4、第四章。
- 所有用户可见文案走 i18n（`yu.storage.*`、`yu.share.*`），后端错误信息用中文短句（前端原样展示）。
- 本机 9000/9001 被无关的 NSSM `MinIO` 服务占用，不碰；本地验证用 9200（S3）/9201（控制台）。
- 构建环境同阶段 1：`$env:TEMP=$env:TMP=$env:GOTMPDIR="<repo>\.tmp\build"`、`GOMODCACHE=$env:USERPROFILE\go\pkg\mod`、`GOCACHE=$env:LOCALAPPDATA\go-build`、`GOPROXY=off`、`GOFLAGS=-mod=mod`。
- 不提交 `.tmp/`、`dist/`、`pkg/yuconsoleassets/dist`、`.claude/`。

**与规范的差异（有意为之）：**
1. 分享提取码明文存在 `.minio.sys/config/yu/shares.json`，只返回给创建人和管理员。原因：保留 rpa「我的分享」里随时复制链接和提取码的功能；4–8 位提取码做 bcrypt 也挡不住离线穷举。防在线猜测：同一分享码 + IP 10 分钟内失败 10 次返回 429。
2. 有效期选项沿用 rpa：1 小时 / 1 天 / 7 天 / 30 天 / 永久（规范的超集）。
3. 上传逐个文件记操作记录会刷屏：缓冲区里同一人、同一桶、10 秒内的连续 upload 合并成一条（`count` 累加，`paths` 最多保留 50 条）。
4. rpa 的「平台安装包」检查、`system/platform` 字段是 rpa 业务，不移植。

---

## 文件结构

**后端（新增）**
- `cmd/yu-storage-api.go`：`yuHandleStorage`（登录后路由）、`yuHandleShareAPI`（公开路由）、请求上下文 `yuStorageCtx`、错误类型 `yuStorageErr` 与 `yuStorageFail`（S3 错误码 → HTTP 状态）、JSON 读取帮助函数、客户端 IP。
- `cmd/yu-storage-s3.go`：窄接口 `yuS3` + minio-go 实现 `yuMinioS3`；root 客户端 `yuRootS3()`；用户客户端 `yuUserS3(r, claims)`。
- `cmd/yu-storage-objects.go`：列表、上传、下载（`http.ServeContent`，支持 Range）、新建文件夹、重名检测与建议、移动/复制/重命名计划与执行、属性、文本预览、搜索、路径校验。
- `cmd/yu-storage-trash.go`：回收站条目、移入（失败回滚）、列表、恢复（冲突 409 / rename / overwrite）、彻底删除、清空、过期清理。
- `cmd/yu-storage-shares.go`：分享记录、创建/列表/撤销、范围判断 `yuShareAllows` / `yuShareFolderRoot`、公开接口处理、提取码失败限流、分享链接地址（回环地址换成局域网 IP）。
- `cmd/yu-storage-zip.go`：打包计划（上限 5000 个 / 2 GiB）、一次性令牌（60 秒）、流式 zip（Store 不压缩）。
- `cmd/yu-storage-jobs.go`：后台任务（等待 3 秒、保留 10 分钟）。
- `cmd/yu-storage-audit.go`：操作记录缓冲（5 秒或 200 条落盘）、合并上传、按天 jsonl、查询、按保留天数清理。
- `cmd/yu-storage-meta.go`：`yuMeta` 接口（Read/Write/Delete/List/Lock）+ 对象层实现（`readConfig`/`saveConfig`/`deleteConfig` + 命名空间锁）；JSON 文档读改写帮助函数。
- `cmd/yu-storage-stats.go`：容量统计（数据用量扫描结果 + 按需重算缓存）。
- 测试：`cmd/yu-storage-fake_test.go`（内存 `yuS3`、内存 `yuMeta`）、`yu-storage-objects_test.go`、`yu-storage-trash_test.go`、`yu-storage-shares_test.go`、`yu-storage-zip_test.go`、`yu-storage-jobs_test.go`、`yu-storage-audit_test.go`。

**后端（修改）**
- `cmd/yu-console-api.go`：`/api/v1/yu/share/` 在鉴权前分流；`/api/v1/yu/storage/` 鉴权后分流。
- `cmd/yu-console-middleware.go`：`/s/<code>` 302 到 `/#/s/<code>`；启动后台循环 `yuStorageStart`。

**前端 `web-console/`（新增）**
- `src/api/storage.ts`：类型 + 接口（与 rpa 同名函数，路径改为 `/yu/storage/...`；下载地址同步拼接；上传 `PUT` 带进度）。
- `src/api/share.ts`：公开分享接口。
- `src/views/storage/{index.vue,utils.ts,useUploadQueue.ts}`、`src/views/storage/components/{AuditDrawer,ConflictModal,DeleteBucketModal,MoveModal,PreviewDrawer,ShareModal,SharesDrawer,TrashDrawer,UploadPanel}.vue`。
- `src/views/share/index.vue`：公开分享页。
- `src/router/routes/modules/storage.ts`：`/storage/index`，绿色，所有登录用户可见，orderNo 20。
- `src/router/routes/basic.ts`（改）+ `src/router/guard/permissionGuard.ts`（改）：`/s/:code` 免登录。
- `src/locales/lang/{zh-CN,en}/yu.json`（改）：`storage.*`、`share.*`；`routes/yu.json`（改）：`storage`。

---

## 接口约定（前后端共同遵守）

已登录，前缀 `/api/v1/yu/storage`。JSON 字段名沿用 rpa（前端组件可原样搬）：

| 方法 | 路径 | 请求 | 响应 |
| --- | --- | --- | --- |
| GET | `/buckets` | | `[{name, created}]`（隐藏 `yu-trash`） |
| POST | `/buckets` | `{name}` | `{ok, bucket}`；已存在 409 |
| DELETE | `/buckets/{name}?confirm=` | | `{job}` |
| GET | `/{b}/objects?prefix=` | | `{files:[{name,size,lastModified}], folders:[...]}` |
| DELETE | `/{b}/objects` | `{paths}` | `{job}`，结果 `{entries, objects}` |
| PUT | `/{b}/upload?path=` | 文件内容 | `{ok, path}` |
| GET | `/{b}/download?path=&inline=1` | | 文件流 |
| POST | `/{b}/folder` | `{name, prefix}` | `{ok, path}`；已存在 409 |
| POST | `/{b}/exists` | `{paths}` | `{existing:[...], suggestions:{key: 新key}}` |
| POST | `/{b}/move` | `{items:[{src,dst,overwrite?}], dest_bucket, copy}` | `{job}`；冲突 409 `{error, conflicts}` |
| POST | `/{b}/rename` | `{path, new_name}` | `{job}`；冲突 409 |
| GET | `/{b}/stat?path=` | | `{name,size,etag,md5,contentType,lastModified,uploader,uploaderName}` |
| GET | `/{b}/text?path=` | | `{binary,size,text?,encoding?,truncated?}`（上限 1 MB） |
| POST | `/{b}/zip` | `{paths, prefix}` | `{url, filename, count, size}`；超限 413 |
| GET | `/_zip/{token}` | | zip 流 |
| POST | `/{b}/shares` | `{paths, prefix, ttl, password}` | ShareRecord |
| GET | `/_shares?mine=1` | | `{items:[ShareRecord], ttl_options:[3600,86400,604800,2592000,0]}` |
| DELETE | `/_shares/{code}` | | `{ok}` |
| GET | `/_search?q=&bucket=` | | `{results:[{bucket,name,isFolder,size?,lastModified?}], truncated}` |
| GET | `/_stats?refresh=` | | `{buckets:{name:{size,count}}, trash:{size,count}, total:{size,count}, computing, updated_at, retention_days}` |
| GET | `/_jobs/{id}` | | `{job}` |
| GET / DELETE | `/_trash` | | `{items, retention_days}` / `{ok, purged}` |
| POST | `/_trash/{id}/restore` | `{mode}` | `{job}`，结果 `{objects, path}`；冲突 409 `{error, suggestion}` |
| DELETE | `/_trash/{id}` | | `{ok}` |
| GET | `/_audit?bucket=&user=&action=&q=&limit=` | | `{items:[AuditEntry], actions:[...]}` |

`ShareRecord`：`code, bucket, items, base_prefix, title, created_by, created_by_name, created_at, expires_at|null, password, downloads, last_access, expired, url`。
`JobInfo`：`id, kind, status(running|done|error), done, total, note, result, error`。
`TrashEntry`：`id, kind(item|bucket), bucket, path, name, is_folder, size, count, deleted_by, deleted_by_name, deleted_at, expires_at`。
`AuditEntry`：`ts, action, user, name, ip, bucket, paths, count, detail`。动作：`upload download zip delete purge restore move copy rename mkdir bucket_create bucket_delete share_create share_revoke share_download`。

公开，前缀 `/api/v1/yu/share/{code}`：

| 方法 | 路径 | 响应 |
| --- | --- | --- |
| GET | `?prefix=` | `{code, title, expires_at, needs_password, single_file?, prefix, crumbs:[{name,prefix}], rows:[{key,name,folder,size?,lastModified?}]}`；有密码未验证时只返回 `{code,title,expires_at,needs_password:true}`；不存在 404，过期 410 |
| POST | `/verify` `{password}` | `{ok}` + Cookie `yu_share_<code>`（HMAC 签名，HttpOnly，Path=/api/v1/yu/share/<code>）；错误 403；限流 429 |
| GET | `/download?path=` | 文件流（`path` 必须在分享范围内且不是文件夹） |
| GET | `/zip?prefix=` | zip 流（`prefix` 为空打包全部条目） |

错误响应统一 `{error, code}`（与阶段 1 `yuError` 一致），409 时附带 `conflicts` 或 `suggestion`。

---

### Task 1：基础设施——元数据、后台任务、操作记录（TDD）

**Files:** 新建 `cmd/yu-storage-meta.go`、`cmd/yu-storage-jobs.go`、`cmd/yu-storage-audit.go`、`cmd/yu-storage-fake_test.go`、`cmd/yu-storage-jobs_test.go`、`cmd/yu-storage-audit_test.go`

**Interface:**

```go
type yuMeta interface {
    Read(ctx context.Context, name string) ([]byte, error) // 不存在返回 errConfigNotFound
    Write(ctx context.Context, name string, data []byte) error
    Delete(ctx context.Context, name string) error
    List(ctx context.Context, prefix string) ([]string, error)
    Lock(ctx context.Context, name string) (unlock func(), err error)
}
func yuMetaUpdateJSON[T any](ctx context.Context, m yuMeta, name string, fn func(*T) error) error
func yuMetaLoadJSON[T any](ctx context.Context, m yuMeta, name string) (T, error)

type yuJob struct { ID, Kind, Status, Note, Error string; Done, Total int; Result any }
type yuProgress interface { SetTotal(n int); Step() }
func (s *yuJobs) Run(kind string, fn func(p yuProgress) (any, error)) yuJob // 3 秒内完成返回 done/error，否则 running
func (s *yuJobs) Get(id string) (yuJob, bool)

type yuAuditEntry struct { TS time.Time; Action, User, Name, IP, Bucket string; Paths []string; Count int; Detail string }
func (a *yuAudit) Record(e yuAuditEntry)      // 合并连续 upload
func (a *yuAudit) Flush(ctx context.Context) error
func (a *yuAudit) Query(ctx context.Context, f yuAuditFilter) ([]yuAuditEntry, error)
func (a *yuAudit) Prune(ctx context.Context, keepDays int) error
```

- [ ] **Step 1：** 写测试：jobs 快任务直接 done、慢任务 running 后可 Get 到进度并最终 done、出错 error、过期清理；audit 合并上传（同人同桶 10 秒内合并、换人不合并、paths 截到 50）、Flush 后按天写入 jsonl、Query 过滤（bucket/user/action/q，新的在前，limit）、Prune 删掉超过保留天数的文件。
- [ ] **Step 2：** 跑测试看失败，再实现，跑到通过：`go test ./cmd -run 'TestYuJobs|TestYuAudit' -count=1`。

### Task 2：S3 抽象与对象操作（TDD）

**Files:** 新建 `cmd/yu-storage-s3.go`、`cmd/yu-storage-objects.go`、`cmd/yu-storage-objects_test.go`

**Interface:**

```go
type yuObj struct { Key string; Size int64; LastModified time.Time; IsDir bool; ETag, ContentType string; Meta map[string]string }
type yuS3 interface {
    ListBuckets(ctx) ([]yuBucket, error)
    BucketExists(ctx, bucket) (bool, error)
    MakeBucket(ctx, bucket) error
    RemoveBucket(ctx, bucket) error
    List(ctx, bucket, prefix string, recursive bool) ([]yuObj, error)
    Stat(ctx, bucket, key) (yuObj, error)
    Copy(ctx, srcBucket, srcKey, dstBucket, dstKey string) error   // 以 / 结尾的占位符直接新建空对象
    PutEmpty(ctx, bucket, key) error
    Remove(ctx, bucket string, keys []string) (failed []string, err error) // err 为第一个失败原因
}
func yuSplitExt(name string) (stem, ext string)            // 识别 .tar.gz/.tar.bz2/.tar.xz
func yuUniqueKey(key string, taken map[string]bool) string  // "a (1).txt"、"dir (1)/"
func yuExistsWithSuggestions(ctx, s yuS3, bucket string, keys []string) (existing []string, suggestions map[string]string, err error)
func yuPlanMove(ctx, s yuS3, srcBucket string, items []yuMoveItem, dstBucket string) ([][2]string, error) // 冲突返回 409 + conflicts
func yuExecMove(ctx, s yuS3, srcBucket, dstBucket string, plan [][2]string, copy bool, p yuProgress) (int, error) // 先全部复制再删源
func yuDecodeText(data []byte, truncated bool) (text, encoding string) // BOM / UTF-8（容忍截断处半个字符）/ GB18030
func yuCheckObjectPath(path string) error  // 非空、不以 / 开头或结尾、无空段与 . / .. 段
```

- [ ] **Step 1：** 写测试（用内存 `yuS3`）：重名建议（文件、文件夹、复合扩展名、同批次互不冲突）、移动计划（冲突 409 带 conflicts、overwrite 放行、文件夹不能移进自己、文件夹展开）、执行移动后源删除/复制源保留、文本解码（UTF-8、BOM、截断半字符、GB18030、二进制判断）、路径校验。
- [ ] **Step 2：** 实现 `yuMinioS3`（`ComposeObject` 处理大于 5 GiB 的复制，`RemoveObjects` 收集失败项）和上面的纯逻辑，跑测试到通过。

### Task 3：回收站（TDD）

**Files:** 新建 `cmd/yu-storage-trash.go`、`cmd/yu-storage-trash_test.go`

**Interface:**

```go
const yuTrashBucket = "yu-trash"
type yuTrash struct { meta yuMeta; root yuS3; now func() time.Time; retention func() time.Duration }
func (t *yuTrash) TrashItems(ctx, user yuS3, bucket string, paths []string, who string, p yuProgress) (entries, objects int, err error)
func (t *yuTrash) TrashBucket(ctx, user yuS3, bucket, who string, p yuProgress) (objects int, err error)
func (t *yuTrash) List(ctx, who string, admin bool) ([]yuTrashEntry, error)
func (t *yuTrash) PlanRestore(ctx, id, mode, who string, admin bool) (yuTrashEntry, string, error)
func (t *yuTrash) Restore(ctx, e yuTrashEntry, target string, p yuProgress) (int, error)
func (t *yuTrash) Purge(ctx, id, who string, admin bool) (yuTrashEntry, error)
func (t *yuTrash) Empty(ctx, who string, admin bool) (int, error)
func (t *yuTrash) PurgeExpired(ctx) (int, error)
```

流程：root 复制到 `yu-trash/<id>/<key>` → 写索引 → 用户客户端删除原对象。全部被拒：删掉复制品、撤销索引、返回 403；部分被拒：只保留删成功的部分并调整条目大小/数量，返回 403 说明。删桶：对象全部删掉后用户 `RemoveBucket`，被拒则用 root 把对象复制回去并撤销条目。

- [ ] **Step 1：** 写测试：正常移入（索引字段、原对象消失、复制品在）、全部被拒回滚、部分被拒、删桶及删桶被拒回滚；普通用户只看到自己的条目、不能恢复/彻底删除别人的（403）；恢复：原位置空闲直接恢复、被占用 409 带 suggestion、rename 换名、overwrite 覆盖、原桶不存在时重建；整桶恢复与合并；过期清理；清空只清自己的（管理员清全部）。
- [ ] **Step 2：** 实现，跑测试到通过。

### Task 4：打包与分享（TDD）

**Files:** 新建 `cmd/yu-storage-zip.go`、`cmd/yu-storage-shares.go`、`cmd/yu-storage-zip_test.go`、`cmd/yu-storage-shares_test.go`

**Interface:**

```go
type yuZipEntry struct { Key, Name string; Size int64; Modified time.Time }
func yuZipPlan(ctx, s yuS3, bucket string, paths []string, prefix string) ([]yuZipEntry, error) // 413 超限，空文件夹 400
func yuZipName(bucket string, paths []string, now time.Time) string
func yuZipWrite(ctx, w io.Writer, get func(key string) (io.ReadCloser, error), entries []yuZipEntry) error
func (z *yuZipTokens) Create(user, bucket string, entries []yuZipEntry, filename string) string
func (z *yuZipTokens) Take(token, user string) (yuZipTicket, bool) // 一次性、60 秒、必须同一用户

type yuShare struct { Code, Bucket, BasePrefix, Title, CreatedBy, Password string; Items []string; CreatedAt time.Time; ExpiresAt *time.Time; Downloads int; LastAccess *time.Time }
func yuShareFolderRoot(s yuShare, prefix string) string // prefix 落在哪个被分享的文件夹里
func yuShareAllows(s yuShare, key string) bool         // 拒绝 ".."、"./"、"//" 等越界路径
func yuShareURL(r *http.Request, code string) string   // 回环地址换成局域网 IP
```

- [ ] **Step 1：** 写测试：打包计划（文件夹展开、zip 内路径相对当前目录、超数量/大小 413、空文件夹报错）、令牌一次性/过期/换用户无效、zip 写出后可被 `archive/zip` 读回且内容一致；分享范围（条目本身、文件夹子路径放行，前缀越界、`..`、兄弟目录拦截）、过期判断、提取码校验与限流、分享链接地址替换回环地址。
- [ ] **Step 2：** 实现，跑测试到通过。

### Task 5：路由接线、搜索、统计、冒烟

**Files:** 新建 `cmd/yu-storage-api.go`、`cmd/yu-storage-stats.go`；改 `cmd/yu-console-api.go`、`cmd/yu-console-middleware.go`

- [ ] **Step 1：** `yu-storage-api.go`：解析 `/api/v1/yu/storage/<seg>/...` 分派；`yu-trash` 作为桶名一律 403；管理员判断按需调用 `mc.AccountInfo` + `yuPolicyIsAdmin`；下载设置 `Content-Disposition`（`filename*=UTF-8''`）、`X-Content-Type-Options: nosniff`，inline 时 html/svg/xml/js 改 `text/plain`，非 PDF 加 `Content-Security-Policy: sandbox`。
- [ ] **Step 2：** 搜索（只搜用户 `ListBuckets` 可见的桶，500 条截断）、统计（`loadDataUsageFromBackend` 取桶用量，过滤成用户可见的桶；`refresh` 时后台用 root 递归列举重算并缓存，`computing` 标志；回收站用量按可见条目求和）。
- [ ] **Step 3：** `handleYuAPI` 接线；SPA 对 `/s/<code>` 302；`yuStorageStart` 起后台循环（等对象层就绪后：每 5 秒刷操作记录、每小时清过期回收站、每天清旧操作记录）。
- [ ] **Step 4：** `go vet ./cmd` 只看新文件无告警；`go build` 出 `dist/local/minio.exe`；在 9200/9201 起临时服务，用 PowerShell 跑一遍：建桶、上传（含中文名）、列表、下载（Range）、新建文件夹、重名检测、移动冲突 409、重命名、属性、文本预览、打包下载、删除进回收站与恢复、分享（带提取码、过期）、公开访问越界 403、搜索、统计、操作记录；普通用户删除无权限对象返回 403 且原对象仍在。

### Task 6：前端接口层、工具、路由与文案

**Files:** 新建 `src/api/storage.ts`、`src/api/share.ts`、`src/views/storage/utils.ts`、`src/views/storage/useUploadQueue.ts`、`src/router/routes/modules/storage.ts`；改 `src/locales/lang/{zh-CN,en}/yu.json`、`routes/yu.json`

- [ ] **Step 1：** `storage.ts` 按上面的接口约定写；`downloadUrl(bucket, path, inline)` 同步拼接 `/api/v1/yu/storage/...`；`uploadObject(bucket, path, file, onProgress, signal)` 用 `http.put`，`timeout: 0`。
- [ ] **Step 2：** `utils.ts` 从 rpa 移植，去掉平台徽标与安装包逻辑，`TRASH_BUCKET='yu-trash'`，`formatDate` 跟随当前语言，`runJob/waitJob` 文案走 i18n；`useUploadQueue.ts` 改为直接 PUT 到控制台。
- [ ] **Step 3：** 路由 `/storage/index`（`StorageIndex`，`meta.color: 'green'`，无 roles，orderNo 20）；中英文案。

### Task 7：存储页与组件移植

**Files:** 新建 `src/views/storage/index.vue` 与 `components/*.vue`（9 个）

- [ ] **Step 1：** 按 rpa 原样移植结构、交互和样式（变量体系一致），删掉平台安装包相关代码；所有文案换 `t('yu.storage.…')`；`Intl.Collator` 与日期格式跟随语言；审计抽屉的动作名用 `t('yu.storage.actions.<key>')`。
- [ ] **Step 2：** `vue-tsc` 只看新文件无错误；dev 下手动走一遍。

### Task 8：公开分享页

**Files:** 新建 `src/views/share/index.vue`；改 `src/router/routes/basic.ts`、`src/router/guard/permissionGuard.ts`

- [ ] **Step 1：** 路由 `/s/:code`（不进布局、免登录、白名单）；页面：品牌头 + 语言切换；提取码输入；单文件卡片（下载）；文件夹逐级浏览（面包屑、单个下载、打包下载）；过期/不存在/撤销的明确提示。

### Task 9：嵌入与端到端验证

- [ ] **Step 1：** `pnpm build:embed`；`go build` 出 `dist/local/minio.exe`；9200/9201 起服务。
- [ ] **Step 2：** Playwright 脚本 `.tmp/e2e/storage.cjs`：root 登录 → 文件存储 → 新建桶 → 上传文件和文件夹 → 冲突处理（保留两者）→ 新建文件夹 → 移动/复制/重命名 → 预览文本与图片 → 打包下载 → 分享（提取码）→ 新上下文打开公开页、输入提取码、下载 → 删除进回收站 → 恢复 → 删桶输入确认 → 操作记录；普通用户登录只看到自己有权限的桶；四套主题 × 中英文截图存档；无页面错误。
- [ ] **Step 3：** 提交。
