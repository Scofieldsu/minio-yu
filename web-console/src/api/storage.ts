/**
 * 文件存储接口（/api/v1/yu/storage），上传下载经控制台同源转发，浏览器带 cookie 即可
 */
import { http } from './http';

const enc = encodeURIComponent;
const BASE = '/api/v1/yu/storage';

export interface BucketInfo {
  name: string;
  created: string | null;
}

export interface ObjectInfo {
  name: string;
  size: number;
  lastModified: string | null;
}

export interface ListObjectsResult {
  files: ObjectInfo[];
  folders: string[];
}

/** 后台任务：小操作直接 done，大操作 running 后轮询 getJob */
export interface JobInfo<T = any> {
  id: string;
  kind: string;
  status: 'running' | 'done' | 'error';
  done: number;
  total: number;
  note: string;
  result: T | null;
  error: string | null;
}

export interface MoveItem {
  src: string;
  dst: string;
  overwrite?: boolean;
}

export interface ExistsResult {
  existing: string[];
  suggestions: Record<string, string>;
}

export interface ObjectStat {
  name: string;
  size: number;
  etag: string;
  md5: string | null;
  contentType: string;
  lastModified: string | null;
  uploader: string;
  uploaderName: string;
}

export interface TextPreview {
  binary: boolean;
  size: number;
  text?: string;
  encoding?: string;
  truncated?: boolean;
}

export interface ZipTicket {
  /** 绝对路径，如 /api/v1/yu/storage/_zip/<token>，一次性 */
  url: string;
  filename: string;
  count: number;
  size: number;
}

export interface ShareRecord {
  code: string;
  bucket: string;
  items: string[];
  base_prefix: string;
  title: string;
  created_by: string;
  created_by_name: string;
  created_at: string;
  expires_at: string | null;
  password: string;
  downloads: number;
  last_access: string;
  expired: boolean;
  url: string;
}

export interface SearchHit {
  bucket: string;
  name: string;
  isFolder: boolean;
  size?: number;
  lastModified?: string | null;
}

export interface UsageInfo {
  size: number;
  count: number;
  updated_at?: string;
}

export interface StatsResult {
  buckets: Record<string, UsageInfo>;
  trash: UsageInfo;
  total: UsageInfo;
  computing: boolean;
  updated_at?: string;
  retention_days: number;
}

export interface TrashEntry {
  id: string;
  kind: 'item' | 'bucket';
  bucket: string;
  path: string;
  name: string;
  is_folder: boolean;
  size: number;
  count: number;
  deleted_by: string;
  deleted_by_name: string;
  deleted_at: string;
  expires_at: string;
}

export interface AuditEntry {
  ts: string;
  action: string;
  user: string;
  name: string;
  ip: string;
  bucket: string;
  paths: string[];
  count: number;
  detail: string;
}

type JobResponse<T = any> = { job: JobInfo<T> };

// ==================== Bucket ====================

export const listBuckets = () => http.get<BucketInfo[]>('/yu/storage/buckets');

export const createBucket = (name: string) =>
  http.post<{ ok: boolean; bucket: string }>('/yu/storage/buckets', { name });

/** 删除 bucket：confirm 必须等于 bucket 名，文件移入回收站 */
export const deleteBucket = (name: string, confirm: string) =>
  http.delete<JobResponse<{ objects: number }>>(`/yu/storage/buckets/${enc(name)}`, {
    params: { confirm },
  });

// ==================== 对象 ====================

export const listObjects = (bucket: string, params?: { prefix?: string }) =>
  http.get<ListObjectsResult>(`/yu/storage/${enc(bucket)}/objects`, { params });

/** 同步拼接下载地址，直接用于 <a>/<img>/<video>/<iframe>；inline 用于预览（不记下载） */
export function downloadUrl(bucket: string, path: string, inline = false): string {
  const url = `${BASE}/${enc(bucket)}/download?path=${enc(path)}`;
  return inline ? `${url}&inline=1` : url;
}

export const uploadObject = (
  bucket: string,
  path: string,
  file: File,
  opts: { onProgress?: (loaded: number) => void; signal?: AbortSignal } = {},
) =>
  http.put<{ ok: boolean; path: string }>(`/yu/storage/${enc(bucket)}/upload`, file, {
    params: { path },
    headers: { 'Content-Type': file.type || 'application/octet-stream' },
    // 大文件可能要传很久
    timeout: 0,
    signal: opts.signal,
    onUploadProgress: (e) => opts.onProgress?.(e.loaded),
  });

