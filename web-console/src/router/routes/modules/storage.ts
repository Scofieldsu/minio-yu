import type { AppRouteModule } from '@/router/types';
import { LAYOUT } from '@/router/constant';
import { RoleEnum } from '@/enums/roleEnum';

// 需要 minio 身份；只持有启动器会话（minio 未运行）时不显示
const roles = [RoleEnum.ADMIN, RoleEnum.USER];

const storage: AppRouteModule = {
  path: '/storage',
  name: 'StorageRoot',
  component: LAYOUT,
  redirect: '/storage/index',
  meta: {
    orderNo: 20,
    icon: 'ant-design:cloud-server-outlined',
    title: 'routes.yu.storage',
    color: 'green',
    hideChildrenInMenu: true,
    roles,
  },
  children: [
    {
      path: 'index',
      name: 'StorageIndex',
      component: () => import('@/views/storage/index.vue'),
      meta: {
        title: 'routes.yu.storage',
        icon: 'ant-design:cloud-server-outlined',
        // 页面用 ?bucket=&prefix= 同步位置；固定视图 key，切目录不重建页面（否则会取消进行中的上传）
        hub: 'storage',
        roles,
      },
    },
  ],
};

export default storage;
