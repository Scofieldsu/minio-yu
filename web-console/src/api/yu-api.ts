import api from './interceptor'
import type {
  CapacityInfo,
  UserInfo,
  GroupInfo,
  PolicyInfo,
  PolicyEntitiesResult,
  AccessKeyInfo,
  CreateAccessKeyRequest,
  CreateAccessKeyResponse,
  ServiceAccountsResponse,
  ConfigKeyHelp,
  ConfigSubsys,
} from './types'

const enc = encodeURIComponent

// Users
export const listUsers = () => api.get<Record<string, Omit<UserInfo, 'accessKey'>>>('/yu/users')
export const getUserInfo = (accessKey: string) => api.get<UserInfo>(`/yu/users/${enc(accessKey)}`)
export const createUser = (accessKey: string, secretKey: string) =>
  api.post('/yu/users', { accessKey, secretKey })
export const setUserStatus = (accessKey: string, status: 'enabled' | 'disabled') =>
  api.put(`/yu/users/${enc(accessKey)}`, { status })
export const deleteUser = (accessKey: string) => api.delete(`/yu/users/${enc(accessKey)}`)

// Groups
export const listGroups = () => api.get<GroupInfo[]>('/yu/groups').then((r) => r.data)
export const getGroup = (name: string) =>
  api.get<GroupInfo>(`/yu/groups/${enc(name)}`).then((r) => r.data)
export const createGroup = (name: string, members: string[]) =>
  api.post('/yu/groups', { name, members })
export const updateGroupMembers = (name: string, members: string[], isRemove: boolean) =>
  api.put(`/yu/groups/${enc(name)}/members`, { members, isRemove })
export const setGroupStatus = (name: string, status: 'enabled' | 'disabled') =>
  api.put(`/yu/groups/${enc(name)}/status`, { status })
export const deleteGroup = (name: string) => api.delete(`/yu/groups/${enc(name)}`)

// Policies
export const listPolicies = () => api.get<PolicyInfo[]>('/yu/policies').then((r) => r.data)
export const getPolicy = (name: string) =>
  api.get<PolicyInfo>(`/yu/policies/${enc(name)}`).then((r) => r.data)
export const getPolicyEntities = (name: string) =>
  api.get<PolicyEntitiesResult>(`/yu/policies/${enc(name)}/entities`).then((r) => r.data)
export const savePolicy = (name: string, policy: unknown, isNew: boolean) =>
  isNew
    ? api.post('/yu/policies', { name, policy })
    : api.put(`/yu/policies/${enc(name)}`, { policy })
export const deletePolicy = (name: string) => api.delete(`/yu/policies/${enc(name)}`)

type PolicyTarget = { user?: string; group?: string }
export const attachPolicy = (policies: string[], target: PolicyTarget) =>
  api.post('/yu/policies/attach', { policies, ...target })
export const detachPolicy = (policies: string[], target: PolicyTarget) =>
  api.post('/yu/policies/detach', { policies, ...target })

// Access Keys (service accounts)
export const listAccessKeys = (user?: string) =>
  api
    .get<ServiceAccountsResponse>('/yu/access-keys', { params: user ? { user } : {} })
    .then((r) => r.data.accounts ?? [])
export const createAccessKey = (req: CreateAccessKeyRequest) =>
  api.post<CreateAccessKeyResponse>('/yu/access-keys', req).then((r) => r.data)
export const updateAccessKey = (
  accessKey: string,
  req: { newStatus?: 'on' | 'off'; newName?: string; newDescription?: string },
) => api.put(`/yu/access-keys/${enc(accessKey)}`, req)
export const deleteAccessKey = (accessKey: string) =>
  api.delete(`/yu/access-keys/${enc(accessKey)}`)
export type { AccessKeyInfo }

// Config
export const listConfigSubsystems = () =>
  api.get<ConfigKeyHelp[]>('/yu/config').then((r) => r.data)
export const getConfigSubsys = (subSys: string) =>
  api.get<ConfigSubsys>(`/yu/config/${enc(subSys)}`).then((r) => r.data)
export const setConfigSubsys = (subSys: string, kv: Record<string, string>, target?: string) =>
  api
    .put<{ restart: boolean }>(`/yu/config/${enc(subSys)}`, { kv, target })
    .then((r) => r.data)
export const resetConfigSubsys = (subSys: string, target?: string) =>
  api
    .delete<{ restart: boolean }>(`/yu/config/${enc(subSys)}`, { params: target ? { target } : {} })
    .then((r) => r.data)

// Capacity
export const getCapacity = () => api.get<CapacityInfo>('/yu/capacity')
