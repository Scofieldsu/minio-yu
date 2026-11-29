import type { Router, RouteLocationNormalized } from 'vue-router';

import { usePermissionStoreWithOut } from '@/store/modules/permission';

import { PageEnum } from '@/enums/pageEnum';
import { RoleEnum } from '@/enums/roleEnum';
import { useUserStoreWithOut } from '@/store/modules/user';
import { launcherPing, type LauncherPing } from '@/api/launcher';

const LOGIN_PATH = PageEnum.BASE_LOGIN;

const whitePathList: PageEnum[] = [LOGIN_PATH];

// 公开页面（分享页）：登录与否都直接放行，也不拉用户信息（会话过期时 401 会触发登出跳转）
const publicPrefixList = ['/s/'];

// 页面加载后只探测一次启动器；不是由启动器提供页面（如直接运行 minio server）时为 null
let pingOnce: Promise<LauncherPing | null> | undefined;
function getPing() {
  pingOnce ??= launcherPing().catch(() => null);
  return pingOnce;
}

function deniedByRole(to: RouteLocationNormalized, roles: RoleEnum[]) {
  return to.matched.some((r) => {
    const need = r.meta?.roles as RoleEnum[] | undefined;
    return Array.isArray(need) && !need.some((x) => roles.includes(x));
  });
}

export function createPermissionGuard(router: Router) {
  const userStore = useUserStoreWithOut();
  const permissionStore = usePermissionStoreWithOut();
  router.beforeEach(async (to, from, next) => {
    // 启动器尚未初始化：只能进初始化向导；初始化之后向导不可再进
    const ping = await getPing();
    if (ping && !ping.initialized) {
      if (to.path === PageEnum.SETUP) next();
      else next({ path: PageEnum.SETUP, replace: true });
      return;
    }
    if (to.path === PageEnum.SETUP) {
      next({ path: LOGIN_PATH, replace: true });
      return;
    }

    const token = userStore.getToken;

    // 白名单直接放行
    if (
      whitePathList.includes(to.path as PageEnum) ||
      publicPrefixList.some((p) => to.path.startsWith(p))
    ) {
      next();
      return;
    }

    // 未登录 → 跳转登录页
    if (!token) {
      if (to.meta.ignoreAuth) {
        next();
        return;
      }
      next({
        path: LOGIN_PATH,
        replace: true,
        query: to.fullPath ? { redirect: to.fullPath } : {},
      });
      return;
    }

    // 首次加载：获取用户信息 + 构建菜单（路由已静态注册，buildRoutesAction 只用于生成菜单数据）
    if (userStore.getLastUpdateTime === 0) {
      const info = await userStore.getUserInfoAction();
      if (!info && userStore.getToken) {
        // minio 未运行且没有启动器会话（非管理员账号）：回登录页
        await userStore.logout(false);
        next(false);
        return;
      }
    }
    if (!permissionStore.getIsDynamicAddedRoute) {
      await permissionStore.buildRoutesAction();
      permissionStore.setDynamicAddedRoute(true);
    }

    // 路由已静态注册，按角色拦截直接输入的地址
    const home = userStore.getUserInfo.homePath || PageEnum.BASE_HOME;
    if (to.path !== home && deniedByRole(to, userStore.getRoleList || [])) {
      next({ path: home, replace: true });
      return;
    }

    next();
  });
}
