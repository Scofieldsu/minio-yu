import { message } from 'ant-design-vue';
import {
  AndroidOutlined,
  CodeOutlined,
  ContainerOutlined,
  DatabaseOutlined,
  FileExcelOutlined,
  FileImageOutlined,
  FileOutlined,
  FilePdfOutlined,
  FileTextOutlined,
  FileWordOutlined,
  FileZipOutlined,
  PlaySquareOutlined,
  WindowsOutlined,
} from '@ant-design/icons-vue';
import * as storageApi from '@/api/storage';
import type { JobInfo } from '@/api/storage';
import { httpStatus } from '@/api/http';
import { useI18n } from '@/hooks/web/useI18n';
import { useLocaleStoreWithOut } from '@/store/modules/locale';

/** 409 冲突时后端带回的冲突列表 */
export const conflictsOf = (err: any): string[] | null =>
  httpStatus(err) === 409 && Array.isArray(err.response.data?.conflicts)
    ? err.response.data.conflicts
    : null;

export const BUCKET_NAME_RE = /^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$/;
export const TRASH_BUCKET = 'yu-trash';
export const INVALID_NAME_RE = /[/\\]/;
export const FOLDER_COLOR = 'var(--hue-orange)';

// ==================== 路径 ====================

export function baseName(key: string): string {
  const parts = key.replace(/\/$/, '').split('/');
  return parts[parts.length - 1] || '';
}

export function parentPrefix(key: string): string {
  const trimmed = key.replace(/\/$/, '');
  const i = trimmed.lastIndexOf('/');
  return i >= 0 ? trimmed.slice(0, i + 1) : '';
}

// ==================== 格式化 ====================

/** 分享标题取第一个条目的名字，多个条目时补上总数 */
export function shareTitle(rec: { title: string; count?: number; items?: string[] }): string {
  const n = rec.count ?? rec.items?.length ?? 1;
  return n > 1 ? useI18n().t('yu.share.titleMore', { title: rec.title, n, rest: n - 1 }) : rec.title;
}

/** 当前界面语言对应的 Intl locale */
export const intlLocale = () => (useLocaleStoreWithOut().getLocale === 'en' ? 'en' : 'zh-CN');

export function formatSize(bytes?: number | null): string {
  if (!bytes) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
  return `${(bytes / Math.pow(1024, i)).toFixed(i ? 2 : 0)} ${units[i]}`;
}

export function formatDate(s?: string | null): string {
  return s ? new Date(s).toLocaleString(intlLocale(), { hour12: false }) : '-';
}

export const formatCount = (n?: number | null) => (n ?? 0).toLocaleString(intlLocale());

// ==================== Bucket 外观 ====================

export const getBucketIcon = (_name: string) => DatabaseOutlined;
export const getBucketColor = (_name: string) => 'var(--accent)';

// ==================== 文件类型 ====================

const FILE_TYPE_MAP: Record<string, { icon: any; color: string }> = {
  exe: { icon: WindowsOutlined, color: 'var(--hue-blue)' },
  msi: { icon: ContainerOutlined, color: 'var(--hue-blue)' },
  msix: { icon: ContainerOutlined, color: 'var(--hue-blue)' },
  msixbundle: { icon: ContainerOutlined, color: 'var(--hue-blue)' },
  bat: { icon: CodeOutlined, color: 'var(--hue-cyan)' },
  cmd: { icon: CodeOutlined, color: 'var(--hue-cyan)' },
  ps1: { icon: CodeOutlined, color: 'var(--hue-cyan)' },
  sh: { icon: CodeOutlined, color: 'var(--hue-cyan)' },
  py: { icon: CodeOutlined, color: 'var(--hue-cyan)' },
  js: { icon: CodeOutlined, color: 'var(--hue-cyan)' },
  ts: { icon: CodeOutlined, color: 'var(--hue-cyan)' },
  apk: { icon: AndroidOutlined, color: 'var(--hue-green)' },
  zip: { icon: FileZipOutlined, color: 'var(--hue-orange)' },
  '7z': { icon: FileZipOutlined, color: 'var(--hue-orange)' },
  rar: { icon: FileZipOutlined, color: 'var(--hue-orange)' },
  gz: { icon: FileZipOutlined, color: 'var(--hue-orange)' },
  tar: { icon: FileZipOutlined, color: 'var(--hue-orange)' },
  pdf: { icon: FilePdfOutlined, color: 'var(--hue-indigo)' },
  doc: { icon: FileWordOutlined, color: 'var(--hue-blue)' },
  docx: { icon: FileWordOutlined, color: 'var(--hue-blue)' },
  xls: { icon: FileExcelOutlined, color: 'var(--hue-green)' },
  xlsx: { icon: FileExcelOutlined, color: 'var(--hue-green)' },
  csv: { icon: FileExcelOutlined, color: 'var(--hue-green)' },
  png: { icon: FileImageOutlined, color: 'var(--hue-violet)' },
  jpg: { icon: FileImageOutlined, color: 'var(--hue-violet)' },
  jpeg: { icon: FileImageOutlined, color: 'var(--hue-violet)' },
  gif: { icon: FileImageOutlined, color: 'var(--hue-violet)' },
  svg: { icon: FileImageOutlined, color: 'var(--hue-violet)' },
  webp: { icon: FileImageOutlined, color: 'var(--hue-violet)' },
  bmp: { icon: FileImageOutlined, color: 'var(--hue-violet)' },
  mp4: { icon: PlaySquareOutlined, color: 'var(--hue-violet)' },
  webm: { icon: PlaySquareOutlined, color: 'var(--hue-violet)' },
  mov: { icon: PlaySquareOutlined, color: 'var(--hue-violet)' },
  txt: { icon: FileTextOutlined, color: 'var(--text-secondary)' },
  md: { icon: FileTextOutlined, color: 'var(--text-secondary)' },
  log: { icon: FileTextOutlined, color: 'var(--text-secondary)' },
  json: { icon: FileTextOutlined, color: 'var(--text-secondary)' },
  xml: { icon: FileTextOutlined, color: 'var(--text-secondary)' },
};

