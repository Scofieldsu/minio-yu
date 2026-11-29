/**
 * 公开分享接口（/api/v1/yu/share/{code}），免登录；只返回 403/404/410/429，不会触发 401 登出
 */
import { http } from './http';

const enc = encodeURIComponent;
const BASE = '/api/v1/yu/share';

export interface ShareCrumb {
  name: string;
  prefix: string;
}

export interface ShareRow {
  key: string;
  name: string;
  folder: boolean;
  size?: number;
  lastModified?: string | null;
}

/** 有提取码且未验证时只有 code/title/count/expires_at/needs_password；crumbs 第一项 name 为空表示"全部文件" */
export interface ShareView {
  code: string;
  title: string;
  /** 分享的条目数 */
  count: number;
  expires_at: string | null;
  needs_password: boolean;
  single_file?: boolean;
  prefix?: string;
  crumbs?: ShareCrumb[];
  rows?: ShareRow[];
}

export const getShare = (code: string, prefix?: string) =>
  http
    .get<ShareView>(`/yu/share/${enc(code)}`, { params: { prefix: prefix || undefined } })
    .then((r) => r.data);

/** 验证通过后服务端写入 HttpOnly cookie，之后重新 getShare 即可 */
export const verifyShare = (code: string, password: string) =>
  http.post<{ ok: boolean }>(`/yu/share/${enc(code)}/verify`, { password }).then((r) => r.data);

export const shareDownloadUrl = (code: string, path: string) =>
  `${BASE}/${enc(code)}/download?path=${enc(path)}`;

/** prefix 为空时打包分享的全部条目 */
export const shareZipUrl = (code: string, prefix?: string) =>
  `${BASE}/${enc(code)}/zip${prefix ? `?prefix=${enc(prefix)}` : ''}`;
