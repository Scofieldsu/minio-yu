import type { AppRouteModule } from '@/router/types';
import { LAYOUT } from '@/router/constant';
import { RoleEnum } from '@/enums/roleEnum';

// 四个标签都是真实路由，共用 IamHub 组件实例（meta.hub）
const IamHub = () => import('@/views/iam/IamHub.vue');
const roles = [RoleEnum.ADMIN];

const iam: AppRouteModule = {
  path: '/iam',
  name: 'Iam',
  component: LAYOUT,
  redirect: '/iam/users',
  meta: {
    orderNo: 30,
    icon: 'ant-design:safety-certificate-outlined',
    title: 'routes.yu.iam',
    color: 'violet',
    roles,
  },
  children: [
    {
      path: 'users',
      name: 'IamUsers',
      component: IamHub,
      meta: { title: 'routes.yu.users', icon: 'ant-design:user-outlined', hub: 'iam', tab: 'users', roles },
    },
    {
      path: 'groups',
      name: 'IamGroups',
      component: IamHub,
      meta: { title: 'routes.yu.groups', icon: 'ant-design:team-outlined', hub: 'iam', tab: 'groups', roles },
    },
    {
      path: 'policies',
      name: 'IamPolicies',
      component: IamHub,
      meta: {
        title: 'routes.yu.policies',
        icon: 'ant-design:file-protect-outlined',
        hub: 'iam',
        tab: 'policies',
        roles,
      },
    },
    {
      path: 'access-keys',
      name: 'IamAccessKeys',
      component: IamHub,
      meta: {
        title: 'routes.yu.accessKeys',
        icon: 'ant-design:key-outlined',
        hub: 'iam',
        tab: 'access-keys',
        roles,
      },
    },
  ],
};

export default iam;
