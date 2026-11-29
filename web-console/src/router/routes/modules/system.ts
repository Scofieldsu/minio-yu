import type { AppRouteModule } from '@/router/types';
import { LAYOUT } from '@/router/constant';
import { RoleEnum } from '@/enums/roleEnum';

// 服务管理只需启动器会话；配置页上半部（config.env）要启动器会话，下半部（MinIO 运行时配置）要 ADMIN
const roles = [RoleEnum.ADMIN, RoleEnum.LAUNCHER];

const system: AppRouteModule = {
  path: '/system',
  name: 'System',
  component: LAYOUT,
  redirect: '/system/config',
  meta: {
    orderNo: 50,
    icon: 'ant-design:setting-outlined',
    title: 'routes.yu.system',
    color: 'blue',
    roles,
  },
  children: [
    {
      path: 'service',
      name: 'ServiceManage',
      component: () => import('@/views/system/service/index.vue'),
      meta: {
        title: 'routes.yu.service',
        icon: 'ant-design:cloud-sync-outlined',
        roles: [RoleEnum.LAUNCHER],
      },
    },
    {
      path: 'config',
      name: 'MinioConfig',
      component: () => import('@/views/system/config/index.vue'),
      meta: { title: 'routes.yu.config', icon: 'ant-design:control-outlined', roles },
    },
    {
      // 主题核对用，不进菜单
      path: 'tokens',
      name: 'DesignTokens',
      component: () => import('@/views/dev/DesignTokens.vue'),
      meta: { title: 'routes.yu.tokens', icon: 'ant-design:bg-colors-outlined', hideMenu: true },
    },
  ],
};

export default system;
