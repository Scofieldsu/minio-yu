/**
 * 前端本地 mock：模拟网络延迟后返回数据的深拷贝，页面拿到的永远是新对象。
 * 接真实后端时只改 src/api/ 下的实现（换成 defHttp 请求），页面代码不用动。
 */
export function mockResolve<T>(data: T | (() => T), delay = 260): Promise<T> {
  return new Promise((resolve) => {
    setTimeout(() => {
      const value = typeof data === 'function' ? (data as () => T)() : data;
      resolve(structuredClone(value));
    }, delay);
  });
}

export function mockReject(message: string, delay = 260): Promise<never> {
  return new Promise((_, reject) => {
    setTimeout(() => reject(new Error(message)), delay);
  });
}

/** 读写 localStorage 的小工具：演示数据「保存」后刷新仍在 */
export function loadStored<T>(key: string, fallback: () => T): T {
  try {
    const raw = localStorage.getItem(key);
    if (raw) return JSON.parse(raw) as T;
  } catch {
    // 记录损坏时回退默认值
  }
  return fallback();
}

export function saveStored<T>(key: string, value: T) {
  localStorage.setItem(key, JSON.stringify(value));
}
