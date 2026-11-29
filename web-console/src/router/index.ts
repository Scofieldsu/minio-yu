import type { RouteRecordRaw } from 'vue-router';
import type { App } from 'vue';

import { createRouter, createWebHashHistory } from 'vue-router';
import { basicRoutes, asyncRoutes } from './routes';

// 合并所有路由，去重（PAGE_NOT_FOUND_ROUTE 在 basicRoutes 和 asyncRoutes 中都存在）
// 注意：PAGE_NOT_FOUND_ROUTE 的 path=/:path(.*)* 是通配路由，必须放在最后
const allRoutes: any[] = [...basicRoutes];
for (const r of asyncRoutes) {
  if (!allRoutes.some((x: any) => x.name === r.name)) {
    allRoutes.push(r);
  }
}

// 全部路由静态注册、由 permissionGuard 按角色拦截，重置时都要保留：
// 否则登出再登录后，无权访问的地址会落到 404 而不是跳回首页
const WHITE_NAME_LIST: string[] = [];
const getRouteNames = (array: any[]) =>
  array.forEach((item) => {
    WHITE_NAME_LIST.push(item.name);
    getRouteNames(item.children || []);
  });
getRouteNames(allRoutes);

// app router
// 创建一个可以被 Vue 应用程序使用的路由实例
export const router = createRouter({
  // 创建一个 hash 历史记录。
  history: createWebHashHistory(import.meta.env.VITE_PUBLIC_PATH),
  // 应该添加到路由的初始路由列表。
  routes: allRoutes as unknown as RouteRecordRaw[],
  // 是否应该禁止尾部斜杠。默认为假
  strict: true,
  scrollBehavior: () => ({ left: 0, top: 0 }),
});

// reset router
export function resetRouter() {
  router.getRoutes().forEach((route) => {
    const { name } = route;
    if (name && !WHITE_NAME_LIST.includes(name as string)) {
      router.hasRoute(name) && router.removeRoute(name);
    }
  });
}

// config router
// 配置路由器
export function setupRouter(app: App<Element>) {
  app.use(router);
}
