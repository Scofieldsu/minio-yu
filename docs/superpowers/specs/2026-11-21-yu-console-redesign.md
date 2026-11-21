# MinIO Yu Console - 前端重构设计文档

**日期：** 2026-11-21  
**状态：** 设计阶段

---

## 一、执行摘要

为 MinIO 创建全新的 Web 控制台（Yu Console），替换现有 console 前端。采用现代极简设计 + 暖色调（琥珀/橙色），支持中英文切换，覆盖完整的对象存储管理功能。

### 核心目标

1. **视觉升级**：现代极简风格，暖色调配色，大幅提升 UX
2. **功能完整**：登录、仪表盘、存储桶、对象、用户权限、系统设置
3. **技术栈**：React 18 + TypeScript + Vite + shadcn/ui + Tailwind CSS
4. **部署方式**：go:embed 嵌入 minio 二进制，单文件部署

### 关键决策

- **架构**：单仓库，前端在 `web-console/` 目录
- **API 复用**：现有 console 的 REST API（对象、存储桶、登录）
- **新增 API**：`/api/v1/yu/*` 补充用户/权限/配置管理（通过 madmin-go）
- **会话复用**：解析 console 的 token cookie，提取 STS 凭证调用 madmin

---

## 二、架构设计

### 2.1 整体架构

```
浏览器
 ↓ HTTPS
MinIO Server (端口 9000 + 9001)
 ├─ S3 API (:9000)
 ├─ Console (:9001)
 │   ├─ /api/v1/* → Console REST API (已有)
 │   ├─ /api/v1/yu/* → Yu API (新增)
 │   └─ /* → Yu Console SPA (go:embed)
 └─ MinIO Core
```

### 2.2 目录结构

```
minio-yu/
├── cmd/
│   ├── yu-console-api.go        # Yu API 处理器
│   ├── yu-console-middleware.go # 包装 console handler
│   └── yu-admin-client.go       # madmin 封装
│
├── pkg/
│   └── yuconsoleassets/         # 嵌入资源包
│       ├── assets.go            # go:embed 声明
│       └── dist/                # 前端构建产物（.gitignore）
│
├── web-console/                 # 前端项目
│   ├── src/
│   │   ├── pages/               # 页面
│   │   │   ├── Login/
│   │   │   ├── Dashboard/
│   │   │   ├── Buckets/
│   │   │   ├── Objects/
│   │   │   ├── Users/
│   │   │   └── Settings/
│   │   ├── components/
│   │   │   ├── ui/              # shadcn/ui 组件
│   │   │   └── layout/          # AppLayout, Header, Sidebar
│   │   ├── api/
│   │   │   ├── console-api.ts   # Console API 客户端
│   │   │   └── yu-api.ts        # Yu API 客户端
│   │   ├── hooks/               # React Hooks
│   │   ├── i18n/                # 中英文翻译
│   │   ├── styles/              # Tailwind 配置
│   │   └── main.tsx
│   ├── package.json
│   ├── vite.config.ts
│   └── tailwind.config.ts
│
├── docs/superpowers/specs/
│   └── 2026-11-21-yu-console-redesign.md
└── Makefile
```

### 2.3 技术栈

**前端：**
- React 18.3 + TypeScript 5.8
- Vite 6.0（构建工具）
- shadcn/ui + Tailwind CSS 3.4
- TanStack Query 5.0（服务端状态）
- TanStack Table 8.20（表格）
- Recharts 2.15（图表）
- i18next 24.0（国际化）
- Axios 1.7（HTTP 客户端）

**后端：**
- Go 1.26+
- madmin-go v3（MinIO Admin SDK）
- 复用 console v1.7.7 的认证和 API

---

## 三、后端设计

### 3.1 Yu API 接口（/api/v1/yu/*）

#### 用户管理

```
GET    /api/v1/yu/users              列出所有用户
POST   /api/v1/yu/users              创建用户
GET    /api/v1/yu/users/:name        用户详情
PUT    /api/v1/yu/users/:name        更新用户（密码/状态）
DELETE /api/v1/yu/users/:name        删除用户
```

**请求/响应示例：**

```typescript
// POST /api/v1/yu/users
{
  "accessKey": "user1",  // 3-128 字符
  "secretKey": "password123"  // 8-128 字符
}

// GET /api/v1/yu/users
[
  {
    "accessKey": "user1",
    "status": "enabled",
    "memberOf": ["developers"],
    "policyName": "readwrite"
  }
]
```

