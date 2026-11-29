# MinIO Yu Console - 管理功能设计方案

**日期：** 2026-11-22  
**状态：** 设计阶段  
**作者：** Claude  
**基线：** Phase 1 (登录、用户管理、基础架构) 已完成

---

## 一、执行摘要

### 目标

完成 Yu Console 的核心 IAM 管理功能，填补现有缺口：
1. **组管理** - 创建/编辑/删除组，管理组成员和策略
2. **策略管理** - 可视化策略编辑器，支持自定义和预设策略
3. **访问密钥管理** - Service Account 生命周期管理
4. **系统设置** - 区域配置、站点复制、存储类配置

### 设计原则

1. **对标优秀产品**
   - **MinIO Console** - IAM 管理的完整性标杆
   - **RustFS** - 配置管理的简洁性参考
   - **AWS IAM Console** - 策略编辑器的交互模式

2. **API 优先**
   - 先定义 RESTful API，再构建 UI
   - 每个 API 响应结构与 madmin-go 返回值精确对应

3. **渐进式增强**
   - Phase 2 先实现 CRUD，后续迭代增强 UX
   - 策略编辑器第一版用 JSON 文本框，后续版本支持可视化

---

## 二、现状分析

### 2.1 已完成（Phase 1）

```
✓ 后端框架   cmd/yu-console-api.go - 认证、路由框架
✓ madmin 封装 cmd/yu-admin-client.go - STS 凭证客户端
✓ 用户管理    GET/POST/PUT/DELETE /api/v1/yu/users
✓ 前端基础    Login, Dashboard, Buckets, Users 页面
✓ UI 组件库   shadcn/ui, Tailwind CSS 暖色调主题
```

### 2.2 待实现（本文档覆盖范围）

```
✗ 组管理页    /groups - 空白占位页
✗ 策略管理页  /policies - 空白占位页
✗ 访问密钥页  /access-keys - 空白占位页
✗ 系统设置页  /settings - 空白占位页
```

### 2.3 API 层已完成但未暴露给前端

后端已实现（`cmd/yu-console-api-iam.go`）：
- `yuHandleGroups` - 组的完整 CRUD
- `yuHandlePolicies` - 策略的完整 CRUD + `POST /policies/attach`
- `yuHandleAccessKeys` - Service Account 管理
- `yuHandleConfig` - KV 配置读写

**问题：** 前端类型定义与 madmin 实际返回不匹配：
- `ListGroups()` 返回 `[]string`，前端期待 `GroupInfo[]`
- `ListCannedPolicies()` 返回 `map[string]json.RawMessage`，前端期待 `PolicyInfo[]`
- `ListServiceAccounts()` 返回包装对象，需适配

---

## 三、对标产品分析

### 3.1 MinIO Console (官方参考)

**组管理：**
- 列表页：组名、成员数、关联策略、操作
- 详情页：成员列表（可删除）、添加成员输入框、策略绑定下拉
- 批量操作：删除多个组

**策略管理：**
- 预设策略标签（readonly, readwrite, writeonly）
- 自定义策略 JSON 编辑器（Monaco Editor）
- 验证器：实时语法检查
- 策略绑定：支持批量绑定用户/组

**访问密钥（Service Account）：**
- 父用户筛选：`?user=alice` 查看某用户的 Access Keys
- 创建时选项：过期时间、策略覆盖、描述
- 密钥展示：创建后一次性显示 SecretKey，复制按钮
- 状态管理：启用/禁用

**系统设置：**
- 分栏设计：Region, Notifications, Lambda, Identity
- KV 编辑器：`key=value` 格式，保存后显示是否需要重启

### 3.2 RustFS (简洁性参考)

**配置管理：**
- 扁平化 KV 表格：Key、Value、Description、Action
- 内联编辑：点击值直接编辑，Enter 保存
- 分组：按功能区分（存储、网络、安全）

**权限模型：**
- 角色 + 权限矩阵：清晰展示哪些角色有哪些权限
- 继承关系可视化：组 → 用户 → 最终权限

### 3.3 AWS IAM Console (交互模式)

**策略编辑器：**
- Visual Editor（可视化）：下拉选择 Service、Action、Resource
- JSON Editor（JSON）：代码编辑器 + 语法高亮
- 切换按钮：两种模式互相转换

**访问密钥：**
- 最后使用时间：显示 Last Used Date/Region/Service
- 轮换提示：超过 90 天显示警告

---

## 四、功能设计

### 4.1 组管理（Groups）

