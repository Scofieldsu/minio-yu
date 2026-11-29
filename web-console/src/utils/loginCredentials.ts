/**
 * 登录用户名记忆：登录成功后只把用户名写入 localStorage，登录页据此预填；密码不落盘。
 * 旧版本曾把密码一起存在同一个 key 下，读取时顺手改写成只含用户名的记录。
 */
const LAST_CREDENTIALS_KEY = 'APP_LAST_LOGIN_CREDENTIALS';

export function loadLastAccount(): string {
  try {
    const raw = localStorage.getItem(LAST_CREDENTIALS_KEY);
    if (!raw) return '';
    const data = JSON.parse(raw);
    const account = typeof data?.account === 'string' ? data.account : '';
    if (data && 'password' in data) saveLastAccount(account);
    return account;
  } catch {
    return '';
  }
}

export function saveLastAccount(account: string) {
  try {
    localStorage.setItem(LAST_CREDENTIALS_KEY, JSON.stringify({ account }));
  } catch {
    // 存储不可用（隐私模式等）时忽略
  }
}