export const fileExt = (name: string) =>
  name.includes('.') ? name.split('.').pop()!.toLowerCase() : '';
export const getFileIcon = (name: string) => FILE_TYPE_MAP[fileExt(name)]?.icon || FileOutlined;
export const getFileIconColor = (name: string) =>
  FILE_TYPE_MAP[fileExt(name)]?.color || 'var(--text-secondary)';

export type PreviewKind = 'image' | 'video' | 'audio' | 'pdf' | 'text';

const PREVIEW_EXTS: Record<PreviewKind, string[]> = {
  image: ['png', 'jpg', 'jpeg', 'gif', 'webp', 'bmp', 'svg', 'ico'],
  video: ['mp4', 'webm', 'mov', 'ogv'],
  audio: ['mp3', 'wav', 'ogg', 'm4a', 'aac', 'flac'],
  pdf: ['pdf'],
  text: [
    'txt',
    'log',
    'md',
    'json',
    'xml',
    'yaml',
    'yml',
    'csv',
    'ini',
    'cfg',
    'conf',
    'toml',
    'properties',
    'py',
    'js',
    'ts',
    'vue',
    'html',
    'htm',
    'css',
    'less',
    'sh',
    'bat',
    'cmd',
    'ps1',
    'sql',
    'java',
    'go',
    'har',
  ],
};

export function previewKind(name: string): PreviewKind | null {
  const ext = fileExt(name);
  if (!ext) return 'text';
  return (
    (Object.keys(PREVIEW_EXTS) as PreviewKind[]).find((k) => PREVIEW_EXTS[k].includes(ext)) || null
  );
}

// ==================== 浏览器动作 ====================

/** 链接带 Content-Disposition: attachment，用 <a> 触发下载不会离开页面 */
export function triggerDownload(url: string) {
  const a = document.createElement('a');
  a.href = url;
  a.rel = 'noopener';
  document.body.appendChild(a);
  a.click();
  a.remove();
}

// ==================== 后台任务 ====================

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** 轮询任务直到结束，出错时抛出后端给的错误信息 */
export async function waitJob<T>(
  job: JobInfo<T>,
  onProgress?: (job: JobInfo<T>) => void,
): Promise<T> {
  let cur = job;
  while (cur.status === 'running') {
    onProgress?.(cur);
    await sleep(800);
    cur = (await storageApi.getJob(cur.id)).data.job;
  }
  if (cur.status === 'error') throw new Error(cur.error || useI18n().t('yu.storage.opFailed'));
  return cur.result as T;
}

/** 发起返回 job 的请求，没在后端等待时间内完成就用全局提示显示进度 */
export async function runJob<T>(
  request: Promise<{ data: { job: JobInfo<T> } }>,
  label: string,
): Promise<T> {
  const { data } = await request;
  if (data.job.status !== 'running') return waitJob(data.job);
  const key = `storage-job-${data.job.id}`;
  const show = (j: JobInfo<T>) =>
    message.loading({
      content: j.total ? `${label} ${j.done}/${j.total}` : `${label}…`,
      key,
      duration: 0,
    });
  try {
    return await waitJob(data.job, show);
  } finally {
    message.destroy(key);
  }
}