#### 4.1.1 API 设计（已实现）

**后端现状：**
```go
// cmd/yu-console-api-iam.go:210-306
GET    /api/v1/yu/groups           // mc.ListGroups() → []string
POST   /api/v1/yu/groups           // mc.UpdateGroupMembers(GroupAddRemove{IsRemove:false})
GET    /api/v1/yu/groups/:name     // mc.GetGroupDescription() → madmin.GroupDesc
PUT    /api/v1/yu/groups/:name/members  // mc.UpdateGroupMembers()
DELETE /api/v1/yu/groups/:name     // 先查成员，全部移除后删除
```

**madmin 返回结构：**
```go
// ListGroups() 返回
[]string{"developers", "admins"}

// GetGroupDescription() 返回
type GroupDesc struct {
    Name     string   `json:"name"`
    Status   string   `json:"status"`   // "enabled"
    Members  []string `json:"members"`
    Policy   string   `json:"policy"`   // 已绑定的策略名
}
```

**前端类型修正：**
```typescript
// web-console/src/api/types.ts
export interface GroupInfo {
  name: string          // 从 ListGroups 遍历得到
  members: string[]     // 需调 GetGroupDescription 获取
  policy: string        // 已绑定策略
  status: string        // "enabled"
}
```

#### 4.1.2 UI 设计

**列表页（/groups）：**

```
┌─────────────────────────────────────────────────────┐
│ 组管理                                    [+ 创建组]  │
├─────────────────────────────────────────────────────┤
│ [搜索框]                                             │
│                                                      │
│ 组名          成员       策略        操作            │
│ developers    3          readwrite   [编辑] [删除]  │
│ admins        2          consoleAdmin [编辑] [删除]│
│                                                      │
└─────────────────────────────────────────────────────┘
```

**创建/编辑对话框：**

```
┌─────────────────────────────────┐
│ 创建组                   [X]     │
├─────────────────────────────────┤
│ 组名 *                          │
│ [____________]                  │
│                                 │
│ 成员                            │
│ [选择用户] 下拉多选             │
│  ☑ alice                        │
│  ☐ bob                          │
│                                 │
│ 策略（可选）                    │
│ [选择策略] 下拉单选             │
│                                 │
│        [取消]  [创建]          │
└─────────────────────────────────┘
```

**前端实现要点：**
1. 列表加载：先 `listGroups()` 获取名称数组，再并发调 `getGroup(name)` 获取详情
2. 成员选择：从 `listUsers()` 获取用户列表，Combobox 多选
3. 策略选择：从 `listPolicies()` 获取策略列表，单选下拉
4. 删除确认：显示组内成员数，警告"将移除所有成员"

#### 4.1.3 代码结构

```
web-console/src/pages/Groups/
├── Groups.tsx          // 列表页（表格 + 搜索）
├── CreateGroupDialog.tsx  // 创建对话框
└── EditGroupDialog.tsx    // 编辑对话框（复用创建组件，预填数据）
```

**关键交互流程：**
```typescript
// 创建组
1. POST /yu/groups {name, members:[]}  // 先创建空组
2. PUT /yu/groups/:name/members {members, isRemove:false}  // 添加成员
3. POST /yu/policies/attach {policies:[policy], group:name}  // 绑定策略
```

---

### 4.2 策略管理（Policies）

#### 4.2.1 API 设计（已实现）

**后端现状：**
```go
// cmd/yu-console-api-iam.go:28-124
GET    /api/v1/yu/policies         // mc.ListCannedPolicies()
POST   /api/v1/yu/policies         // mc.AddCannedPolicy(name, policyJSON)
GET    /api/v1/yu/policies/:name   // mc.InfoCannedPolicyV2(name)
PUT    /api/v1/yu/policies/:name   // mc.AddCannedPolicy (覆盖)
DELETE /api/v1/yu/policies/:name   // mc.RemoveCannedPolicy(name)
POST   /api/v1/yu/policies/attach  // mc.AttachPolicy(PolicyAssociationReq)
```

**madmin 返回结构：**
```go
// ListCannedPolicies() 返回
map[string][]byte{
  "readonly": []byte(`{"Version":"2012-10-17",...}`),
  "readwrite": []byte(`{...}`),
}

// InfoCannedPolicyV2() 返回
type PolicyInfo struct {
    PolicyName string          `json:"policyName"`
    Policy     json.RawMessage `json:"policy"`  // IAM JSON
}
```

