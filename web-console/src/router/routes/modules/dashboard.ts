import type { AppRouteModule } from '@/router/types';
import { LAYOUT } from '@/router/constant';
import { RoleEnum } from '@/enums/roleEnum';

// 需要 minio 身份；只持有启动器会话（minio 未运行）时不显示
const roles = [RoleEnum.ADMIN, RoleEnum.USER];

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
    roles,
  },
  children: [
    {
      path: 'index',
      name: 'Dashboard',
      component: () => import('@/views/dashboard/index.vue'),
      meta: { title: 'routes.yu.dashboard', icon: 'ant-design:fund-outlined', roles },
    },
  ],
};

export default dashboard;
