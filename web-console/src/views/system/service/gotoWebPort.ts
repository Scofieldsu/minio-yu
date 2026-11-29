// 重启后 Web 入口换了端口时，跳到新端口上的同一页面（Cookie 不区分端口，登录状态保留）
export function gotoWebPort(port: number) {
  if (import.meta.env.DEV || !port) return;
  const current = Number(location.port || (location.protocol === 'https:' ? 443 : 80));
  if (port === current) return;
  const url = new URL(location.href);
  url.port = String(port);
  setTimeout(() => location.assign(url.toString()), 1500);
}
