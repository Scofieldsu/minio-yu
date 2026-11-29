import { http } from './http';
import type { AdminInfo, LoginRequest } from './types';

// minio console 自带接口，登录成功后由服务端写 HttpOnly 会话 cookie
export const consoleLogin = (req: LoginRequest) => http.post('/login', req);
export const consoleLogout = () => http.post('/logout', {});
export const getSession = () => http.get('/session').then((r) => r.data);
export const getAdminInfo = () => http.get<AdminInfo>('/admin/info').then((r) => r.data);
