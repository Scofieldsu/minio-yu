export enum RoleEnum {
  // 生效策略具备用户管理权限（consoleAdmin 级别）
  ADMIN = 'admin',
  USER = 'user',
  // 启动时配置的根账号
  ROOT = 'root',
  // 持有启动器会话（以管理员账号登录 minio-yu 启动器），可管理服务与 config.env
  LAUNCHER = 'launcher',
}