/** 删除对象（移入回收站） */
export const deleteObjects = (bucket: string, paths: string[]) =>
  http.delete<JobResponse<{ entries: number; objects: number }>>(
    `/yu/storage/${enc(bucket)}/objects`,
    { data: { paths } },
  );

export const createFolder = (bucket: string, name: string, prefix = '') =>
  http.post<{ ok: boolean; path: string }>(`/yu/storage/${enc(bucket)}/folder`, { name, prefix });

/** 检测哪些 key 已存在，并给出不重名建议 */
export const checkExists = (bucket: string, paths: string[]) =>
  http.post<ExistsResult>(`/yu/storage/${enc(bucket)}/exists`, { paths });

export const moveObjects = (bucket: string, items: MoveItem[], destBucket: string, copy = false) =>
  http.post<JobResponse<{ objects: number }>>(`/yu/storage/${enc(bucket)}/move`, {
    items,
    dest_bucket: destBucket,
    copy,
  });

export const renameObject = (bucket: string, path: string, newName: string) =>
  http.post<JobResponse<{ objects: number }>>(`/yu/storage/${enc(bucket)}/rename`, {
    path,
    new_name: newName,
  });

export const statObject = (bucket: string, path: string) =>
  http.get<ObjectStat>(`/yu/storage/${enc(bucket)}/stat`, { params: { path } });

export const previewText = (bucket: string, path: string) =>
  http.get<TextPreview>(`/yu/storage/${enc(bucket)}/text`, { params: { path } });

/** 校验打包范围，返回一次性下载地址 */
export const createZip = (bucket: string, paths: string[], prefix = '') =>
  http.post<ZipTicket>(`/yu/storage/${enc(bucket)}/zip`, { paths, prefix });

// ==================== 分享 ====================

export const createShare = (
  bucket: string,
  body: { paths: string[]; prefix?: string; ttl: number; password?: string },
) => http.post<ShareRecord>(`/yu/storage/${enc(bucket)}/shares`, body);

export const listShares = (mine: boolean) =>
  http.get<{ items: ShareRecord[]; ttl_options: number[] }>('/yu/storage/_shares', {
    params: { mine: mine ? '1' : undefined },
  });

export const revokeShare = (code: string) =>
  http.delete<{ ok: boolean }>(`/yu/storage/_shares/${enc(code)}`);

// ==================== 搜索 / 统计 / 任务 ====================

export const searchObjects = (q: string, bucket = '') =>
  http.get<{ results: SearchHit[]; truncated: boolean }>('/yu/storage/_search', {
    params: { q, bucket: bucket || undefined },
    timeout: 120000,
  });

/** refresh: 'all' 全部重算，bucket 名只重算该 bucket */
export const getStats = (refresh = '') =>
  http.get<StatsResult>('/yu/storage/_stats', { params: { refresh: refresh || undefined } });

export const getJob = (id: string) => http.get<JobResponse>(`/yu/storage/_jobs/${enc(id)}`);

// ==================== 回收站 ====================

export const listTrash = () =>
  http.get<{ items: TrashEntry[]; retention_days: number }>('/yu/storage/_trash');

/** mode: 原位置被占用时 rename 换名恢复 / overwrite 覆盖 */
export const restoreTrash = (id: string, mode: '' | 'rename' | 'overwrite' = '') =>
  http.post<JobResponse<{ objects: number; path: string }>>(
    `/yu/storage/_trash/${enc(id)}/restore`,
    { mode },
  );

export const purgeTrash = (id: string) =>
  http.delete<{ ok: boolean }>(`/yu/storage/_trash/${enc(id)}`);

export const emptyTrash = () => http.delete<{ ok: boolean; purged: number }>('/yu/storage/_trash');

// ==================== 操作记录 ====================

export const listAudit = (params: {
  bucket?: string;
  user?: string;
  action?: string;
  q?: string;
  limit?: number;
}) => http.get<{ items: AuditEntry[]; actions: string[] }>('/yu/storage/_audit', { params });
