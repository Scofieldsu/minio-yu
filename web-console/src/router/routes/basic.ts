import type { AppRouteRecordRaw } from '@/router/types';
import { t } from '@/hooks/web/useI18n';
import { REDIRECT_NAME, LAYOUT, EXCEPTION_COMPONENT, PAGE_NOT_FOUND_NAME } from '@/router/constant';

// 404 on a page
export const PAGE_NOT_FOUND_ROUTE: AppRouteRecordRaw = {
  path: '/:path(.*)*',
  // 新版 vue-router 的开发构建禁止子路由与祖先同名（启动即抛错白屏）；匹配到的 404 是下面的子路由
  name: `${PAGE_NOT_FOUND_NAME}Layout`,
  component: LAYOUT,
  meta: {
    title: 'ErrorPage',
    hideBreadcrumb: true,
    hideMenu: true,
  },
  children: [
    {
      path: '/:path(.*)*',
      name: PAGE_NOT_FOUND_NAME,
      component: EXCEPTION_COMPONENT,
      meta: {
        title: 'ErrorPage',
        hideBreadcrumb: true,
        hideMenu: true,
      },
    },
  ],
};

export const REDIRECT_ROUTE: AppRouteRecordRaw = {
  path: '/redirect',
  component: LAYOUT,
  name: 'RedirectTo',
  meta: {
    title: REDIRECT_NAME,
    hideBreadcrumb: true,
    hideMenu: true,
  },
  children: [
    {
      path: '/redirect/:path(.*)/:_redirect_type(.*)/:_origin_params(.*)?',
      name: REDIRECT_NAME,
      component: () => import('@/views/sys/redirect/index.vue'),
      meta: {
        title: REDIRECT_NAME,
        hideBreadcrumb: true,
      },
    },
  ],
};

// 公开分享页：不进布局、免登录（后端把 /s/<code> 302 到 /#/s/<code>）
export const PUBLIC_SHARE_ROUTE: AppRouteRecordRaw = {
  path: '/s/:code',
  name: 'PublicShare',
  component: () => import('@/views/share/index.vue'),
  meta: {
    title: 'yu.share.title',
    ignoreAuth: true,
    hideBreadcrumb: true,
    hideMenu: true,
  },
};

// 首次运行的初始化向导：不进布局、免登录（只在启动器未初始化时可进，见 permissionGuard）
export const SETUP_ROUTE: AppRouteRecordRaw = {
  path: '/setup',
  name: 'Setup',
  component: () => import('@/views/setup/index.vue'),
  meta: {
    title: 'routes.yu.setup',
    ignoreAuth: true,
    hideBreadcrumb: true,
    hideMenu: true,
  },
};

export const ERROR_LOG_ROUTE: AppRouteRecordRaw = {
  path: '/error-log',
  name: 'ErrorLog',
  component: LAYOUT,
  redirect: '/error-log/list',
  meta: {
    title: 'ErrorLog',
    hideBreadcrumb: true,
    hideChildrenInMenu: true,
  },
  children: [
    {
      path: 'list',
      name: 'ErrorLogList',
      component: () => import('@/views/sys/error-log/index.vue'),
      meta: {
        title: t('routes.basic.errorLogList'),
        hideBreadcrumb: true,
        currentActiveMenu: '/error-log',
      },
    },
  ],
};
