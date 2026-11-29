import axios from 'axios'
import type {
  LoginRequest,
  AdminInfo,
  BucketInfo,
  ObjectInfo,
} from './types'

// console 的 prefix 参数要求 base64 编码（UTF-8 安全）
const b64 = (s: string) => btoa(String.fromCharCode(...new TextEncoder().encode(s)))

const consoleApi = axios.create({ baseURL: '/api/v1', withCredentials: true })

export const login = (data: LoginRequest) =>
  consoleApi.post('/login', data)

export const logout = () => consoleApi.post('/logout')

export const getSession = () => consoleApi.get('/session')

export const getAdminInfo = () =>
  consoleApi.get<AdminInfo>('/admin/info')

export const listBuckets = () =>
  consoleApi.get<{ buckets: BucketInfo[] }>('/buckets')

export const createBucket = (name: string) =>
  consoleApi.post('/buckets', { name })

export const deleteBucket = (name: string) =>
  consoleApi.delete(`/yu/buckets/${encodeURIComponent(name)}`)

export const listObjects = (bucket: string, prefix = '') =>
  consoleApi.get<{ objects: ObjectInfo[] }>(`/buckets/${encodeURIComponent(bucket)}/objects`, {
    params: prefix ? { prefix: b64(prefix) } : {},
  })

export const deleteObject = (bucket: string, prefix: string, recursive = false) =>
  consoleApi.delete(`/buckets/${encodeURIComponent(bucket)}/objects`, {
    params: { prefix: b64(prefix), recursive },
  })

export const uploadObject = (bucket: string, prefix: string, file: File) => {
  const form = new FormData()
  form.append(file.name, file)
  return consoleApi.post(`/buckets/${encodeURIComponent(bucket)}/objects/upload`, form, {
    params: { prefix: b64(prefix + file.name) },
  })
}

export const downloadObjectUrl = (bucket: string, path: string) =>
  `/api/v1/buckets/${encodeURIComponent(bucket)}/objects/download?prefix=${encodeURIComponent(b64(path))}`