#### 组管理

```
GET    /api/v1/yu/groups             列出所有组
POST   /api/v1/yu/groups             创建组
GET    /api/v1/yu/groups/:name       组详情
PUT    /api/v1/yu/groups/:name       更新组成员
DELETE /api/v1/yu/groups/:name       删除组
```

#### 策略管理

```
GET    /api/v1/yu/policies           列出策略
POST   /api/v1/yu/policies           创建策略
GET    /api/v1/yu/policies/:name     策略详情
PUT    /api/v1/yu/policies/:name     更新策略
DELETE /api/v1/yu/policies/:name     删除策略
```

#### Access Key 管理

```
GET    /api/v1/yu/access-keys        列出 Access Keys
POST   /api/v1/yu/access-keys        创建 Access Key
DELETE /api/v1/yu/access-keys/:id    删除 Access Key
```

#### 系统配置

```
GET    /api/v1/yu/config             获取配置
PUT    /api/v1/yu/config             更新配置
```

### 3.2 认证机制

**流程：**
1. 前端发起请求 → 携带 console 的 `token` cookie
2. Yu API 中间件拦截 → 调用 `auth.GetClaimsFromTokenInRequest(r)`
3. 解析出 STS 凭证（STSAccessKeyID, STSSecretAccessKey, STSSessionToken）
4. 用 STS 凭证创建 `madmin.AdminClient`
5. 调用 MinIO Admin API → MinIO IAM 强制权限检查
6. 返回结果

**优点：**
- 零额外权限管理
- 与 MinIO IAM 保持一致
- 审计日志由 MinIO 记录

### 3.3 关键代码实现

#### pkg/yuconsoleassets/assets.go

```go
package yuconsoleassets

import (
    "embed"
    "io/fs"
)

//go:embed dist
var assets embed.FS

// GetAssets 返回嵌入的前端资源
func GetAssets() fs.FS {
    sub, _ := fs.Sub(assets, "dist")
    return sub
}
```

#### cmd/yu-console-middleware.go

```go
package cmd

import (
    "net/http"
    "strings"
    "github.com/Scofieldsu/minio-yu/pkg/yuconsoleassets"
    consoleapi "github.com/minio/console/api"
)

// wrapConsoleHandler 包装 console handler，注入 Yu API 和 Yu Console SPA
func wrapConsoleHandler(consoleHandler http.Handler) http.Handler {
    yuFS := yuconsoleassets.GetAssets()
    yuSPA := http.FileServer(http.FS(yuFS))
    
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Server", "MinIO Yu")
        
        switch {
        // Yu API
        case strings.HasPrefix(r.URL.Path, "/api/v1/yu/"):
            handleYuAPI(w, r)
        
        // Console API（复用）
        case strings.HasPrefix(r.URL.Path, "/api"), strings.HasPrefix(r.URL.Path, "/ws"):
            consoleHandler.ServeHTTP(w, r)
        
        // Yu Console SPA
        default:
            // SPA 路由处理：非文件请求返回 index.html
            if !strings.Contains(r.URL.Path, ".") && r.URL.Path != "/" {
                r.URL.Path = "/"
            }
            yuSPA.ServeHTTP(w, r)
        }
    })
}
```

#### cmd/yu-console-api.go (部分)

```go
package cmd

import (
    "encoding/json"
    "net/http"
    "strings"
    "github.com/minio/console/pkg/auth"
    "github.com/minio/madmin-go/v3"
)

func handleYuAPI(w http.ResponseWriter, r *http.Request) {
    // 1. 认证
    claims, err := auth.GetClaimsFromTokenInRequest(r)
    if err != nil {
        respondError(w, 401, "Unauthorized")
        return
    }
    
    // 2. 创建 madmin 客户端
    mc, err := newYuAdminClient(claims)
    if err != nil {
        respondError(w, 500, err.Error())
        return
    }
    
    // 3. 路由
    path := r.URL.Path
    switch {
    case strings.HasPrefix(path, "/api/v1/yu/users"):
        handleUsers(w, r, mc)
    case strings.HasPrefix(path, "/api/v1/yu/groups"):
        handleGroups(w, r, mc)
    case strings.HasPrefix(path, "/api/v1/yu/policies"):
        handlePolicies(w, r, mc)
    case strings.HasPrefix(path, "/api/v1/yu/access-keys"):
        handleAccessKeys(w, r, mc)
    case strings.HasPrefix(path, "/api/v1/yu/config"):
        handleConfig(w, r, mc)
    default:
        http.NotFound(w, r)
    }
}

func respondError(w http.ResponseWriter, code int, msg string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)
    json.NewEncoder(w).Encode(map[string]string{
        "error": msg,
        "code":  http.StatusText(code),
    })
}
```

