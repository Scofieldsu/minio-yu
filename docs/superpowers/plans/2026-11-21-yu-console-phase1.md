# Yu Console Phase 1: 基础架构与登录

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 搭建 Yu Console 的后端 API 框架、前端项目脚手架，并实现可工作的登录页

**Architecture:** 
- 后端：在 cmd/ 下新增 Yu API 处理器，通过 madmin-go 封装用户管理接口，中间件包装 console handler
- 前端：Vite + React + TypeScript + shadcn/ui 项目，配置 Tailwind CSS 暖色调主题
- 集成：go:embed 嵌入前端构建产物，Makefile 串联构建流程

**Tech Stack:** 
- 后端：Go 1.26+, madmin-go v3
- 前端：React 18.3, TypeScript 5.8, Vite 6.0, shadcn/ui, Tailwind CSS 3.4, Axios 1.7, i18next 24.0

## Global Constraints

- Go 版本：>= 1.26
- Node.js 版本：>= 20
- 模块路径：`github.com/minio/minio`（minio-yu 是 fork）
- 前端构建输出：`pkg/yuconsoleassets/dist/`
- 主色调：琥珀色 `#fb923c`
- 支持语言：中文（默认）、英文

---

### Task 1: 创建嵌入资源包结构

**Files:**
- Create: `pkg/yuconsoleassets/assets.go`
- Create: `pkg/yuconsoleassets/.gitignore`
- Create: `pkg/yuconsoleassets/dist/.gitkeep`

**Interfaces:**
- Produces: `GetAssets() fs.FS` - 返回嵌入的前端静态资源

- [ ] **Step 1: 创建目录结构**

```bash
mkdir -p pkg/yuconsoleassets/dist
```

- [ ] **Step 2: 编写 assets.go**

```go
package yuconsoleassets

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var assets embed.FS

// GetAssets 返回嵌入的前端静态资源
func GetAssets() fs.FS {
	sub, err := fs.Sub(assets, "dist")
	if err != nil {
		panic("yuconsoleassets: failed to create sub filesystem: " + err.Error())
	}
	return sub
}
```

- [ ] **Step 3: 创建 .gitignore**

```
# pkg/yuconsoleassets/.gitignore
dist/*
!dist/.gitkeep
```

- [ ] **Step 4: 创建 .gitkeep**

```bash
touch pkg/yuconsoleassets/dist/.gitkeep
```

- [ ] **Step 5: 验证编译**

Run: `go build ./pkg/yuconsoleassets`
Expected: 编译成功，无输出

- [ ] **Step 6: Commit**

```bash
git add pkg/yuconsoleassets/
git commit -m "feat(backend): add yuconsoleassets embed package"
```

---

### Task 2: 实现 madmin 客户端封装

**Files:**
- Create: `cmd/yu-admin-client.go`

**Interfaces:**
- Consumes: `github.com/minio/console/models.Principal`; 环境变量 `CONSOLE_MINIO_SERVER`（minio 在 `cmd/common-main.go:124-128` 设置，形如 `http://127.0.0.1:9000`）
- Produces: `newYuAdminClient(claims *models.Principal) (*madmin.AdminClient, error)`

- [ ] **Step 1: 编写 yu-admin-client.go**

File: `cmd/yu-admin-client.go`

```go
package cmd

import (
	"os"

	"github.com/minio/console/models"
	"github.com/minio/madmin-go/v3"
	"github.com/minio/minio-go/v7/pkg/credentials"
	xnet "github.com/minio/pkg/v3/net"
)

// newYuAdminClient 使用 STS 凭证创建 madmin 客户端
// 复用 console 的 endpoint 配置逻辑
func newYuAdminClient(claims *models.Principal) (*madmin.AdminClient, error) {
	// console 的 getMinIOEndpoint() 未导出，这里按同样规则解析 CONSOLE_MINIO_SERVER
	u, err := xnet.ParseHTTPURL(os.Getenv("CONSOLE_MINIO_SERVER"))
	if err != nil {
		return nil, err
	}
	endpoint, secure := u.Host, u.Scheme == "https"

	// 使用 STS 凭证（从 console token cookie 解析出来的）
	creds := credentials.NewStaticV4(
		claims.STSAccessKeyID,
		claims.STSSecretAccessKey,
		claims.STSSessionToken,
	)

	mc, err := madmin.NewWithOptions(endpoint, &madmin.Options{
		Creds:  creds,
		Secure: secure,
	})
	if err != nil {
		return nil, err
	}

	mc.SetAppInfo("minio-yu-console", "1.0.0")
	return mc, nil
}
```

