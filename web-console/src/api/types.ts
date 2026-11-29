// Console API types
export interface LoginRequest {
  accessKey: string
  secretKey: string
}

export interface AdminInfo {
  servers: Array<{ endpoint: string; state: string }>
  buckets?: number
  objects?: number
  usage?: number
}

export interface BucketInfo {
  name: string
  creationDate: string
  size?: number
  objects?: number
}

export interface ObjectInfo {
  name: string
  size: number
  lastModified: string
  isDir?: boolean
}

// Yu API types
export interface UserInfo {
  accessKey: string
  status: 'enabled' | 'disabled'
  policyName?: string
  memberOf?: string[]
}

export interface GroupInfo {
  name: string
  members: string[]
  policy: string
  status: string
  memberCount: number
}

export interface PolicyInfo {
  name: string
  policy: IAMPolicy | string  // 列表时是 RawMessage，详情时是解析后对象
}

export interface IAMPolicy {
  Version: '2012-10-17'
  Statement: IAMStatement[]
}

export interface IAMStatement {
  Effect: 'Allow' | 'Deny'
  Action: string[]
  Resource: string[]
  Condition?: Record<string, any>
}

export interface PolicyEntitiesResult {
  UserPolicyMappings?: Array<{ User: string; Policies: string[] }>
  GroupPolicyMappings?: Array<{ Group: string; Policies: string[] }>
}

export interface AccessKeyInfo {
  accessKey: string
  accountStatus: string  // "on"/"off"
  parentUser: string
  name?: string
  description?: string
  expiration?: string
  impliedPolicy?: boolean
}

export interface CreateAccessKeyRequest {
  targetUser?: string
  name?: string
  description?: string
  expiration?: string
  policy?: string | object
}

export interface CreateAccessKeyResponse {
  accessKey: string
  secretKey: string
  expiration?: string
  sessionToken?: string
}

export interface ServiceAccountsResponse {
  accounts: AccessKeyInfo[]
}

export interface ConfigSubsys {
  subSys: string
  help: ConfigHelp
  targets: ConfigTarget[]
}

export interface ConfigHelp {
  subSys: string
  description: string
  multipleTargets: boolean
  keysHelp: ConfigKeyHelp[]
}

export interface ConfigKeyHelp {
  key: string
  description: string
  optional: boolean
  type: string
  multipleTargets: boolean
}

export interface ConfigTarget {
  subSystem: string
  target?: string
  kv: Array<{ key: string; value: string }>
}

export interface CapacityInfo {
  total: number
  used: number
  available: number
  drives: number
  drivesOnline: number
}

// Common
export interface ApiError {
  code: string
  message: string
}
