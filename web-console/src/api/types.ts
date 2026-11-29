// console 自带接口
export interface LoginRequest {
  accessKey: string;
  secretKey: string;
}

export interface AdminInfo {
  servers?: Array<{ endpoint: string; state: string }>;
  buckets?: number;
  objects?: number;
  usage?: number;
}

// Yu 扩展接口
export interface WhoamiBucket {
  name: string;
  size: number;
  objects: number;
  read: boolean;
  write: boolean;
}

export interface Whoami {
  accessKey: string;
  isAdmin: boolean;
  isRoot: boolean;
  buckets: WhoamiBucket[];
}

export interface UserInfo {
  accessKey: string;
  status: 'enabled' | 'disabled';
  policyName?: string;
  memberOf?: string[];
}

export interface GroupInfo {
  name: string;
  members: string[];
  policy: string;
  status: string;
  memberCount: number;
}

export interface PolicyInfo {
  name: string;
  // 列表接口返回原始 JSON 字符串，详情接口返回解析后的对象
  policy: IAMPolicy | string;
}

export interface IAMPolicy {
  Version: '2012-10-17';
  Statement: IAMStatement[];
}

export interface IAMStatement {
  Effect: 'Allow' | 'Deny';
  Action: string[];
  Resource: string[];
  Condition?: Record<string, any>;
}

export interface PolicyEntitiesResult {
  UserPolicyMappings?: Array<{ User: string; Policies: string[] }>;
  GroupPolicyMappings?: Array<{ Group: string; Policies: string[] }>;
}

export interface AccessKeyInfo {
  accessKey: string;
  accountStatus: string; // on / off
  parentUser: string;
  name?: string;
  description?: string;
  expiration?: string;
  impliedPolicy?: boolean;
}

export interface CreateAccessKeyRequest {
  targetUser?: string;
  name?: string;
  description?: string;
  expiration?: string;
  policy?: string | object;
}

export interface CreateAccessKeyResponse {
  accessKey: string;
  secretKey: string;
  expiration?: string;
  sessionToken?: string;
}

export interface ConfigSubsys {
  subSys: string;
  help: ConfigHelp;
  targets: ConfigTarget[];
}

export interface ConfigHelp {
  subSys: string;
  description: string;
  multipleTargets: boolean;
  keysHelp: ConfigKeyHelp[];
}

export interface ConfigKeyHelp {
  key: string;
  description: string;
  optional: boolean;
  type: string;
  multipleTargets: boolean;
}

export interface ConfigKV {
  key: string;
  value: string;
  envOverride?: { name: string; value: string };
}

export interface ConfigTarget {
  subSystem: string;
  target?: string;
  kv: ConfigKV[];
}

export interface CapacityInfo {
  total: number;
  used: number;
  available: number;
  drives: number;
  drivesOnline: number;
}