- [ ] **Step 2: 验证编译**

Run: `go build ./cmd`
Expected: 编译成功

- [ ] **Step 3: Commit**

```bash
git add cmd/yu-admin-client.go
git commit -m "feat(backend): add madmin client wrapper with STS credentials"
```

---

### Task 3: 实现 Yu API 核心处理器

**Files:**
- Create: `cmd/yu-console-api.go`

**Interfaces:**
- Consumes: `newYuAdminClient(claims *models.Principal) (*madmin.AdminClient, error)` (Task 2)
- Consumes: `github.com/minio/console/pkg/auth.GetClaimsFromTokenInRequest(r *http.Request) (*models.Principal, error)`
- Produces: `handleYuAPI(w http.ResponseWriter, r *http.Request)`

- [ ] **Step 1: 编写 yu-console-api.go 框架**

File: `cmd/yu-console-api.go`

```go
package cmd

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/minio/console/pkg/auth"
	"github.com/minio/madmin-go/v3"
)

// handleYuAPI 处理 Yu API 请求
func handleYuAPI(w http.ResponseWriter, r *http.Request) {
	// 1. 认证：从 cookie 解析 STS 凭证
	claims, err := auth.GetClaimsFromTokenInRequest(r)
	if err != nil {
		respondYuError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// 2. 创建 madmin 客户端
	mc, err := newYuAdminClient(claims)
	if err != nil {
		respondYuError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 3. 路由分发
	path := r.URL.Path
	switch {
	case strings.HasPrefix(path, "/api/v1/yu/users"):
		handleYuUsers(w, r, mc)
	default:
		http.NotFound(w, r)
	}
}

// respondYuError 返回 JSON 错误响应
func respondYuError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
		"code":  http.StatusText(code),
	})
}

// respondYuJSON 返回 JSON 成功响应
func respondYuJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}
```

- [ ] **Step 2: 实现用户管理处理器（占位）**

追加到 `cmd/yu-console-api.go`：

```go
// handleYuUsers 处理用户管理请求
func handleYuUsers(w http.ResponseWriter, r *http.Request, mc *madmin.AdminClient) {
	// 解析路径：/api/v1/yu/users 或 /api/v1/yu/users/:name
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/yu/users")
	userName := strings.Trim(path, "/")

	switch r.Method {
	case http.MethodGet:
		if userName == "" {
			// GET /api/v1/yu/users - 列出所有用户
			users, err := mc.ListUsers(r.Context())
			if err != nil {
				respondYuError(w, http.StatusInternalServerError, err.Error())
				return
			}
			respondYuJSON(w, http.StatusOK, users)
		} else {
			// GET /api/v1/yu/users/:name - 获取用户详情
			user, err := mc.GetUserInfo(r.Context(), userName)
			if err != nil {
				respondYuError(w, http.StatusNotFound, err.Error())
				return
			}
			respondYuJSON(w, http.StatusOK, user)
		}

	case http.MethodPost:
		// POST /api/v1/yu/users - 创建用户
		var req struct {
			AccessKey string `json:"accessKey"`
			SecretKey string `json:"secretKey"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondYuError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// 验证
		if len(req.AccessKey) < 3 || len(req.SecretKey) < 8 {
			respondYuError(w, http.StatusBadRequest, "AccessKey min 3 chars, SecretKey min 8 chars")
			return
		}

		err := mc.AddUser(r.Context(), req.AccessKey, req.SecretKey)
		if err != nil {
			respondYuError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusCreated)

	default:
		respondYuError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}
