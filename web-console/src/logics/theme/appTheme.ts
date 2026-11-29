import type { AppThemeEnum } from '@/enums/appEnum';
import { getAppThemeMeta } from '@/settings/themeSetting';
import { updateDarkTheme } from './dark';
import { updateHeaderBgColor, updateSidebarBgColor } from './updateBackground';

/**
 * 把界面主题落到 DOM：
 * - data-app-theme="sky|obsidian|ink|crimson"：design/themes/*.less 按它切换整套设计令牌
 * - data-theme="light|dark"：Vben 与第三方组件沿用的明暗标记
 * - 顶栏 / 侧边栏底色变量及其明暗（决定菜单用 light 还是 dark 配色）
 */
export function applyAppTheme(theme: AppThemeEnum) {
  const meta = getAppThemeMeta(theme);
  document.getElementById('htmlRoot')?.setAttribute('data-app-theme', meta.key);
  updateDarkTheme(meta.mode);
  updateHeaderBgColor();
  updateSidebarBgColor();
}
