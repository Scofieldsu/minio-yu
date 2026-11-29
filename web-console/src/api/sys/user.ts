import { LoginParams, LoginResultModel, GetUserInfoModel, RoleInfo } from './model/userModel';
import { ErrorMessageMode } from '#/axios';
import { RoleEnum } from '@/enums/roleEnum';
import { useI18n } from '@/hooks/web/useI18n';
import { consoleLogin, consoleLogout } from '../console';
import { getWhoami } from '../yu';
import { errMsg, httpStatus } from '../http';

// 会话由服务端 HttpOnly cookie 维持，前端 token 只是"已登录"标记
const SESSION_MARK = 'cookie';

export async function loginApi(
  params: LoginParams,
  _mode: ErrorMessageMode = 'modal',
): Promise<LoginResultModel> {
  try {
    await consoleLogin({ accessKey: params.username, secretKey: params.password });
  } catch (err) {
    const status = httpStatus(err);
    const { t } = useI18n();
    throw new Error(status === 401 || status === 403 ? t('yu.login.invalid') : errMsg(err));
  }
  return { userId: params.username, token: SESSION_MARK, roles: [] };
}

export async function getUserInfo(): Promise<GetUserInfoModel> {
  const me = await getWhoami();
  const roles: RoleInfo[] = [me.isAdmin ? RoleEnum.ADMIN : RoleEnum.USER].map((r) => ({
    roleName: r,
    value: r,
  }));
  if (me.isRoot) roles.push({ roleName: RoleEnum.ROOT, value: RoleEnum.ROOT });
  return {
    userId: me.accessKey,
    username: me.accessKey,
    realName: me.accessKey,
    avatar: '',
    roles,
  };
}

export function getPermCode(): Promise<string[]> {
  return Promise.resolve([]);
}

export async function doLogout() {
  await consoleLogout();
}
