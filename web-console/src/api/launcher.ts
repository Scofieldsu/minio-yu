import axios, { AxiosError } from 'axios';
import type { LoginRequest } from './types';
import { withAuthRedirect } from './http';

// 启动器自己的接口（/api/launcher/*）：minio 未运行时也可用，会话为 yu_launcher cookie
export const launcherHttp = withAuthRedirect(
  axios.create({
    baseURL: '/api/launcher',
    withCredentials: true,
    timeout: 60_000,
  }),
);

export type LauncherMode = 'desktop' | 'foreground' | 'service';
export type MinioState = 'stopped' | 'starting' | 'running' | 'stopping' | 'failed';

export interface LauncherPing {
  app: string;
  initialized: boolean;
  version: string;
  mode: LauncherMode;
  switching: boolean;
  minio: MinioState;
}

export interface LauncherStatus {
  state: MinioState;
  pid: number;
  started_at?: string;
  uptime_sec: number;
  restarts: number;
  last_error: string;
  version: string;
  mode: LauncherMode;
  web_url: string;
  s3_url: string;
  lan_ip: string;
  autostart: boolean;
  service_installed: boolean;
  service_supported: boolean;
  switching: boolean;
  switch_error: string;
  home: string;
  user: string;
}

export interface SetupDefaults {
  user: string;
  volumes: string;
  volumes_resolved: string;
  web_port: number;
  s3_port: number;
  lan: boolean;
  autostart: boolean;
  home: string;
  home_writable: boolean;
  service_supported: boolean;
  lan_ip: string;
}

export interface SetupRequest {
  user: string;
  password: string;
  volumes: string;
  web_port: number;
  s3_port: number;
  lan: boolean;
  autostart: boolean;
}

export interface SetupResult {
  web_port: number;
  switching: boolean;
  switch_error: string;
}

export interface LauncherFields {
  web_port: number;
  s3_port: number;
  lan: boolean;
  volumes: string;
  auto_restart: boolean;
  open_browser: boolean;
  trash_retention_days: number;
  audit_retention_days: number;
  log_max_mb: number;
}

export interface LauncherConfigView {
  fields: LauncherFields;
  raw: string;
  home: string;
}

export interface SaveConfigResult {
  restart_required: boolean;
  changed: string[];
}

export interface AutostartResult {
  autostart: boolean;
  switching: boolean;
}

// 错误体 {error, code, field?}；field 是表单字段名（如 web_port）
export interface LauncherErrorBody {
  error: string;
  code: string;
  field?: string;
}

export function launcherError(err: unknown): LauncherErrorBody | undefined {
  return (err as AxiosError<LauncherErrorBody>)?.response?.data || undefined;
}

export const launcherPing = () =>
  launcherHttp.get<LauncherPing>('/ping', { timeout: 5_000 }).then((r) => r.data);

// 跨端口探测（初始化后 Web 入口可能换到别的端口）；连不上时返回 null
export async function pingOrigin(origin: string): Promise<LauncherPing | null> {
  try {
    const res = await fetch(`${origin}/api/launcher/ping`, { cache: 'no-store' });
    return res.ok ? ((await res.json()) as LauncherPing) : null;
  } catch {
    return null;
  }
}

export const getSetupDefaults = () =>
  launcherHttp.get<SetupDefaults>('/setup/defaults').then((r) => r.data);
export const postSetup = (req: SetupRequest) =>
  launcherHttp.post<SetupResult>('/setup', req, { timeout: 5 * 60_000 }).then((r) => r.data);

export const launcherLogin = (req: LoginRequest) => launcherHttp.post('/login', req);
export const launcherLogout = () => launcherHttp.post('/logout');

export const getLauncherStatus = () =>
  launcherHttp.get<LauncherStatus>('/status').then((r) => r.data);

// 不把 401 当作错误：普通用户没有启动器会话，用来判断是否有服务管理权限
export const probeLauncherStatus = () =>
  launcherHttp
    .get<LauncherStatus>('/status', { validateStatus: (s) => s === 200 || s === 401 || s === 404 })
    .then((r) => (r.status === 200 ? r.data : null));

type StatusReply = { status: LauncherStatus };
export const startMinio = () =>
  launcherHttp.post<StatusReply>('/start', {}).then((r) => r.data.status);
export const stopMinio = () =>
  launcherHttp.post<StatusReply>('/stop', {}).then((r) => r.data.status);
export const restartMinio = () =>
  launcherHttp.post<StatusReply & { web_port: number }>('/restart', {}).then((r) => r.data);

// 桌面实例开启自启会弹 UAC；用户拒绝时返回 409 elevation_cancelled
export const setAutostart = (enabled: boolean) =>
  launcherHttp
    .put<AutostartResult>('/autostart', { enabled }, { timeout: 5 * 60_000 })
    .then((r) => r.data);

export const quitLauncher = () => launcherHttp.post('/quit', {}).then(() => undefined);

export const getLauncherConfig = () =>
  launcherHttp.get<LauncherConfigView>('/config').then((r) => r.data);
export const previewLauncherConfig = (fields: LauncherFields) =>
  launcherHttp
    .put<{ raw: string }>('/config', { fields }, { params: { dry_run: 1 } })
    .then((r) => r.data.raw);
export const saveLauncherConfig = (fields: LauncherFields) =>
  launcherHttp.put<SaveConfigResult>('/config', { fields }).then((r) => r.data);

export const LAUNCHER_LOGS_URL = '/api/launcher/logs';
