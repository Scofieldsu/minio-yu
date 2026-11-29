# Starter · 统一风格控制台

基于 Vben Admin 2.11.5（Vue 3 + ant-design-vue 4 + Vite 5）的起步工程。内置四套界面主题、分组下拉菜单、中心页标签和一组示例页，数据全部由前端本地 mock 返回，不需要后端，装完依赖就能跑。

设计思路、核心规则和令牌说明见上一级的 [`docs/`](../docs/)。

## 快速开始

```bash
pnpm i
pnpm dev      # 默认 http://localhost:5173 ，登录 admin / 123456
pnpm build    # 产物输出到 dist/
```

环境要求：Node ≥ 18.12，pnpm ≥ 9（`packageManager` 锁定 pnpm@9.0.4）。`pnpm-lock.yaml` 已随工程提交，装出来的依赖版本与验证时一致。

## 示例页

| 菜单 | 路径 | 演示什么 | 文件 |
| --- | --- | --- | --- |
| 总览 | `/dashboard/index` | 统计卡片、骨架屏、跟随主题取色的 ECharts、进度条 | `views/example/dashboard/index.vue` |
| 任务中心 ▸ 日常 | `/task/monitor` `/task/queue` `/task/logs` | 中心页：三条路由共用一个页面实例，FlowTabs 切换；状态条、平台卡片、深色日志终端 | `views/example/task/TaskHub.vue`、`tabs/*` |
| 任务中心 ▸ 记录 | `/task/list` | 筛选栏 + 表格 + 分页 + 详情抽屉，状态徽标 | `views/example/task/TaskList.vue` |
| 流程设置 | `/flow/index?tab=basic` | 分步设置页：带箭头的步骤标签、未保存提醒、卡片式渠道列表、浅色按钮 | `views/example/flow/*` |
| 系统配置 ▸ 外链管理 | `/system/links` | 顶栏九宫格外链的增删改 | `views/example/system/ExternalLinks.vue` |
| 系统配置 ▸ 样式参考 | `/system/tokens` | 主题卡片切换器、全部令牌实时取值、色相 / 徽标 / 按钮样例 | `views/example/system/DesignTokens.vue` |

切换主题：顶栏右侧显示当前主题名的下拉（色块 + 「晴空 ▾」），或「样式参考」页的主题卡片。

## 目录地图

只列和风格、示例有关的部分，其余是 Vben 原样。

```
index.html                         首帧脚本：渲染前写入 data-app-theme，刷新不闪色
src/
├── design/
│   ├── themes/                    四套主题的令牌（sky / obsidian / ink / crimson）+ 别名 + 框架层
│   ├── linear-components.css      antd 组件的统一覆盖 + 全局页面类（sec-title、status-badge 等）
│   └── patterns/settings-layout.less   设置类页面版式（状态条、平台卡片、浅色按钮、env-pill、unsaved-dot），只能在 scoped 样式里 @import
├── settings/themeSetting.ts       主题清单（名称、描述、明暗、缩略预览色）
├── logics/theme/
│   ├── appTheme.ts                applyAppTheme()：把主题落到 <html>
│   └── antdTheme.ts               每套主题的 antd Design Token
├── components/
│   ├── Application/src/AppThemePicker.vue   主题选择器（下拉 / 卡片两种形态）
│   ├── Application/src/AppLauncher.vue      顶栏九宫格外链
│   ├── Menu/                      顶部菜单：meta.color 分组色、meta.group 下拉分组
│   ├── FlowTabs/                  中心页标签（FlowTabs + 状态点、moduleHueVars、module-tabs.less）
│   └── Patterns/                  SegTabs、StickySaveBar、HelpPopover、ActionResult、LogViewer、ConfigDiffView
├── hooks/web/useUnsavedGuard.ts   未保存修改的离开拦截、放弃确认
├── layouts/page/index.vue         页面过渡；meta.hub 相同的路由共用页面实例
├── router/routes/modules/example.ts   全部菜单与路由
├── api/example/index.ts           示例页的数据接口（当前走 mock）
├── api/sys/user.ts                登录 / 用户信息（当前走 mock）
├── views/sys/login/               登录页（跟随主题的字符雨 + 玻璃卡片）
├── mock/                          mockResolve / mockReject / loadStored / saveStored + 示例数据
└── views/example/                 示例页
```

