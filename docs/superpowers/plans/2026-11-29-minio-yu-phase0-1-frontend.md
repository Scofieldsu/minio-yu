# MinIO Yu 阶段 0–1：快照提交 + Vue 前端基座 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 把未提交的现有工作快照入库，然后用 at-web-theme-kit starter 替换 React 版 `web-console/`，做出带四套主题、中英文切换、统一登录、概览、访问控制（用户/组/策略/访问密钥）和 MinIO 配置页的 Vue 控制台，并嵌入 minio 二进制。

**Architecture:** `web-console/` 换成 Vue 3 + Vben + Ant Design Vue（kit starter 原样复制后裁剪）。前端用两个 axios 实例直连现有后端：console 自带接口 `/api/v1/*`（登录、会话、admin info）和 Yu 扩展接口 `/api/v1/yu/*`（IAM、配置、容量）。认证沿用 console 的 HttpOnly cookie，Vben 的 token 只作"已登录"标记。新增后端接口 `GET /api/v1/yu/whoami` 返回账号名和是否管理员，前端据此给路由打角色（`admin`/`user`）控制菜单。构建产物复制到 `pkg/yuconsoleassets/dist` 由 `go:embed` 打进 minio。

**Tech Stack:** Go 1.26 / madmin-go v3 / minio pkg policy；Vue 3.3 + Vben 2.11.5 + Ant Design Vue 4 + vue-i18n + Vite 4；pnpm 9。

**Global Constraints:**
- 设计规范：`docs/superpowers/specs/2026-11-29-minio-yu-console-launcher-design.md`；样式规则：kit 的 `docs/core-rules.md`（颜色只走 token、页面根 `.page`、单根元素、`sec-title tint-*`、卡片无阴影）。
- 所有用户可见文案走 i18n（`zh-CN` 默认、`en`），不在模板里写死中文。
- 不提交运行时产物：`.tmp/`、`dist/`、`run/`、`launcher/config.env`、`launcher/logs/`、`.claude/`、`web-console/node_modules`。
- 本机 9000/9001 被无关的 NSSM `MinIO` 服务占用，不碰它；本地验证用 9200/9201。
- Windows 构建环境：`$env:TEMP=$env:TMP="<repo>\.tmp\build"`（esbuild 临时目录权限问题）；Go 用真实缓存 `GOMODCACHE=$env:USERPROFILE\go\pkg\mod`、`GOCACHE=$env:LOCALAPPDATA\go-build`、`GOPROXY=off`、`GOFLAGS=-mod=mod`。
- 后端 IAM 接口的请求/响应格式以现有 `web-console/src/api/yu-api.ts` 为准（已和 Go 端对齐），迁移时不改后端格式。

---

## 文件结构

**后端（新增/修改）**
- `cmd/yu-console-api-whoami.go`（新）：`yuHandleWhoami`、纯函数 `yuPolicyIsAdmin(policyJSON []byte) bool`、响应结构 `yuWhoami`。
- `cmd/yu-console-api-whoami_test.go`（新）：`yuPolicyIsAdmin` 表驱动测试。
- `cmd/yu-console-api.go`（改）：路由 `whoami`。
- `.gitignore`（改）：`/dist/`、`/.tmp/`、`/run/`、`launcher/config.env`、`launcher/logs/`。

**前端 `web-console/`（整体替换为 kit starter，再做以下改动）**
- 删除：`src/views/example/**`、`src/api/example/**`、`src/router/routes/modules/example.ts`、`src/store/modules/env.ts` 及 `EnvBadge` 引用、头部 `AppLauncher`、`mock/` 中业务假数据。
- `src/api/http.ts`（新）：原始 JSON axios 实例 `http`（baseURL `/api/v1`，`withCredentials`，401 → 登出跳登录），`errMsg(err)`。
- `src/api/types.ts`（新）：从 React 版 `types.ts` 迁移 + `Whoami`。
- `src/api/console.ts`（新）：`login/logout/getSession/getAdminInfo`。
- `src/api/yu.ts`（新）：从 `yu-api.ts` 迁移全部函数 + `getWhoami`。
- `src/api/sys/user.ts`（改）：`loginApi/getUserInfo/doLogout/getPermCode` 改调真实接口。
- `src/store/modules/user.ts`（改）：去掉 env store，登录错误透传。
- `src/router/guard/permissionGuard.ts`（改）：去掉 env 相关逻辑（如有）。
- `src/enums/roleEnum.ts`（改）：`ADMIN='admin'`、`USER='user'`、`ROOT='root'`。
- `src/router/routes/modules/{dashboard,iam,system,dev}.ts`（新）。
- `src/views/dashboard/index.vue`（新）。
- `src/views/iam/{IamHub.vue,tabs/Users.vue,tabs/Groups.vue,tabs/Policies.vue,tabs/AccessKeys.vue,components/*.vue,templates.ts}`（新）。
- `src/views/system/config/{index.vue,ConfigTarget.vue}`（新）。
- `src/views/sys/login/{Login.vue,LoginForm.vue}`（改）：品牌和 Access Key/Secret Key 文案，i18n。
- `src/layouts/default/header/index.vue`（改）：加 `AppLocalePicker`，去 `EnvBadge`/`AppLauncher`，"登录"走 i18n。
- `src/components/Patterns/StickySaveBar.vue`（改）：默认文案走 i18n。
- `src/locales/lang/{zh-CN,en}/yu.json`（新）：业务文案；`routes/` 下菜单名。
- `vite.config.ts`（改）：dev 代理 `/api`、`/ws` → `VITE_PROXY_TARGET`（默认 `http://127.0.0.1:9201`）。
- `.env`（改）：标题 `MinIO Yu`。
- `scripts/embed.mjs`（新）+ `package.json` 脚本 `build:embed`：构建后复制 `dist/` → `../pkg/yuconsoleassets/dist`（保留 `.gitkeep`）。