**前端类型修正：**
```typescript
// web-console/src/api/types.ts
export interface PolicyInfo {
  name: string              // 策略名
  policy: IAMPolicy         // 解析后的 JSON
  isBuiltin: boolean        // 是否为预设策略（readonly/readwrite/writeonly）
}

// IAM 策略结构
export interface IAMPolicy {
  Version: "2012-10-17"
  Statement: IAMStatement[]
}

export interface IAMStatement {
  Effect: "Allow" | "Deny"
  Action: string[]          // ["s3:GetObject", "s3:PutObject"]
  Resource: string[]        // ["arn:aws:s3:::bucket/*"]
  Condition?: Record<string, any>
}

// 策略绑定请求
export interface PolicyAttachRequest {
  policies: string[]        // 策略名数组
  user?: string             // 绑定到用户（二选一）
  group?: string            // 绑定到组（二选一）
}
```

#### 4.2.2 UI 设计

**列表页（/policies）：**

```
┌───────────────────────────────────────────────────────┐
│ 策略管理                              [+ 创建策略]     │
├───────────────────────────────────────────────────────┤
│ [搜索框]                 [筛选: 全部 ▾ 预设 自定义]   │
│                                                        │
│ 策略名        类型    绑定    操作                    │
│ readonly      预设    5       [查看] [绑定]          │
│ readwrite     预设    3       [查看] [绑定]          │
│ custom-dev    自定义  2       [编辑] [删除] [绑定]  │
│                                                        │
└───────────────────────────────────────────────────────┘
```

**创建/编辑对话框（Phase 2 简化版）：**

```
┌──────────────────────────────────────────┐
│ 创建策略                          [X]     │
├──────────────────────────────────────────┤
│ 策略名 *                                 │
│ [_______________]                        │
│                                          │
│ 策略 JSON *                              │
│ ┌────────────────────────────────────┐  │
│ │ {                                  │  │
│ │   "Version": "2012-10-17",        │  │
│ │   "Statement": [{                 │  │
│ │     "Effect": "Allow",            │  │
│ │     "Action": ["s3:GetObject"],   │  │
│ │     "Resource": ["arn:aws:s3:::*"]│  │
│ │   }]                               │  │
│ │ }                                  │  │
│ └────────────────────────────────────┘  │
│                                          │
│ [验证 JSON] [从模板选择 ▾]              │
│                                          │
│          [取消]  [创建]                 │
└──────────────────────────────────────────┘
```

**绑定策略对话框：**

```
┌─────────────────────────────────┐
│ 绑定策略: readwrite      [X]    │
├─────────────────────────────────┤
│ 选择目标                        │
│ ( ) 用户  ( ) 组                │
│                                 │
│ [选择用户/组]                   │
│  ☐ alice                        │
│  ☐ bob                          │
│  ☐ developers                   │
│                                 │
│        [取消]  [绑定]          │
└─────────────────────────────────┘
```

#### 4.2.3 预设策略模板

内置 4 个常用模板，用户可快速选择：

```json
// 只读（readonly）
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject", "s3:ListBucket"],
    "Resource": ["arn:aws:s3:::*"]
  }]
}

// 读写（readwrite）
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:*"],
    "Resource": ["arn:aws:s3:::*"]
  }]
}

// 只写（writeonly）
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:PutObject"],
    "Resource": ["arn:aws:s3:::*"]
  }]
}

// 桶级别权限（bucket-specific）
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject", "s3:PutObject"],
    "Resource": ["arn:aws:s3:::my-bucket/*"]
  }]
}
```

#### 4.2.4 后续增强（Phase 3+）

- **可视化编辑器**：参考 AWS IAM，下拉选择 Action/Resource
- **策略模拟器**：测试用户是否能访问某资源
- **使用统计**：显示策略绑定的用户/组数量
- **版本历史**：记录策略修改历史（需后端支持）

---

### 4.3 访问密钥管理（Access Keys / Service Accounts）

#### 4.3.1 API 设计（已实现）

**后端现状：**
```go
// cmd/yu-console-api-iam.go:131-171
GET    /api/v1/yu/access-keys?user=alice  // mc.ListServiceAccounts(user)
POST   /api/v1/yu/access-keys             // mc.AddServiceAccount(opts)
DELETE /api/v1/yu/access-keys/:key        // mc.DeleteServiceAccount(key)
```