## 改成自己的项目

1. **改名**：`.env` 的 `VITE_GLOB_APP_TITLE`，`src/locales/lang/*/sys.json` 的 `signInTitle`，`views/sys/login/Login.vue` 左侧的大字，`public/` 下的 logo 与 favicon。
2. **换菜单**：编辑 `router/routes/modules/example.ts`，或按业务拆成多个模块文件（同目录下的 `*.ts` 会被自动收集）。
3. **删示例**：删掉 `views/example/` 下不要的目录，同时删掉对应路由。建议保留「样式参考」页，调主题时对照用。
4. **默认主题**：改 `settings/themeSetting.ts` 的 `DEFAULT_APP_THEME`，并同步 `index.html` 首帧脚本里的兜底值 `'sky'`。

## 新增一个页面

一级菜单（带下拉分组）：

```ts
// router/routes/modules/order.ts
import type { AppRouteModule } from '@/router/types';
import { LAYOUT } from '@/router/constant';

const order: AppRouteModule = {
  path: '/order',
  name: 'Order',
  component: LAYOUT,
  redirect: '/order/list',
  meta: { orderNo: 40, title: '订单', icon: 'ant-design:shopping-outlined', color: 'green' },
  children: [
    { path: 'list', name: 'OrderList', component: () => import('@/views/order/OrderList.vue'),
      meta: { title: '订单列表', group: '日常' } },
    { path: 'refund', name: 'OrderRefund', component: () => import('@/views/order/Refund.vue'),
      meta: { title: '退款处理', group: '日常' } },
    { path: 'report', name: 'OrderReport', component: () => import('@/views/order/Report.vue'),
      meta: { title: '月度报表', group: '统计' } },
  ],
};
export default order;
```

- `meta.color` 填色相名：`indigo` `green` `blue` `orange` `violet` `cyan` `slate`。`red` 留给错误状态，不要用在菜单上。
- `meta.group` 相邻且相同的子项归为一组，下拉里显示分组标题。
- 页面组件必须是**单一根元素**（页面过渡是 out-in 模式，多根节点会导致切换后白屏）。抽屉、弹窗也放进根节点里。

页面骨架照抄示例页即可：根节点 `<div class="page">`，区块标题用 `<span class="sec-title tint-blue"><图标 />标题</span>`，颜色只写 `var(--令牌)`。规则见 [`docs/02-core-rules.md`](../docs/02-core-rules.md)。

中心页（多个标签共用一个页面）的写法见 `views/example/task/TaskHub.vue` 和 `example.ts` 里的 `meta.hub` / `meta.tab`。

## 接真实后端

数据接口集中在 `src/api/`，页面只调用这些函数。替换时保持函数签名不变，把函数体换成 `defHttp`：

```ts
import { defHttp } from '@/utils/http/axios';

export function getTasks(params: TaskQuery) {
  return defHttp.get<{ total: number; items: DemoTask[] }>({ url: '/tasks', params });
}
```

还需要：

- **代理**：在 `vite.config.ts` 的 `server.proxy` 打开示例里注释掉的配置，指向后端地址。
- **响应格式**：`defHttp` 默认按 `{ code: 0, result, message }` 解包（`utils/http/axios/index.ts` 的 `transformResponseHook`），后端格式不同时改这里。
- **登录**：`api/sys/user.ts` 的 `loginApi`、`getUserInfo`、`doLogout` 换成真实请求；`getPermCode` 不用权限码可以保持返回空数组。

## 本地 mock 约定

- `mockResolve(data, delay)`：模拟网络延迟后返回数据的深拷贝，页面改动不会污染样例数据。
- `mockReject(message)`：模拟接口报错。
- `loadStored(key, fallback)` / `saveStored(key, value)`：需要「保存后刷新还在」的示例用 localStorage 存，键名统一以 `starter_` 开头。清掉这些键即恢复初始数据（流程设置页右上角的「恢复示例」就是这么做的）。
- 示例数据在 `src/mock/data.ts`，用固定种子生成，每次刷新内容一致；时间戳相对当前时间计算。

## 已知情况

- `pnpm type:check`（vue-tsc）会报 30 余条 Vben 脚手架自带的类型错误（VxeTable、Modal、Tree、SettingDrawer 等），示例页本身无类型错误；`pnpm build` 不做类型检查，不受影响。