---

### Task 0：快照提交（阶段 0）

**Files:** `.gitignore`

- [ ] **Step 1：** 查看 `git status --short`，确认未跟踪/修改清单；`.gitignore` 追加：

```gitignore
/dist/
/.tmp/
/run/
launcher/config.env
launcher/logs/
```

- [ ] **Step 2：** `git add -A -- . ':!.claude'`，再 `git status --short` 确认没有 `config.env`、`logs/`、`.tmp/`、`dist/`、`node_modules` 被暂存。
- [ ] **Step 3：** 提交 `chore: snapshot existing minio-yu work before console rebuild`。

### Task 1：后端 whoami 接口（TDD）

**Files:** 新建 `cmd/yu-console-api-whoami.go`、`cmd/yu-console-api-whoami_test.go`；改 `cmd/yu-console-api.go`

**Interface:**

```go
// GET /api/v1/yu/whoami
type yuWhoami struct {
    AccessKey string            `json:"accessKey"` // 父账号名（STS 会话归属的用户）
    IsAdmin   bool              `json:"isAdmin"`   // 生效策略允许 admin:CreateUser
    IsRoot    bool              `json:"isRoot"`
    Buckets   []yuWhoamiBucket  `json:"buckets"`
}
type yuWhoamiBucket struct {
    Name    string `json:"name"`
    Size    uint64 `json:"size"`
    Objects uint64 `json:"objects"`
    Read    bool   `json:"read"`
    Write   bool   `json:"write"`
}
func yuPolicyIsAdmin(policyJSON []byte) bool
```

- [ ] **Step 1：写失败测试** `yuPolicyIsAdmin`：consoleAdmin 内置策略 JSON → true；readwrite 策略 → false；`{"Statement":[{"Effect":"Allow","Action":["admin:*"]}]}` → true；带 `Deny admin:CreateUser` 的策略 → false；非法 JSON → false。
- [ ] **Step 2：** `go test ./cmd -run TestYuPolicyIsAdmin` 确认编译失败/测试失败。
- [ ] **Step 3：实现**：`policy.ParseConfig(bytes.NewReader(b))` 后 `p.IsAllowed(policy.Args{Action: policy.CreateUserAdminAction, ConditionValues: map[string][]string{}})`；`yuHandleWhoami` 用 `mc.AccountInfo(ctx, madmin.AccountOpts{})`，`IsRoot = info.AccountName == globalActiveCred.AccessKey`，`IsAdmin = IsRoot || yuPolicyIsAdmin(info.Policy)`，Buckets 映射 `info.Buckets`（`Access.Read/Write`）。
- [ ] **Step 4：** `handleYuAPI` 的分发里加 `case "whoami"`（GET），放在其他资源前。
- [ ] **Step 5：** `go test ./cmd -run TestYuPolicyIsAdmin -count=1` 通过；`go vet ./cmd` 无新告警。
- [ ] **Step 6：** 提交 `feat(yu-api): add whoami endpoint for role detection`。

### Task 2：用 kit starter 替换 web-console

**Files:** `web-console/**`

- [ ] **Step 1：** 删除旧 `web-console/`（已在快照里），从 `at-web-theme-kit/starter` 复制，排除 `node_modules`、`dist`、`.gstack`、`.tmp`。
- [ ] **Step 2：** `package.json` 的 `name` 改 `minio-yu-console`；`.env` 标题 `MinIO Yu`；`.env.development` 保留 `VITE_PUBLIC_PATH=/`。
- [ ] **Step 3：** `vite.config.ts` 设置：

