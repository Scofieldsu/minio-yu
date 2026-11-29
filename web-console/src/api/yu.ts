import { http } from './http';
import type {
  AccessKeyInfo,
  CapacityInfo,
  ConfigKeyHelp,
  ConfigSubsys,
  CreateAccessKeyRequest,
  CreateAccessKeyResponse,
  GroupInfo,
  PolicyEntitiesResult,
  PolicyInfo,
  UserInfo,
  Whoami,
} from './types';

const enc = encodeURIComponent;

export const getWhoami = () => http.get<Whoami>('/yu/whoami').then((r) => r.data);

// 用户
export const listUsers = () =>
  http
    .get<Record<string, Omit<UserInfo, 'accessKey'>>>('/yu/users')
    .then((r) => Object.entries(r.data ?? {}).map(([accessKey, v]) => ({ ...v, accessKey }) as UserInfo));
export const createUser = (accessKey: string, secretKey: string) =>
  http.post('/yu/users', { accessKey, secretKey });
export const setUserStatus = (accessKey: string, status: 'enabled' | 'disabled') =>
  http.put(`/yu/users/${enc(accessKey)}`, { status });
export const deleteUser = (accessKey: string) => http.delete(`/yu/users/${enc(accessKey)}`);

// 组
export const listGroups = () => http.get<GroupInfo[]>('/yu/groups').then((r) => r.data ?? []);
export const getGroup = (name: string) =>
  http.get<GroupInfo>(`/yu/groups/${enc(name)}`).then((r) => r.data);
export const createGroup = (name: string, members: string[]) =>
  http.post('/yu/groups', { name, members });
export const updateGroupMembers = (name: string, members: string[], isRemove: boolean) =>
  http.put(`/yu/groups/${enc(name)}/members`, { members, isRemove });
export const setGroupStatus = (name: string, status: 'enabled' | 'disabled') =>
  http.put(`/yu/groups/${enc(name)}/status`, { status });
export const deleteGroup = (name: string) => http.delete(`/yu/groups/${enc(name)}`);

// 策略
export const listPolicies = () => http.get<PolicyInfo[]>('/yu/policies').then((r) => r.data ?? []);
export const getPolicy = (name: string) =>
  http.get<PolicyInfo>(`/yu/policies/${enc(name)}`).then((r) => r.data);
export const getPolicyEntities = (name: string) =>
  http.get<PolicyEntitiesResult>(`/yu/policies/${enc(name)}/entities`).then((r) => r.data);
export const savePolicy = (name: string, policy: unknown, isNew: boolean) =>
  isNew
    ? http.post('/yu/policies', { name, policy })
    : http.put(`/yu/policies/${enc(name)}`, { policy });
export const deletePolicy = (name: string) => http.delete(`/yu/policies/${enc(name)}`);

export type PolicyTarget = { user?: string; group?: string };
export const attachPolicy = (policies: string[], target: PolicyTarget) =>
  http.post('/yu/policies/attach', { policies, ...target });
export const detachPolicy = (policies: string[], target: PolicyTarget) =>
  http.post('/yu/policies/detach', { policies, ...target });

// 访问密钥（service account）
export const listAccessKeys = (user?: string) =>
  http
    .get<{ accounts?: AccessKeyInfo[] }>('/yu/access-keys', { params: user ? { user } : {} })
    .then((r) => r.data.accounts ?? []);
export const createAccessKey = (req: CreateAccessKeyRequest) =>
  http.post<CreateAccessKeyResponse>('/yu/access-keys', req).then((r) => r.data);
export const updateAccessKey = (
  accessKey: string,
  req: { newStatus?: 'on' | 'off'; newName?: string; newDescription?: string },
) => http.put(`/yu/access-keys/${enc(accessKey)}`, req);
export const deleteAccessKey = (accessKey: string) =>
  http.delete(`/yu/access-keys/${enc(accessKey)}`);

// MinIO 运行时配置
export const listConfigSubsystems = () =>
  http.get<ConfigKeyHelp[]>('/yu/config').then((r) => r.data ?? []);
export const getConfigSubsys = (subSys: string) =>
  http.get<ConfigSubsys>(`/yu/config/${enc(subSys)}`).then((r) => r.data);
export const setConfigSubsys = (subSys: string, kv: Record<string, string>, target?: string) =>
  http.put<{ restart: boolean }>(`/yu/config/${enc(subSys)}`, { kv, target }).then((r) => r.data);
export const resetConfigSubsys = (subSys: string, target?: string) =>
  http
    .delete<{ restart: boolean }>(`/yu/config/${enc(subSys)}`, {
      params: target ? { target } : {},
    })
    .then((r) => r.data);

export const getCapacity = () => http.get<CapacityInfo>('/yu/capacity').then((r) => r.data);