**madmin 返回结构：**
```go
// ListServiceAccounts() 返回
type ListServiceAccountsResp struct {
    Accounts []ServiceAccountInfo `json:"accounts"`
}
type ServiceAccountInfo struct {
    AccessKey  string    `json:"accessKey"`
    Status     string    `json:"status"`  // "on"/"off"
    Name       string    `json:"name"`
    Expiration time.Time `json:"expiration,omitempty"`
}

// AddServiceAccount() 返回
type Credentials struct {
    AccessKey    string    `json:"accessKey"`
    SecretKey    string    `json:"secretKey"`
    Expiration   time.Time `json:"expiration,omitempty"`
    SessionToken string    `json:"sessionToken,omitempty"`
}
```

**前端类型修正：**
```typescript
// web-console/src/api/types.ts
export interface AccessKeyInfo {
  accessKey: string
  status: "on" | "off"
  name?: string
  expiration?: string   // ISO 8601
  parentUser?: string   // 所属用户
}

export interface CreateAccessKeyRequest {
  user?: string         // 可选，为某用户创建（空 = 当前用户）
  name?: string         // 可选，密钥描述
  expiration?: string   // 可选，过期时间
  policy?: string       // 可选，策略覆盖（JSON）
}

export interface CreateAccessKeyResponse {
  accessKey: string
  secretKey: string     // 仅创建时返回一次
  expiration?: string
}
```

#### 4.3.2 UI 设计

**列表页（/access-keys）：**

```
┌────────────────────────────────────────────────────────────┐
│ 访问密钥                                    [+ 创建密钥]    │
├────────────────────────────────────────────────────────────┤
│ [筛选用户: 全部 ▾]                                         │
│                                                             │
│ Access Key              状态    所属用户  过期时间   操作  │
│ AKIA...XYZ              启用    alice     -          [删除]│
│ AKIA...ABC              禁用    bob       2026-12-31 [删除]│
│                                                             │
└────────────────────────────────────────────────────────────┘
```

**创建密钥对话框：**

```
┌────────────────────────────────────────┐
│ 创建访问密钥                    [X]    │
├────────────────────────────────────────┤
│ 为用户创建                             │
│ [选择用户 ▾]  (空 = 当前用户)         │
│                                        │
│ 描述（可选）                           │
│ [__________________]                   │
│                                        │
│ 过期时间（可选）                       │
│ [选择日期 ▾]                           │
│                                        │
│ 策略覆盖（可选）                       │
│ [选择策略 ▾]                           │
│                                        │
│          [取消]  [创建]               │
└────────────────────────────────────────┘
```

**密钥展示对话框（创建后）：**

```
┌────────────────────────────────────────┐
│ 密钥创建成功！            [X]          │
├────────────────────────────────────────┤
│ ⚠️ Secret Key 仅显示一次，请妥善保存   │
│                                        │
│ Access Key:                            │
│ AKIAIOSFODNN7EXAMPLE  [📋 复制]       │
│                                        │
│ Secret Key:                            │
│ wJalrXUtnFEMI/K7MDENG/bPxRfiCYzEX...  │
│                           [📋 复制]    │
│                                        │
│                    [确定]             │
└────────────────────────────────────────┘
```

#### 4.3.3 安全提示

- **单次显示**：SecretKey 创建后仅显示一次，关闭对话框后无法再次查看
- **复制按钮**：点击后显示"已复制"提示，3 秒后恢复
- **删除确认**：显示"此操作不可逆，使用该密钥的应用将立即失去访问权限"

---

### 4.4 系统设置（Settings）

#### 4.4.1 API 设计（已实现）

**后端现状：**
```go
// cmd/yu-console-api-iam.go:177-208
GET /api/v1/yu/config?key=region   // mc.GetConfigKV(key)  空key=全部
PUT /api/v1/yu/config              // mc.SetConfigKV(kv)
```

**madmin 返回结构：**
```go
// GetConfigKV() 返回原始 KV 字符串
"region name=us-east-1 comment='US East'\nregion name=eu-west-1 comment='EU West'"

// SetConfigKV() 返回
(restart bool, err error)  // restart=true 表示需要重启 MinIO
```

**前端类型定义：**
```typescript
// web-console/src/api/types.ts
export interface ConfigItem {
  key: string        // 配置键（如 "region"）
  value: string      // 配置值（KV 格式字符串）
  needRestart: boolean  // 修改后是否需要重启
}

export interface SetConfigRequest {
  kv: string         // 格式："region name=us-east-1"
}

export interface SetConfigResponse {
  restart: boolean   // 是否需要重启
}
```

#### 4.4.2 UI 设计（分栏 + KV 编辑）