```ts
server: {
  proxy: {
    '/api': { target: process.env.VITE_PROXY_TARGET || 'http://127.0.0.1:9201', changeOrigin: true, ws: true },
    '/ws': { target: process.env.VITE_PROXY_TARGET || 'http://127.0.0.1:9201', changeOrigin: true, ws: true },
  },
},
```

- [ ] **Step 4：** 删除 example 视图/API/路由/env store/EnvBadge/AppLauncher 引用，`PageEnum.BASE_HOME='/dashboard'`。
- [ ] **Step 5：** `pnpm install --offline`（失败则 `--prefer-offline`），`pnpm build` 通过（此时首页可以是空概览占位）。
- [ ] **Step 6：** 提交 `feat(web): replace React console with at-web-theme-kit starter`。

### Task 3：HTTP 客户端、类型、接口迁移与统一登录

**Files:** `src/api/{http,types,console,yu}.ts`、`src/api/sys/user.ts`、`src/store/modules/user.ts`、`src/enums/roleEnum.ts`、`src/views/sys/login/*`

**Interfaces（关键代码）：**

```ts
// src/api/http.ts
export const http = axios.create({ baseURL: '/api/v1', withCredentials: true, timeout: 60000 });
http.interceptors.response.use((r) => r, (err) => {
  const url = err.config?.url || '';
  if (err.response?.status === 401 && !url.endsWith('/login')) useUserStoreWithOut().logout(false);
  return Promise.reject(err);
});
export function errMsg(err: unknown): string // 优先 response.data.error / detailedMessage / message
```

```ts
// src/api/sys/user.ts
export async function loginApi(p: LoginParams): Promise<LoginResultModel> {
  await consoleLogin({ accessKey: p.username, secretKey: p.password });
  return { token: 'cookie', userId: p.username, role: { roleName: '', value: '' } } as any;
}
export async function getUserInfo(): Promise<GetUserInfoModel> {
  const me = await getWhoami();
  const roles = [{ roleName: me.isAdmin ? 'admin' : 'user', value: me.isAdmin ? 'admin' : 'user' }];
  if (me.isRoot) roles.push({ roleName: 'root', value: 'root' });
  return { userId: me.accessKey, username: me.accessKey, realName: me.accessKey, avatar: '', roles };
}
```

- [ ] **Step 1：** 写 `http.ts`、`types.ts`（迁移 React 版类型 + `Whoami`）、`console.ts`、`yu.ts`（逐个迁移 `yu-api.ts` 函数，保持 URL/请求体不变）。
- [ ] **Step 2：** 改 `api/sys/user.ts`、`store/modules/user.ts`（`afterLoginAction` 去 env；登录失败抛出 `Error(t('sys.login.loginFailed'))` 由表单显示；`logout` 调 `doLogout` 失败也继续清本地）。
- [ ] **Step 3：** 登录页：标题"MinIO Yu 对象存储"、字段占位"Access Key / Secret Key"、大写提示走 i18n；左侧品牌区文案换成 MinIO Yu。
- [ ] **Step 4：** `pnpm build` 通过；提交 `feat(web): console cookie login and API clients`。

### Task 4：外壳、菜单路由、中英文

**Files:** `src/router/routes/modules/*.ts`、`src/layouts/default/header/index.vue`、`src/locales/lang/{zh-CN,en}/{yu.json,routes/yu.json}`、`StickySaveBar.vue`

**路由：**

| 路由 | 组件 | meta |
|---|---|---|
| `/dashboard` | `views/dashboard/index.vue` | title `routes.yu.dashboard`，color indigo，order 1 |
| `/iam/users|groups|policies|access-keys` | `views/iam/IamHub.vue` | hub `iam`，tab key，color violet，roles `['admin']`，父级 title `routes.yu.iam` |
| `/system/config` | `views/system/config/index.vue` | color blue，roles `['admin']`，父级 title `routes.yu.system` |
| `/dev/tokens` | kit 的 DesignTokens 页 | hideMenu，样式核对用 |

- [ ] **Step 1：** 写路由模块；`RoleEnum` 增加 `ADMIN/USER/ROOT`。
- [ ] **Step 2：** 头部加 `AppLocalePicker`（`showText=false`、`reload=false`），删 EnvBadge/AppLauncher，"登录"改 `t('sys.login.loginButton')`。
- [ ] **Step 3：** `zh-CN/yu.json`、`en/yu.json`：迁移 React 版 `zh.json/en.json/zh-iam.json/en-iam.json` 的键（`dashboard/users/groups/policies/accessKeys/settings/common`），新增菜单名 `routes/yu.json`。
- [ ] **Step 4：** `StickySaveBar` 默认文案改用 `t('yu.common.*')`。
- [ ] **Step 5：** `pnpm build` 通过；提交 `feat(web): menus, routes and zh/en locale`。

