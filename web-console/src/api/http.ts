import axios, { AxiosError, AxiosInstance } from 'axios';
import { message } from 'ant-design-vue';
import { useUserStoreWithOut } from '@/store/modules/user';
import { useI18n } from '@/hooks/web/useI18n';

let loggingOut = false;
let lastDownNotice = 0;

// 会话失效（401）时登出回登录页；登录/登出接口本身除外
export function withAuthRedirect(instance: AxiosInstance): AxiosInstance {
  instance.interceptors.response.use(
    (res) => res,
    async (err: AxiosError) => {
      const url = err.config?.url || '';
      const skip = url.endsWith('/login') || url.endsWith('/logout');
      if (err.response?.status === 401 && !skip && !loggingOut) {
        const userStore = useUserStoreWithOut();
        if (userStore.getToken) {
          loggingOut = true;
          try {
            await userStore.logout(false);
          } finally {
            loggingOut = false;
          }
        }
      }
      return Promise.reject(err);
    },
  );
  return instance;
}

// 后端返回原始 JSON（不是 {code,result,message} 包装），所以不用 defHttp
export const http = withAuthRedirect(
  axios.create({
    baseURL: '/api/v1',
    withCredentials: true,
    timeout: 60_000,
  }),
);

// minio 未运行时启动器返回 503 minio_down：节流提示一次，引导去服务管理
http.interceptors.response.use(
  (res) => res,
  (err: AxiosError<{ code?: string }>) => {
    const url = err.config?.url || '';
    const quiet = url.endsWith('/login') || url.endsWith('/yu/whoami');
    if (err.response?.status === 503 && err.response.data?.code === 'minio_down' && !quiet) {
      if (Date.now() - lastDownNotice > 10_000) {
        lastDownNotice = Date.now();
        const { t } = useI18n();
        message.warning({ content: t('yu.launcher.minioDown'), key: 'minio-down' });
      }
    }
    return Promise.reject(err);
  },
);

// Yu 接口错误体 {error}，console 接口错误体 {message, detailedMessage}
export function errMsg(err: unknown): string {
  const e = err as AxiosError<{ error?: string; message?: string; detailedMessage?: string }>;
  const data = e?.response?.data;
  return data?.error || data?.detailedMessage || data?.message || e?.message || String(err);
}

export function httpStatus(err: unknown): number | undefined {
  return (err as AxiosError)?.response?.status;
}