**设置页（/settings）：**

```
┌────────────────────────────────────────────────────────────┐
│ 系统设置                                                    │
├─────────────┬──────────────────────────────────────────────┤
│ 分类        │                                              │
│ ───         │                                              │
│ ☑ 区域      │ 区域配置                                     │
│   存储类    │ [+ 添加区域]                                 │
│   通知      │                                              │
│   日志      │ 区域名      站点     操作                    │
│   审计      │ us-east-1   site1    [编辑] [删除]         │
│             │ eu-west-1   -        [编辑] [删除]         │
│             │                                              │
│             │ ───────────────────────────────             │
│             │                                              │
│             │ 存储类配置                                   │
│             │ [+ 添加存储类]                               │
│             │                                              │
│             │ 名称        奇偶校验  操作                  │
│             │ STANDARD    EC:4      [编辑] [删除]        │
│             │ REDUCED     EC:2      [编辑] [删除]        │
│             │                                              │
└─────────────┴──────────────────────────────────────────────┘
```

#### 4.4.3 配置项设计

**区域（Region）：**
```typescript
interface RegionConfig {
  name: string          // 区域名称
  site: string          // 站点名称（多站点复制）
}
```

对应 MinIO KV：
```
region name=us-east-1 site=site1
region name=eu-west-1
```

**存储类（Storage Class）：**
```typescript
interface StorageClassConfig {
  name: string          // 存储类名称（STANDARD, REDUCED, etc.）
  parity: string        // 奇偶校验配置（EC:4, EC:2）
}
```

对应 MinIO KV：
```
storage_class standard=EC:4
storage_class reduced_redundancy=EC:2
```

**通知（Notification）：**
```typescript
interface NotificationConfig {
  endpoint: string      // 通知端点 URL
  queueArn: string      // ARN
  events: string[]      // 事件类型（s3:ObjectCreated:*, etc.）
}
```

**日志（Logging）：**
```typescript
interface LoggingConfig {
  target: string        // 日志目标（http, kafka）
  endpoint: string      // 端点地址
}
```

#### 4.4.4 编辑交互

**区域编辑对话框：**
```
┌─────────────────────────────┐
│ 编辑区域              [X]   │
├─────────────────────────────┤
│ 区域名称 *                  │
│ [us-east-1___]              │
│                             │
│ 站点名称（可选）            │
│ [site1_______]              │
│                             │
│      [取消]  [保存]        │
└─────────────────────────────┘
```

保存后：
- 调用 `PUT /api/v1/yu/config { kv: "region name=us-east-1 site=site1" }`
- 如果 `restart: true`，显示提示："配置已保存，需要重启 MinIO 生效"

#### 4.4.5 后续增强（Phase 3+）

- **配置校验**：提交前验证 KV 格式
- **配置历史**：记录修改历史，支持回滚
- **批量编辑**：一次性修改多个配置项
- **配置导入/导出**：JSON/YAML 格式

---

## 五、API 适配层（Response Transformation）

### 5.1 问题根源

madmin-go 的返回结构与前端期待不一致，需要在后端或前端做适配。

**方案对比：**

| 方案 | 优点 | 缺点 |
|------|------|------|
| 后端适配 | 前端简单，类型安全 | 增加后端代码量 |
| 前端适配 | 后端简单，直接透传 | 前端类型定义复杂 |

**选择：前端适配**（原因：已有代码采用此模式，保持一致）

### 5.2 适配示例

**组列表：**
```typescript
// web-console/src/api/yu-api.ts
export const listGroups = async () => {
  const res = await api.get<string[]>('/yu/groups')  // madmin 返回 string[]
  
  // 并发获取详情
  const details = await Promise.all(
    res.data.map(name => api.get<madmin.GroupDesc>(`/yu/groups/${name}`))
  )
  
  // 转换为 GroupInfo[]
  return details.map(d => ({
    name: d.data.name,
    members: d.data.members,
    policy: d.data.policy,
    status: d.data.status,
  }))
}
```

**策略列表：**
```typescript
export const listPolicies = async () => {
  const res = await api.get<Record<string, string>>('/yu/policies')  // map[string][]byte
  
  // 转换为 PolicyInfo[]
  return Object.entries(res.data).map(([name, policyJSON]) => ({
    name,
    policy: JSON.parse(policyJSON) as IAMPolicy,
    isBuiltin: ['readonly', 'readwrite', 'writeonly'].includes(name),
  }))
}
```

