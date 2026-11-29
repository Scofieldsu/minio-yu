export enum PageEnum {
  // basic login path
  BASE_LOGIN = '/login',
  // basic home path
  BASE_HOME = '/dashboard',
  // error page path
  ERROR_PAGE = '/exception',
  // error log page path
  ERROR_LOG_PAGE = '/error-log/list',
  // 首次运行的初始化向导
  SETUP = '/setup',
  // 服务管理（minio 未运行、仅持有启动器会话时的首页）
  SERVICE = '/system/service',
}
export const PageWrapperFixedHeightKey = 'PageWrapperFixedHeight';