#### cmd/yu-admin-client.go

```go
package cmd

import (
    "github.com/minio/console/models"
    "github.com/minio/madmin-go/v3"
)

func newYuAdminClient(claims *models.Principal) (*madmin.AdminClient, error) {
    endpoint := globalMinioAddr // "localhost:9000"
    secure := globalIsTLS
    
    // 使用 STS 凭证创建客户端
    mc, err := madmin.NewWithOptions(endpoint, &madmin.Options{
        Creds:  credentials.NewStaticV4(claims.STSAccessKeyID, claims.STSSecretAccessKey, claims.STSSessionToken),
        Secure: secure,
    })
    if err != nil {
        return nil, err
    }
    
    return mc, nil
}
```

#### cmd/common-main.go 修改

```go
func initConsoleServer() (*consoleapi.Server, error) {
    // ... 原有初始化代码 ...
    
    server := consoleapi.NewServer(api)
    server.ConfigureAPI()
    
    // ✨ 包装 handler
    originalHandler := server.GetHandler()
    wrappedHandler := wrapConsoleHandler(originalHandler)
    server.SetHandler(wrappedHandler)
    
    // ... 原有端口配置 ...
    return server, nil
}
```

---

## 四、前端设计

### 4.1 视觉设计规范

#### 配色方案

**主题色（暖色调）：**
- primary-400: `#fb923c` - 按钮、链接
- primary-600: `#ea580c` - 悬停状态
- primary-100: `#ffedd5` - 背景提示

**中性色：**
- neutral-50: `#fafafa` - 页面背景
- neutral-200: `#e5e5e5` - 边框
- neutral-700: `#404040` - 正文
- neutral-900: `#171717` - 标题

**功能色：**
- success: `#22c55e`
- warning: `#eab308`
- error: `#ef4444`

#### 排版系统

- 字体：Inter, -apple-system, Segoe UI
- 等宽：JetBrains Mono, Consolas
- 字号：14px（正文），24px（标题）
- 行高：1.5
- 间距：8px 基数

#### 组件风格

- 按钮：高 40px，圆角 8px，内边距 12px 24px
- 输入框：高 40px，圆角 8px，边框 1px `neutral-200`
- 卡片：圆角 12px，阴影 `shadow-md`
- 表格：行高 48px，悬停背景 `neutral-50`

### 4.2 核心页面

#### 登录页

- 居中卡片（最大宽 400px）
- Logo + 副标题
- Access Key / Secret Key 输入框
- 登录按钮（橙色，全宽）
- 语言切换（中文/EN）

#### 主布局

```
┌─────────────────────────────────────┐
│ Header (64px)                       │
│ [Logo] [搜索]  [用户] [语言] [退出]  │
├──────┬──────────────────────────────┤
│ Side │                              │
│ bar  │     Content Area             │
│(240) │                              │
│      │                              │
└──────┴──────────────────────────────┘
```

#### 仪表盘

- 统计卡片（3 列）：存储总量、对象数、存储桶数
- 使用趋势图（Recharts 折线图）
- 最近活动表格

#### 存储桶列表

- 搜索框 + 创建按钮
- 表格：名称、对象数、大小、创建时间、操作
- 分页

#### 对象浏览器

- 面包屑导航
- 文件列表（带图标）
- 拖拽上传支持
- 右键菜单（下载、删除、分享）

#### 用户管理

- 搜索 + 创建用户按钮
- 表格：Access Key、状态、组、策略、操作
- 创建用户对话框（shadcn/ui Dialog）

### 4.3 状态管理

使用 TanStack Query：

```typescript
// hooks/useUsers.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import * as yuAPI from '@/api/yu-api'

export const useUsers = () => {
  return useQuery({
    queryKey: ['users'],
    queryFn: yuAPI.listUsers,
  })
}

export const useCreateUser = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: yuAPI.createUser,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
    },
  })
}
```