**访问密钥列表：**
```typescript
export const listAccessKeys = async (user?: string) => {
  const res = await api.get<{ accounts: AccessKeyInfo[] }>('/yu/access-keys', {
    params: { user },
  })
  
  // 提取 accounts 数组
  return res.data.accounts
}
```

---

## 六、实施计划

### Phase 2.1: 组管理（Week 1）

- [ ] 后端：完善 `yuHandleGroups` 错误处理
- [ ] 前端：实现 Groups.tsx 列表页
- [ ] 前端：实现 CreateGroupDialog.tsx
- [ ] 前端：实现 EditGroupDialog.tsx
- [ ] 测试：创建、编辑、删除组，验证成员管理

### Phase 2.2: 策略管理（Week 2）

- [ ] 后端：完善 `yuHandlePolicies` 和 `yuHandlePolicyAttach`
- [ ] 前端：实现 Policies.tsx 列表页
- [ ] 前端：实现 CreatePolicyDialog.tsx（JSON 编辑器）
- [ ] 前端：实现 AttachPolicyDialog.tsx
- [ ] 前端：添加预设策略模板
- [ ] 测试：创建、编辑、删除策略，验证绑定功能

### Phase 2.3: 访问密钥管理（Week 3）

- [ ] 后端：完善 `yuHandleAccessKeys`
- [ ] 前端：实现 AccessKeys.tsx 列表页
- [ ] 前端：实现 CreateAccessKeyDialog.tsx
- [ ] 前端：实现 KeyDisplayDialog.tsx（一次性展示）
- [ ] 测试：创建、删除密钥，验证用户筛选

### Phase 2.4: 系统设置（Week 4）

- [ ] 后端：完善 `yuHandleConfig`
- [ ] 前端：实现 Settings.tsx 分栏布局
- [ ] 前端：实现 RegionSettings.tsx
- [ ] 前端：实现 StorageClassSettings.tsx
- [ ] 前端：实现 NotificationSettings.tsx
- [ ] 测试：修改配置，验证重启提示

### Phase 2.5: 集成测试（Week 5）

- [ ] E2E 测试：完整 IAM 工作流（创建用户 → 加入组 → 绑定策略 → 创建密钥）
- [ ] 权限测试：不同策略用户的功能可见性
- [ ] 性能测试：大量用户/组/策略的加载性能
- [ ] 文档：更新 README 和用户手册

---

## 七、风险与缓解

| 风险 | 影响 | 缓解 |
|------|------|------|
| madmin API 不稳定 | 高 | 封装适配层，隔离变化 |
| 策略 JSON 验证复杂 | 中 | 第一版用文本框，后续迭代可视化编辑器 |
| 配置 KV 格式解析 | 中 | 提供常见配置模板，降低手动编辑频率 |
| 大量并发请求性能 | 低 | 使用 Promise.all，合并 API 调用 |

---

## 八、未来增强（Phase 3+）

### 8.1 策略可视化编辑器

参考 AWS IAM Visual Editor，下拉选择：
- Service: S3, STS, Admin
- Action: GetObject, PutObject, ListBucket
- Resource: 桶名/路径

### 8.2 权限模拟器

输入用户/组/策略，测试是否能访问某资源：
```
用户: alice
操作: s3:GetObject
资源: arn:aws:s3:::my-bucket/file.txt
结果: ✓ 允许（通过策略 readwrite）
```

### 8.3 审计日志查看器

在设置页增加"审计日志"栏，查看：
- 谁在何时执行了何操作
- 筛选：用户、时间范围、操作类型
- 导出：CSV / JSON

### 8.4 配置模板市场

预设常见配置组合：
- "开发环境" - 单区域 + 禁用审计
- "生产环境" - 多区域 + 强制审计 + 加密
- "灾备环境" - 站点复制 + 低冗余

---

## 九、参考资料

### 9.1 MinIO 文档

- IAM 概览: https://min.io/docs/minio/linux/administration/identity-access-management.html
- madmin-go SDK: https://pkg.go.dev/github.com/minio/madmin-go/v3
- 策略规范: https://min.io/docs/minio/linux/administration/identity-access-management/policy-based-access-control.html

### 9.2 开源产品

- MinIO Console: https://github.com/minio/console
- RustFS: https://github.com/rustfs/rustfs-server
- SeaweedFS: https://github.com/seaweedfs/seaweedfs

### 9.3 AWS IAM

- IAM Console: https://console.aws.amazon.com/iam
- 策略语言: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies.html

---

**设计完成，等待审核后进入实施阶段。**
