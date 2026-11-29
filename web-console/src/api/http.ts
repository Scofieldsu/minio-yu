import axios, { AxiosError } from 'axios';
import { useUserStoreWithOut } from '@/store/modules/user';

// 后端返回原始 JSON（不是 {code,result,message} 包装），所以不用 defHttp
export const http = axios.create({
  baseURL: '/api/v1',
  withCredentials: true,
  timeout: 60_000,
});

let loggingOut = false;

http.interceptors.response.use(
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

// Yu 接口错误体 {error}，console 接口错误体 {message, detailedMessage}
export function errMsg(err: unknown): string {
  const e = err as AxiosError<{ error?: string; message?: string; detailedMessage?: string }>;
  const data = e?.response?.data;
  return data?.error || data?.detailedMessage || data?.message || e?.message || String(err);
}

export function httpStatus(err: unknown): number | undefined {
  return (err as AxiosError)?.response?.status;
}
