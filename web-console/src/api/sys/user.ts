import { LoginParams, LoginResultModel, GetUserInfoModel } from './model/userModel';
import { ErrorMessageMode } from '#/axios';
import { RoleEnum } from '@/enums/roleEnum';
import { PageEnum } from '@/enums/pageEnum';
import { useI18n } from '@/hooks/web/useI18n';
import { consoleLogin, consoleLogout } from '../console';
import { launcherLogin, probeLauncherStatus } from '../launcher';
import { getWhoami } from '../yu';
import { errMsg, httpStatus } from '../http';

// 会话由服务端 HttpOnly cookie 维持，前端 token 只是"已登录"标记
const SESSION_MARK = 'cookie';

export async function loginApi(
  params: LoginParams,
  _mode: ErrorMessageMode = 'modal',
): Promise<LoginResultModel> {
  const { t } = useI18n();
  const req = { accessKey: params.username, secretKey: params.password };
  try {
    await consoleLogin(req);
  } catch (err) {
    const status = httpStatus(err);
    if (status !== 503) {
      throw new Error(loginErrorText(status, err));
    }
    // minio 未运行：用管理员账号登录启动器，进入服务管理
    try {
      await launcherLogin(req);
    } catch (err2) {
      const s2 = httpStatus(err2);
      throw new Error(s2 === 401 ? t('yu.login.minioDownAdminOnly') : loginErrorText(s2, err2));
    }
  }
  return { userId: params.username, token: SESSION_MARK, roles: [] };
}

function loginErrorText(status: number | undefined, err: unknown): string {
  const { t } = useI18n();
  if (status === 401 || status === 403) return t('yu.login.invalid');
  if (status === 429) return t('yu.login.tooMany');
  return errMsg(err);
}

// 角色 = minio 身份（whoami）+ 是否持有启动器会话；minio 未运行时只剩启动器会话，首页改为服务管理
export async function getUserInfo(): Promise<GetUserInfoModel> {
  const [me, launcher] = await Promise.all([
    getWhoami().catch((err) => {
      if (httpStatus(err) === 503) return null;
      throw err;
    }),
    probeLauncherStatus().catch(() => null),
  ]);
  if (!me && !launcher) {
    throw new Error('minio is not running');
  }
  const roles: RoleEnum[] = [];
  if (me) {
    roles.push(me.isAdmin ? RoleEnum.ADMIN : RoleEnum.USER);
    if (me.isRoot) roles.push(RoleEnum.ROOT);
  }
  if (launcher) roles.push(RoleEnum.LAUNCHER);
  const name = me?.accessKey || launcher?.user || '';
  return {
    userId: name,
    username: name,
    realName: name,
    avatar: '',
    roles: roles.map((r) => ({ roleName: r, value: r })),
    homePath: me ? undefined : PageEnum.SERVICE,
  };
}

export function getPermCode(): Promise<string[]> {
  return Promise.resolve([]);
}

// 控制台登出接口同时清除启动器会话（minio 未运行时由启动器直接应答）
export async function doLogout() {
  await consoleLogout();
}