### Task 5：概览页

**Files:** `src/views/dashboard/index.vue`

- [ ] **Step 1：** 页面结构：`.page` 根；顶部统计卡（可见存储桶数、对象数、已用容量——来自 `whoami.buckets` 求和，所有用户可见）；管理员额外显示"集群容量"进度条（`/yu/capacity`）和服务器数（`/admin/info`）；存储桶列表表格（名称、大小、对象数、读/写权限标签）。
- [ ] **Step 2：** `pnpm build` 通过；提交 `feat(web): dashboard`。

### Task 6：访问控制中心页（四个标签）

**Files:** `src/views/iam/**`

行为与 React 版逐项对应：

| 标签 | 列 | 操作 |
|---|---|---|
| 用户 | 用户名、状态 | 创建（用户名+密码）、启用/禁用、删除确认 |
| 组 | 组名、成员数、策略 | 创建（名称+成员多选+策略多选，创建后 attach）、编辑（启用开关、成员/策略按差异增删）、删除 |
| 策略 | 策略名、类型（内置/自定义） | 创建/编辑（JSON 文本 + 模板插入 + 桶名 + JSON 校验）、附加到用户/组、删除（内置不可编辑/删除） |
| 访问密钥 | Access Key、名称、所属用户、状态、过期时间（1970 视为永不过期） | 按用户筛选、创建（目标用户+名称，结果只显示一次 Secret 并可复制）、启用/禁用、删除 |

- [ ] **Step 1：** `IamHub.vue` 用 `FlowTabs`，标签状态点：有禁用用户时用户标签 `warn`。
- [ ] **Step 2：** 四个标签组件 + 弹窗组件（`a-modal` + `a-form`；多选用 `a-select mode="multiple"`；危险操作 `Modal.confirm`）。
- [ ] **Step 3：** `templates.ts` 原样迁移。
- [ ] **Step 4：** `pnpm build` 通过；提交 `feat(web): IAM hub (users, groups, policies, access keys)`。

### Task 7：MinIO 配置页

**Files:** `src/views/system/config/{index.vue,ConfigTarget.vue}`

- [ ] **Step 1：** 左侧子系统列表（常用顺序 `region, site, storage_class, compression, scanner, api, heal, audit_webhook, audit_kafka, logger_webhook, logger_kafka`，其余按字母），右侧每个 target 一张表单卡；字段：key、必填标签、环境变量覆盖标签（禁用输入）、`sensitive` 用密码框、描述。
- [ ] **Step 2：** 修改后显示 `StickySaveBar`（计数=改动字段数，放弃=还原）；`useUnsavedGuard` 防切走丢改动；"重置为默认值"二次确认；返回 `restart=true` 时提示需重启。
- [ ] **Step 3：** `pnpm build` 通过；提交 `feat(web): MinIO config page`。

### Task 8：嵌入与端到端验证

**Files:** `web-console/scripts/embed.mjs`、`web-console/package.json`

- [ ] **Step 1：** `embed.mjs`：清空 `../pkg/yuconsoleassets/dist`（保留 `.gitkeep`），复制 `dist/**`；`package.json` 加 `"build:embed": "pnpm build && node scripts/embed.mjs"`。
- [ ] **Step 2：** `pnpm build:embed`；`go build -o dist/local/minio.exe .`。
- [ ] **Step 3：** 用临时目录和临时凭据启动：`dist/local/minio.exe server .tmp/e2e-data --address 127.0.0.1:9200 --console-address 127.0.0.1:9201`。
- [ ] **Step 4：** 浏览器验证：root 登录 → 概览数据；访问控制四个标签增删改各走一遍（建测试用户/组/策略/密钥后删掉）；配置页改 `scanner speed` 并还原；四套主题和中英文切换无错位；用新建的非管理员用户登录，菜单只有概览。
- [ ] **Step 5：** 停掉 9200/9201 进程，清理 `.tmp/e2e-data`；提交 `build(web): embed script`（`pkg/yuconsoleassets/dist` 产物不入库）。

---

## 自检

- 规范覆盖：阶段 1 范围（kit 基座、四主题、中英文、登录、IAM 四页、MinIO 配置页）均有任务；文件存储（阶段 2）、启动器与系统服务页（阶段 3）、脚本与发布（阶段 4）不在本计划内。
- 规范中"开发代理指向 127.0.0.1:9001"在阶段 3 启动器完成后才成立，本阶段代理默认 9201，可用 `VITE_PROXY_TARGET` 覆盖。
- 类型一致：`Whoami` 字段与 Go `yuWhoami` JSON 标签一致；角色值 `admin/user/root` 与 `RoleEnum`、路由 `meta.roles` 一致。
