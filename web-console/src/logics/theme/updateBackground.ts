import { colorIsDark, lighten, darken } from '@/utils/color';
import { useAppStore } from '@/store/modules/app';
import { AppThemeEnum, ThemeEnum } from '@/enums/appEnum';
import { getAppThemeMeta } from '@/settings/themeSetting';
import { setCssVar } from './util';

const HEADER_BG_COLOR_VAR = '--header-bg-color';
const HEADER_BG_HOVER_COLOR_VAR = '--header-bg-hover-color';
const HEADER_MENU_ACTIVE_BG_COLOR_VAR = '--header-active-menu-bg-color';

const SIDER_DARK_BG_COLOR = '--sider-dark-bg-color';
const SIDER_DARK_DARKEN_BG_COLOR = '--sider-dark-darken-bg-color';
const SIDER_LIGHTEN_BG_COLOR = '--sider-dark-lighten-bg-color';

/**
 * Change the background color of the top header
 * 不传颜色时取当前主题的顶栏色；晴空主题沿用项目设置里的 headerSetting.bgColor
 */
export function updateHeaderBgColor(color?: string) {
  const appStore = useAppStore();
  const theme = appStore.getAppTheme;
  const meta = getAppThemeMeta(theme);
  if (!color) {
    color =
      theme === AppThemeEnum.SKY
        ? appStore.getHeaderSetting?.bgColor || meta.headerBg
        : meta.headerBg;
  }

  // bg color
  setCssVar(HEADER_BG_COLOR_VAR, color);

  // hover color
  const hoverColor = colorIsDark(color) ? lighten(color, 6) : darken(color, 4);
  setCssVar(HEADER_BG_HOVER_COLOR_VAR, hoverColor);
  setCssVar(HEADER_MENU_ACTIVE_BG_COLOR_VAR, hoverColor);

  // Determine the depth of the color value and automatically switch the theme
  const isDark = colorIsDark(color) || meta.mode === ThemeEnum.DARK;

  appStore.setProjectConfig({
    headerSetting: {
      theme: isDark ? ThemeEnum.DARK : ThemeEnum.LIGHT,
    },
  });
}

/**
 * Change the background color of the left menu
 * @param color  bg color
 */
export function updateSidebarBgColor(color?: string) {
  const appStore = useAppStore();
  const theme = appStore.getAppTheme;
  const meta = getAppThemeMeta(theme);
  if (!color) {
    color =
      theme === AppThemeEnum.SKY ? appStore.getMenuSetting?.bgColor || meta.siderBg : meta.siderBg;
  }
  setCssVar(SIDER_DARK_BG_COLOR, color);
  setCssVar(SIDER_DARK_DARKEN_BG_COLOR, darken(color, 6));
  setCssVar(SIDER_LIGHTEN_BG_COLOR, lighten(color, 5));

  // 根据背景色深浅自动切换菜单主题（与 header 逻辑一致）
  const isLight = !colorIsDark(color) && meta.mode !== ThemeEnum.DARK;

  appStore.setProjectConfig({
    menuSetting: {
      theme: isLight ? ThemeEnum.LIGHT : ThemeEnum.DARK,
    },
  });
}
