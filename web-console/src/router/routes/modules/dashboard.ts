import type { AppRouteModule } from '@/router/types';
import { LAYOUT } from '@/router/constant';

const dashboard: AppRouteModule = {
  path: '/dashboard',
  name: 'DashboardRoot',
  component: LAYOUT,
  redirect: '/dashboard/index',
  meta: {
    orderNo: 10,
    icon: 'ant-design:fund-outlined',
    title: 'routes.yu.dashboard',
    color: 'indigo',
    hideChildrenInMenu: true,
  },
  children: [
    {
      path: 'index',
      name: 'Dashboard',
      component: () => import('@/views/dashboard/index.vue'),
      meta: { title: 'routes.yu.dashboard', icon: 'ant-design:fund-outlined' },
    },
  ],
};

export default dashboard;
