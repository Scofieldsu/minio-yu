import { LoginParams, LoginResultModel, GetUserInfoModel } from './model/userModel';
import { ErrorMessageMode } from '#/axios';
import { mockReject, mockResolve } from '@/mock';

// 本地 mock 账号；接真实后端时把下面几个函数换成 defHttp 请求
const DEMO_USERS: Record<string, { password: string; realName: string }> = {
  admin: { password: '123456', realName: 'admin' },
};
const USER_KEY = 'starter_current_user';

export async function loginApi(
  params: LoginParams,
  _mode: ErrorMessageMode = 'modal',
): Promise<LoginResultModel> {
  const user = DEMO_USERS[params.username];
  if (!user || user.password !== params.password) {
    return mockReject('用户名或密码错误');
  }
  localStorage.setItem(USER_KEY, params.username);
  return mockResolve({
    userId: params.username,
    token: `mock-token-${params.username}`,
    roles: [{ roleName: 'super', value: 'super' }],
  });
}

export async function getUserInfo(): Promise<GetUserInfoModel> {
  const name = localStorage.getItem(USER_KEY) || 'admin';
  return mockResolve({
    userId: name,
    username: name,
    realName: DEMO_USERS[name]?.realName || name,
    avatar: '',
    desc: '',
    roles: [{ roleName: 'super', value: 'super' }],
  } as GetUserInfoModel);
}

/** ROUTE_MAPPING 权限模式下不会被调用，留空实现兜底 */
export function getPermCode(): Promise<string[]> {
  return Promise.resolve([]);
}

export async function doLogout() {
  localStorage.removeItem(USER_KEY);
}