### 4.4 国际化

```typescript
// i18n/index.ts
import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import zh from './zh.json'
import en from './en.json'

i18n.use(initReactI18next).init({
  resources: { zh: { translation: zh }, en: { translation: en } },
  lng: localStorage.getItem('language') || 'zh',
  fallbackLng: 'zh',
})
```

---

## 五、构建与部署

### 5.1 Makefile

```makefile
WEB_CONSOLE_DIR := web-console
BUILD_OUTPUT := pkg/yuconsoleassets/dist

.PHONY: build-ui
build-ui:
	cd $(WEB_CONSOLE_DIR) && npm install && npm run build
	rm -rf $(BUILD_OUTPUT)
	cp -r $(WEB_CONSOLE_DIR)/dist $(BUILD_OUTPUT)

.PHONY: build
build: build-ui
	go build -o minio-yu

.PHONY: dev-ui
dev-ui:
	cd $(WEB_CONSOLE_DIR) && npm run dev

.PHONY: dev-server
dev-server:
	go run main.go server /data --console-address :9001
```

### 5.2 开发流程

```bash
# 终端 1：后端
make dev-server

# 终端 2：前端（Vite dev server 在 5173 端口）
make dev-ui

# 访问 http://localhost:5173
# Vite 自动代理 /api 到 localhost:9001
```

### 5.3 生产构建

```bash
make build
# 输出：minio-yu 二进制（包含嵌入的前端）
```

### 5.4 Vite 配置

```typescript
// vite.config.ts
export default defineConfig({
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:9001',
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: 'dist',
  },
})
```

---

## 六、安全与错误处理

### 6.1 安全措施

- **XSS 防护**：React 自动转义 + CSP header
- **CSRF**：复用 console CSRF token
- **权限**：依赖 MinIO IAM，每请求通过 madmin 校验
- **Cookie**：HttpOnly + Secure + SameSite=Strict

### 6.2 错误处理

**前端：**

```typescript
// api/interceptor.ts
axios.interceptors.response.use(
  res => res,
  err => {
    if (err.response?.status === 401) {
      toast.error('会话过期，请重新登录')
      setTimeout(() => window.location.href = '/login', 1500)
    } else {
      toast.error(err.response?.data?.error || '请求失败')
    }
    return Promise.reject(err)
  }
)
```

**后端：**

```go
func handlePanic(w http.ResponseWriter, r *http.Request) {
    if err := recover(); err != nil {
        logger.Error("Panic: %v", err)
        respondError(w, 500, "Internal error")
    }
}
```

---

## 七、实施计划

### Phase 1：基础架构（Week 1-2）
- [ ] 搭建前端项目（Vite + shadcn/ui）
- [ ] 实现 Yu API 框架（路由、认证）
- [ ] 完成 madmin 客户端封装
- [ ] 实现登录页

### Phase 2：核心功能（Week 3-4）
- [ ] 仪表盘
- [ ] 存储桶列表
- [ ] 对象浏览器
- [ ] 文件上传/下载

### Phase 3：用户管理（Week 5-6）
- [ ] 用户管理页面
- [ ] 组管理页面
- [ ] 策略管理页面
- [ ] Access Key 管理

### Phase 4：优化与测试（Week 7-8）
- [ ] 国际化完善
- [ ] 性能优化
- [ ] E2E 测试
- [ ] 文档编写

---

## 八、风险与缓解

| 风险 | 影响 | 缓解 |
|------|------|------|
| madmin API 变更 | 高 | 封装统一接口 |
| 打包体积过大 | 中 | 代码分割、Tree-shaking |
| 浏览器兼容性 | 低 | Browserslist 配置 |

---

## 附录

### A. Console API（复用，21 个）

**认证：** `/api/v1/login`, `/api/v1/logout`, `/api/v1/session`  
**存储桶：** `/api/v1/buckets` (CRUD, quota, versioning)  
**对象：** `/api/v1/buckets/{bucket}/objects` (upload, download, delete, share, tags, metadata)

### B. Yu API（新增，22 个）

**用户：** 5 个（CRUD + 更新）  
**组：** 5 个（CRUD + 成员管理）  
**策略：** 5 个（CRUD + 更新）  
**Access Key：** 3 个（列表、创建、删除）  
**配置：** 4 个（读、写、regions、sites）

---

**设计完成，等待审核后进入实施阶段。**
