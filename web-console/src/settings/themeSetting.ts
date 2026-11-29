import { AppThemeEnum, ThemeEnum } from '@/enums/appEnum';

export interface AppThemeMeta {
  key: AppThemeEnum;
  name: string;
  en: string;
  desc: string;
  descEn: string;
  mode: ThemeEnum;
  headerBg: string;
  siderBg: string;
  // 选择器里的缩略预览：顶栏 / 页面底 / 卡片 / 强调色 / 文字
  preview: {
    header: string;
    page: string;
    card: string;
    accent: string;
    text: string;
  };
}

// 颜色值需与 design/themes/*.less 中同名主题保持一致
export const APP_THEME_LIST: AppThemeMeta[] = [
  {
    key: AppThemeEnum.SKY,
    name: '晴空',
    en: 'Sky',
    desc: '白底靛蓝，分区多彩，信息一眼可辨',
    descEn: 'White and indigo, colorful sections, easy to scan',
    mode: ThemeEnum.LIGHT,
    headerBg: '#ffffff',
    siderBg: '#f1f5f9',
    preview: {
      header: '#ffffff',
      page: '#fafafa',
      card: '#ffffff',
      accent: '#6366f1',
      text: '#1c2024',
    },
  },
  {
    key: AppThemeEnum.OBSIDIAN,
    name: '曜石',
    en: 'Obsidian',
    desc: '深灰分层、低眩光，长时间盯屏不累眼',
    descEn: 'Layered dark grays with low glare for long sessions',
    mode: ThemeEnum.DARK,
    headerBg: '#121316',
    siderBg: '#121316',
    preview: {
      header: '#121316',
      page: '#0c0d10',
      card: '#16171b',
      accent: '#7c80f7',
      text: '#e7e8eb',
    },
  },
  {
    key: AppThemeEnum.INK,
    name: '水墨',
    en: 'Ink',
    desc: '宣纸为底，墨分五色，只留朱砂点睛',
    descEn: 'Rice paper and ink tones with a touch of cinnabar',
    mode: ThemeEnum.LIGHT,
    headerBg: '#f6f2e9',
    siderBg: '#efe9dc',
    preview: {
      header: '#f6f2e9',
      page: '#f1ece1',
      card: '#faf8f2',
      accent: '#b23a2a',
      text: '#24211d',
    },
  },
  {
    key: AppThemeEnum.CRIMSON,
    name: '绯红',
    en: 'Crimson',
    desc: '白底灰阶，绯红点睛，干净利落的控制台',
    descEn: 'White and grays with crimson accents, clean and crisp',
    mode: ThemeEnum.LIGHT,
    headerBg: '#ffffff',
    siderBg: '#f6f7fb',
    preview: {
      header: '#ffffff',
      page: '#f6f7fb',
      card: '#ffffff',
      accent: '#bb2838',
      text: '#1f2633',
    },
  },
];

export const DEFAULT_APP_THEME = AppThemeEnum.SKY;

// 旧版本存的是明暗模式（light / dark / mono），读到时换算成对应主题
const LEGACY_THEME_MAP: Record<string, AppThemeEnum> = {
  light: AppThemeEnum.SKY,
  dark: AppThemeEnum.OBSIDIAN,
  mono: AppThemeEnum.INK,
};

export function normalizeAppTheme(value?: string | null): AppThemeEnum {
  if (!value) return DEFAULT_APP_THEME;
  if (APP_THEME_LIST.some((item) => item.key === value)) return value as AppThemeEnum;
  return LEGACY_THEME_MAP[value] || DEFAULT_APP_THEME;
}

export function getAppThemeMeta(theme: AppThemeEnum | string): AppThemeMeta {
  const key = normalizeAppTheme(theme);
  return APP_THEME_LIST.find((item) => item.key === key)!;
}
