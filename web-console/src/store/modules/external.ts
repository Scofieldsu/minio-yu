import { defineStore } from 'pinia';
import { store } from '@/store';

export interface ExternalLinkItem {
  id: string;
  title: string;
  url: string;
  icon: string;
  enabled: boolean;
}

interface ExternalState {
  links: ExternalLinkItem[];
  loaded: boolean;
}

/** 演示版外链存在本浏览器，key 与「系统配置 → 外链管理」页共用 */
export const EXTERNAL_LINKS_STORAGE_KEY = 'starter_external_links';

export const SAMPLE_EXTERNAL_LINKS: ExternalLinkItem[] = [
  { id: '1', title: 'Vben 文档', url: 'https://doc.vvbin.cn', icon: 'ion:book-outline', enabled: true },
  { id: '2', title: 'Ant Design Vue', url: 'https://antdv.com', icon: 'ion:layers-outline', enabled: true },
  { id: '3', title: 'Iconify 图标', url: 'https://icon-sets.iconify.design', icon: 'ion:shapes-outline', enabled: true },
];

export function readStoredExternalLinks(): ExternalLinkItem[] {
  try {
    const raw = localStorage.getItem(EXTERNAL_LINKS_STORAGE_KEY);
    if (raw) return JSON.parse(raw) as ExternalLinkItem[];
  } catch (e) {
    console.warn('[external store] 外链配置解析失败，使用示例数据', e);
  }
  return SAMPLE_EXTERNAL_LINKS.map((item) => ({ ...item }));
}

// 相对地址补成同源绝对 URL，新窗口打开时不受当前 hash 路由影响
function absUrl(url: string): string {
  if (/^https?:\/\//i.test(url)) return url;
  return `${window.location.origin}${url.startsWith('/') ? '' : '/'}${url}`;
}

/** 外链直达（顶栏九宫格） */
export const useExternalStore = defineStore({
  id: 'app-external',
  state: (): ExternalState => ({
    links: [],
    loaded: false,
  }),
  getters: {
    getLinks(state): ExternalLinkItem[] {
      return state.links;
    },
  },
  actions: {
    loadLinks(force = false) {
      if (this.loaded && !force) return;
      this.links = readStoredExternalLinks()
        .filter((link) => link.enabled && link.title && link.url)
        .map((link) => ({ ...link, url: absUrl(link.url) }));
      this.loaded = true;
    },
  },
});

export function useExternalStoreWithOut() {
  return useExternalStore(store);
}