```

- [ ] **Step 3: 验证编译**

Run: `go build ./cmd`
Expected: 编译成功

- [ ] **Step 4: Commit**

```bash
git add cmd/yu-console-api.go
git commit -m "feat(backend): add Yu API handler with user management"
```

---

### Task 4: 实现中间件包装 console handler

**Files:**
- Create: `cmd/yu-console-middleware.go`
- Modify: `cmd/common-main.go:initConsoleServer()`

**Interfaces:**
- Consumes: `pkg/yuconsoleassets.GetAssets() fs.FS` (Task 1)
- Consumes: `handleYuAPI(w, r)` (Task 3)
- Produces: `wrapConsoleHandler(http.Handler) http.Handler`

- [ ] **Step 1: 编写 yu-console-middleware.go**

File: `cmd/yu-console-middleware.go`

```go
package cmd

import (
	"net/http"
	"strings"

	"github.com/minio/minio/pkg/yuconsoleassets"
)

// wrapConsoleHandler 包装 console handler，注入 Yu API 和 Yu Console SPA
func wrapConsoleHandler(consoleHandler http.Handler) http.Handler {
	// 获取 Yu Console 静态资源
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

- [ ] **Step 2: 修改 common-main.go 接入中间件**

找到 `cmd/common-main.go` 中的 `initConsoleServer()` 函数，在 `server.ConfigureAPI()` 后添加：

```go
// 在 server.ConfigureAPI() 之后添加
server.ConfigureAPI()

// 【新增】包装 handler，注入 Yu API 和 Yu Console SPA
originalHandler := server.GetHandler()
wrappedHandler := wrapConsoleHandler(originalHandler)
server.SetHandler(wrappedHandler)

// 原有的端口配置继续...
```

完整修改位置在 `cmd/common-main.go:274-276` 附近。

- [ ] **Step 3: 验证编译**

Run: `go build ./cmd`
Expected: 编译成功

- [ ] **Step 4: Commit**

```bash
git add cmd/yu-console-middleware.go cmd/common-main.go
git commit -m "feat(backend): wrap console handler with Yu API and SPA routing"
```

---

### Task 5: 初始化前端项目

**Files:**
- Create: `web-console/` (Vite + React + TypeScript 项目)
- Create: `web-console/package.json`
- Create: `web-console/vite.config.ts`
- Create: `web-console/tsconfig.json`
- Create: `web-console/index.html`
- Create: `web-console/src/main.tsx`
- Create: `web-console/src/App.tsx`

**Interfaces:**
- Produces: 可运行的 Vite dev server (http://localhost:5173)

- [ ] **Step 1: 初始化 Vite 项目**

```bash
npm create vite@latest web-console -- --template react-ts
cd web-console
npm install
```

- [ ] **Step 2: 锁定 React 版本并安装核心依赖**

```bash
npm install react@18.3.1 react-dom@18.3.1
npm install react-router-dom@6.30.1 axios@1.7.0 \
  @tanstack/react-query@5.0.0 \
  i18next@24.0.0 react-i18next@15.0.0 \
  clsx@2.1.0 tailwind-merge@2.7.0
```

- [ ] **Step 3: 配置 Vite proxy 到后端**

Edit: `web-console/vite.config.ts`

```typescript
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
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
    outDir: '../pkg/yuconsoleassets/dist',
    // emptyOutDir: true,  // 先关闭，避免清空 .gitkeep
  },
})
```

- [ ] **Step 4: 验证dev server启动**

Run: `cd web-console && npm run dev`
Expected: 输出 `Local: http://localhost:5173/`，浏览器访问显示 Vite + React 默认页

- [ ] **Step 5: Commit**

```bash
git add web-console/
git commit -m "feat(frontend): initialize Vite React TypeScript project"
```

---

### Task 6: 配置 Tailwind CSS 和暖色调主题

**Files:**
- Create: `web-console/tailwind.config.ts`
- Create: `web-console/postcss.config.js`
- Modify: `web-console/src/index.css`

**Interfaces:**
- Produces: 可用的 Tailwind CSS 类（包含暖色调 primary 和 neutral 配色）

- [ ] **Step 1: 安装 Tailwind CSS**

```bash
cd web-console
npm install -D tailwindcss@3.4.0 postcss autoprefixer
npx tailwindcss init -p
```

- [ ] **Step 2: 配置 Tailwind 主题**

Edit: `web-console/tailwind.config.ts`

```typescript
import type { Config } from 'tailwindcss'

export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        primary: {
          50: '#fff7ed',
          100: '#ffedd5',
          200: '#fed7aa',
          300: '#fdba74',
          400: '#fb923c',  // 主色
          500: '#f97316',
          600: '#ea580c',
          700: '#c2410c',
          800: '#9a3412',
          900: '#7c2d12',
        },
        neutral: {
          50: '#fafafa',
          100: '#f5f5f5',
          200: '#e5e5e5',
          300: '#d4d4d4',
          400: '#a3a3a3',
          500: '#737373',
          600: '#525252',
          700: '#404040',
          800: '#262626',
          900: '#171717',
        },
      },
      fontFamily: {
        sans: ['Inter', '-apple-system', 'BlinkMacSystemFont', 'Segoe UI', 'sans-serif'],
        mono: ['JetBrains Mono', 'Consolas', 'monospace'],
      },
    },
  },
  plugins: [],
} satisfies Config
```

- [ ] **Step 3: 引入 Tailwind CSS**

Edit: `web-console/src/index.css`

```css
@tailwind base;
@tailwind components;
@tailwind utilities;
```

- [ ] **Step 4: 验证样式生效**

修改 `web-console/src/App.tsx`，添加测试元素：

```tsx
<div className="bg-primary-400 text-white p-4 rounded-lg">
  Tailwind CSS 暖色调主题测试
</div>
```

Run: `npm run dev`，浏览器访问，确认橙色背景显示正常

- [ ] **Step 5: Commit**

```bash
git add web-console/
git commit -m "feat(frontend): configure Tailwind CSS with warm color theme"
```

---

### Task 7: 安装和配置 shadcn/ui

**Files:**
- Create: `web-console/components.json`
- Create: `web-console/src/components/ui/` (shadcn/ui 组件目录)
- Modify: `web-console/tsconfig.json` (添加路径别名)

**Interfaces:**
- Produces: `components/ui/button.tsx`, `components/ui/input.tsx`, `components/ui/dialog.tsx` 等基础组件

- [ ] **Step 1: 初始化 shadcn/ui**

```bash
cd web-console
npx shadcn@latest init
```

交互式选项：
- TypeScript: Yes
- Style: Default
- Base color: Neutral
- CSS variables: Yes
- tailwind.config: Yes
- components path: `./src/components`
- utils path: `./src/lib/utils`
- React Server Components: No

- [ ] **Step 2: 安装常用组件**

```bash
npx shadcn@latest add button input label dialog dropdown-menu table toast
```

- [ ] **Step 3: 验证组件可用**

修改 `web-console/src/App.tsx`：

```tsx
import { Button } from '@/components/ui/button'

function App() {
  return (
    <div className="p-8">
      <Button variant="default">测试按钮</Button>
    </div>
  )
}
```

Run: `npm run dev`，确认按钮显示正常

- [ ] **Step 4: Commit**

```bash
git add web-console/
git commit -m "feat(frontend): add shadcn/ui components"
```

---

### Task 8: 实现国际化（i18n）

**Files:**
- Create: `web-console/src/i18n/index.ts`
- Create: `web-console/src/i18n/zh.json`
- Create: `web-console/src/i18n/en.json`
- Modify: `web-console/src/main.tsx`

**Interfaces:**
- Produces: `useTranslation()` hook, 支持 `zh` / `en` 切换

- [ ] **Step 1: 配置 i18next**

File: `web-console/src/i18n/index.ts`

```typescript
import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import zh from './zh.json'
import en from './en.json'

i18n
  .use(initReactI18next)
  .init({
    resources: {
      zh: { translation: zh },
      en: { translation: en },
    },
    lng: localStorage.getItem('language') || 'zh',
    fallbackLng: 'zh',
    interpolation: {
      escapeValue: false,
    },
  })

export default i18n
```

- [ ] **Step 2: 创建翻译文件**

File: `web-console/src/i18n/zh.json`

```json
{
  "common": {
    "login": "登录",
    "logout": "退出登录",
    "cancel": "取消",
    "confirm": "确认"
  },
  "login": {
    "title": "Yu Console",
    "subtitle": "对象存储管理平台",
    "accessKey": "Access Key",
    "secretKey": "Secret Key",
    "loginButton": "登 录"
  }
}
```

File: `web-console/src/i18n/en.json`

```json
{
  "common": {
    "login": "Login",
    "logout": "Logout",
    "cancel": "Cancel",
    "confirm": "Confirm"
  },
  "login": {
    "title": "Yu Console",
    "subtitle": "Object Storage Management Platform",
    "accessKey": "Access Key",
    "secretKey": "Secret Key",
    "loginButton": "Login"
  }
}
```

- [ ] **Step 3: 在 main.tsx 中引入**

Edit: `web-console/src/main.tsx`

```typescript
import React from 'react'
import ReactDOM from 'react-dom/client'
import './i18n'  // 引入 i18n
import './index.css'
import App from './App.tsx'

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
)
```

- [ ] **Step 4: 验证翻译**

在 `App.tsx` 中测试：

```tsx
import { useTranslation } from 'react-i18next'

function App() {
  const { t, i18n } = useTranslation()
  
  return (
    <div className="p-8">
      <h1>{t('login.title')}</h1>
      <p>{t('login.subtitle')}</p>
      <button onClick={() => i18n.changeLanguage('en')}>EN</button>
      <button onClick={() => i18n.changeLanguage('zh')}>中文</button>
    </div>
  )
}
```

Run: `npm run dev`，点击按钮切换语言，确认文案改变

- [ ] **Step 5: Commit**

```bash
git add web-console/
git commit -m "feat(frontend): add i18n support (Chinese/English)"
```

---

### Task 9: 实现登录页

**Files:**
- Create: `web-console/src/pages/Login/Login.tsx`
- Create: `web-console/src/pages/Login/index.ts`
- Create: `web-console/src/api/console-api.ts`
- Create: `web-console/src/api/interceptor.ts`
- Modify: `web-console/src/App.tsx`

**Interfaces:**
- Consumes: `POST /api/v1/login` (Console API)
- Produces: 完整的登录页面，输入 Access Key / Secret Key 后跳转

- [ ] **Step 1-5:** 实现 API 客户端、登录页组件、路由配置、验证、提交

完整代码见计划文档，包含：
- `api/interceptor.ts` - axios 实例和拦截器
- `api/console-api.ts` - login/logout/session 接口
- `pages/Login/Login.tsx` - 登录页 UI（shadcn/ui + i18n）

验证：访问 `http://localhost:5173/login`，显示登录表单

Commit: `git commit -m "feat(frontend): implement login page with i18n"`

---

### Task 10: 配置 Makefile 串联构建

**Files:**
- Modify: `Makefile`

**Interfaces:**
- Produces: `make build-ui`, `make build`, `make dev-ui`, `make dev-server`

- [ ] **Step 1: 在 Makefile 顶部添加 Yu Console 构建目标**

```makefile
WEB_CONSOLE_DIR := web-console
YU_ASSETS_DIR := pkg/yuconsoleassets/dist

.PHONY: build-ui
build-ui:
	cd $(WEB_CONSOLE_DIR) && npm install && npm run build

.PHONY: dev-ui
dev-ui:
	cd $(WEB_CONSOLE_DIR) && npm run dev

.PHONY: dev-server
dev-server:
	go run . server /data --console-address :9001
```

- [ ] **Step 2: 修改 build 目标依赖 build-ui**

找到现有的 `build:` 行，改为 `build: build-ui`

- [ ] **Step 3: 验证构建**

Run: `make build-ui`
Expected: 生成 `pkg/yuconsoleassets/dist/index.html`

Run: `make build`
Expected: 编译出嵌入前端的 minio 二进制

- [ ] **Step 4: 测试完整流程**

```bash
./minio server /data --console-address :9001
```

访问 `http://localhost:9001/login`，输入 `minioadmin` / `minioadmin`

Expected: 登录成功跳转到 `/`

- [ ] **Step 5: Commit**

```bash
git commit -m "feat(build): add Makefile targets for Yu Console"
```

---

## Phase 1 完成检查

- [ ] 后端编译：`go build ./cmd`
- [ ] 前端构建：`make build-ui`
- [ ] 登录页显示：访问 `/login`
- [ ] API 返回 401：`curl http://localhost:9001/api/v1/yu/users`

---

## 执行选择

计划已保存。选择执行方式：

1. **Subagent-Driven** - 每个 Task 派发 subagent
2. **Inline Execution** - executing-plans 批量执行

