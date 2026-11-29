import { addClass, hasClass, removeClass } from '@/utils/domUtils';

export type CustomColorType = {
  name: string;
  light: string;
  dark: string;
};

/**
 * 切换 html 根节点的明暗标记：data-theme="light|dark"，dark 时另加 class "dark"。
 * 视觉主题（晴空 / 曜石 / 水墨 / 绯红）由 applyAppTheme 写 data-app-theme。
 */
export async function updateDarkTheme(mode: string | null = 'light') {
  const htmlRoot = document.getElementById('htmlRoot');
  if (!htmlRoot) {
    return;
  }
  const isDark = mode === 'dark';
  htmlRoot.setAttribute('data-theme', isDark ? 'dark' : 'light');
  if (isDark && !hasClass(htmlRoot, 'dark')) addClass(htmlRoot, 'dark');
  if (!isDark && hasClass(htmlRoot, 'dark')) removeClass(htmlRoot, 'dark');
}
