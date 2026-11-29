import type { ThemeConfig } from 'ant-design-vue/es/config-provider/context';
import { theme } from 'ant-design-vue';
import { AppThemeEnum } from '@/enums/appEnum';

/**
 * 各界面主题的 antd Design Token。颜色值与 design/themes/*.less 中的 CSS 变量一一对应，
 * 改色时两边一起改。尺寸 / 圆角 / 间距是 Linear 风格的紧凑基线，所有主题共用。
 */

type Tokens = NonNullable<ThemeConfig['token']>;
// antd-vue 4.2 的类型缺少部分组件 token（Table.headerBg、Select.optionHeight 等），运行时照样读取，这里放宽类型
type Components = Partial<
  Record<keyof NonNullable<ThemeConfig['components']>, Record<string, string | number>>
>;

const baseToken: Tokens = {
  // ── 字体系统（紧凑） ──
  fontSize: 13,
  fontSizeHeading1: 24,
  fontSizeHeading2: 20,
  fontSizeHeading3: 16,
  fontSizeHeading4: 14,
  fontSizeHeading5: 13,

  // ── 控件尺寸（更紧凑） ──
  controlHeight: 32,
  controlHeightLG: 38,
  controlHeightSM: 26,
  controlHeightXS: 22,

  // ── 圆角系统（Linear 小圆角） ──
  borderRadius: 4,
  borderRadiusLG: 6,
  borderRadiusSM: 2,
  borderRadiusXS: 2,

  // ── 边框（细边框） ──
  lineWidth: 1,
  lineType: 'solid',

  // ── 间距系统（紧凑） ──
  padding: 12,
  paddingLG: 16,
  paddingSM: 8,
  paddingXS: 4,
  paddingXXS: 2,
  margin: 12,
  marginLG: 16,
  marginSM: 8,
  marginXS: 4,
  marginXXS: 2,
};

const baseComponents: Components = {
  Table: {
    cellPaddingBlock: 8,
    cellPaddingInline: 12,
  },
  Form: {
    labelFontSize: 13,
    verticalLabelPadding: '0 0 4px',
  },
  Button: {
    primaryShadow: 'none',
    fontWeight: 500,
  },
  Input: {
    paddingBlock: 6,
    paddingInline: 10,
  },
  Card: {
    boxShadow: 'none',
    headerBg: 'transparent',
    headerFontSize: 14,
    headerFontSizeSM: 13,
    paddingLG: 16,
    padding: 12,
  },
  Menu: {
    itemHeight: 34,
    itemMarginInline: 0,
    itemBorderRadius: 0,
    iconSize: 16,
  },
  Select: {
    optionHeight: 32,
    optionPadding: '6px 12px',
  },
  Modal: {
    borderRadiusLG: 6,
    paddingLG: 16,
  },
};

function merge(token: Tokens, components: Components): Pick<ThemeConfig, 'token' | 'components'> {
  const merged: Components = { ...baseComponents };
  for (const key of Object.keys(components) as (keyof Components)[]) {
    merged[key] = { ...baseComponents[key], ...components[key] };
  }
  return {
    token: { ...baseToken, ...token },
    components: merged as ThemeConfig['components'],
  };
}

// 晴空：白底 + Linear 靛蓝 + Radix 语义色（即原亮色主题）
const sky: ThemeConfig = merge(
  {
    colorPrimary: '#6366f1',
    colorSuccess: '#30a46c',
    colorWarning: '#f76b15',
    colorError: '#e5484d',
    colorInfo: '#0090ff',
    controlItemBgActive: 'rgba(99, 102, 241, 0.08)',
    controlItemBgActiveHover: 'rgba(99, 102, 241, 0.12)',
    boxShadow: '0 1px 2px 0 rgba(0, 0, 0, 0.03)',
    boxShadowSecondary: '0 2px 4px 0 rgba(0, 0, 0, 0.06)',
  },
  {
    Table: {
      headerBg: '#fafafa',
      headerColor: '#1c2024',
      rowHoverBg: 'rgba(0, 0, 0, 0.02)',
      borderColor: '#e5e5e5',
    },
    Form: { labelColor: '#60646c' },
    Button: { defaultBorderColor: '#d4d4d8', defaultColor: '#3f3f46' },
    Modal: { headerBg: '#fafafa', contentBg: '#ffffff' },
    Tag: { defaultBg: '#f4f4f5', defaultColor: '#3f3f46' },
  },
);

// 曜石：冷调中性深灰分层（页面 < 卡片 < 浮层），边框代替阴影区分层级，强调色提亮一档保证对比度
const obsidian: ThemeConfig = {
  algorithm: theme.darkAlgorithm,
  ...merge(
    {
      colorPrimary: '#7c80f7',
      colorSuccess: '#3dbb80',
      colorWarning: '#f98a42',
      colorError: '#f2555a',
      colorInfo: '#3b9eff',
      colorLink: '#9ea1fa',
      colorBgBase: '#0c0d10',
      colorBgLayout: '#0c0d10',
      colorBgContainer: '#16171b',
      colorBgElevated: '#1c1d22',
      colorBgSpotlight: '#2a2c33',
      colorBorder: '#33363d',
      colorBorderSecondary: '#2a2c32',
      colorSplit: '#212227',
      colorText: '#e7e8eb',
      colorTextSecondary: '#a3a7b0',
      colorTextTertiary: '#6e737d',
      colorTextQuaternary: '#474b53',
      colorTextPlaceholder: '#6e737d',
      colorFillAlter: '#1c1d22',
      controlItemBgHover: 'rgba(255, 255, 255, 0.04)',
      controlItemBgActive: 'rgba(124, 128, 247, 0.16)',
      controlItemBgActiveHover: 'rgba(124, 128, 247, 0.22)',
      boxShadow: '0 1px 2px 0 rgba(0, 0, 0, 0.4)',
      boxShadowSecondary: '0 8px 24px rgba(0, 0, 0, 0.5), 0 0 0 1px rgba(255, 255, 255, 0.05)',
    },
    {
      Table: {
        headerBg: '#1c1d22',
        headerColor: '#e7e8eb',
        rowHoverBg: 'rgba(255, 255, 255, 0.03)',
        borderColor: '#2a2c32',
      },
      Form: { labelColor: '#a3a7b0' },
      Button: { defaultBorderColor: '#33363d', defaultColor: '#e7e8eb', defaultBg: 'transparent' },
      Modal: { headerBg: '#1c1d22', contentBg: '#1c1d22', footerBg: '#1c1d22' },
      Tag: { defaultBg: '#222329', defaultColor: '#c9ccd2' },
    },
  ),
};

// 水墨：宣纸为底、墨分五色。主色即浓墨，语义色取国画矿物颜料（石绿 / 赭石 / 朱砂 / 花青），去饱和后只在需要提醒时出现
const ink: ThemeConfig = merge(
  {
    colorPrimary: '#2f2b26',
    colorSuccess: '#4f7a5c',
    colorWarning: '#a8722f',
    colorError: '#b23a2a',
    colorInfo: '#45627d',
    colorLink: '#45627d',
    colorLinkHover: '#2f2b26',
    colorBgLayout: '#f1ece1',
    colorBgContainer: '#faf8f2',
    colorBgElevated: '#fcfaf5',
    colorBgSpotlight: '#2f2b26',
    colorBorder: '#cfc6b4',
    colorBorderSecondary: '#ddd5c6',
    colorSplit: '#e9e3d7',
    colorText: '#24211d',
    colorTextSecondary: '#5a544b',
    colorTextTertiary: '#8f877a',
    colorTextQuaternary: '#bdb5a6',
    colorTextPlaceholder: '#a39b8d',
    colorFillAlter: '#f4efe5',
    controlItemBgHover: 'rgba(60, 45, 25, 0.04)',
    controlItemBgActive: 'rgba(47, 43, 38, 0.07)',
    controlItemBgActiveHover: 'rgba(47, 43, 38, 0.11)',
    controlOutline: 'rgba(47, 43, 38, 0.12)',
    borderRadius: 3,
    borderRadiusLG: 4,
    boxShadow: 'none',
    boxShadowSecondary: '0 6px 20px rgba(60, 45, 25, 0.12), 0 0 0 1px rgba(60, 45, 25, 0.06)',
  },
  {
    Table: {
      headerBg: '#f4efe5',
      headerColor: '#24211d',
      rowHoverBg: 'rgba(60, 45, 25, 0.035)',
      borderColor: '#ddd5c6',
    },
    Form: { labelColor: '#5a544b' },
    Button: { defaultBorderColor: '#cfc6b4', defaultColor: '#24211d', defaultBg: 'transparent' },
    Modal: { headerBg: '#f6f2e9', contentBg: '#faf8f2', footerBg: '#faf8f2' },
    Tag: { defaultBg: '#efe9dc', defaultColor: '#4a453d' },
  },
);

// 绯红：白卡片 + 冷灰页面，绯红只做品牌与选中；错误色是更亮的朱红，链接用钴蓝，避免和品牌色混淆
const crimson: ThemeConfig = merge(
  {
    colorPrimary: '#bb2838',
    colorSuccess: '#1a9e5f',
    colorWarning: '#e07b12',
    colorError: '#e8463a',
    colorInfo: '#2e6be6',
    colorLink: '#2f5aa8',
    colorLinkHover: '#bb2838',
    colorLinkActive: '#8f1b2a',
    colorBgLayout: '#f6f7fb',
    colorBgContainer: '#ffffff',
    colorBgElevated: '#ffffff',
    colorBorder: '#d5d9e0',
    colorBorderSecondary: '#e5e7ec',
    colorSplit: '#eef0f4',
    colorText: '#1f2633',
    colorTextSecondary: '#5e6573',
    colorTextTertiary: '#8f959e',
    colorTextQuaternary: '#c4c8cf',
    colorTextPlaceholder: '#a2a8b1',
    colorFillAlter: '#f9fafc',
    controlItemBgHover: 'rgba(31, 38, 51, 0.04)',
    controlItemBgActive: 'rgba(187, 40, 56, 0.07)',
    controlItemBgActiveHover: 'rgba(187, 40, 56, 0.11)',
    controlOutline: 'rgba(187, 40, 56, 0.12)',
    borderRadius: 4,
    borderRadiusLG: 6,
    boxShadow: 'none',
    boxShadowSecondary: '0 6px 20px rgba(31, 38, 51, 0.08), 0 0 0 1px rgba(31, 38, 51, 0.05)',
  },
  {
    Table: {
      headerBg: '#f9fafc',
      headerColor: '#5e6573',
      rowHoverBg: 'rgba(31, 38, 51, 0.025)',
      borderColor: '#eef0f4',
    },
    Form: { labelColor: '#5e6573' },
    Button: { defaultBorderColor: '#d5d9e0', defaultColor: '#1f2633' },
    Modal: { headerBg: '#ffffff', contentBg: '#ffffff' },
    Tag: { defaultBg: '#f2f3f6', defaultColor: '#4a5160' },
    Tabs: { itemColor: '#5e6573', itemSelectedColor: '#bb2838', inkBarColor: '#bb2838' },
  },
);

const THEME_CONFIG: Record<AppThemeEnum, ThemeConfig> = {
  [AppThemeEnum.SKY]: sky,
  [AppThemeEnum.OBSIDIAN]: obsidian,
  [AppThemeEnum.INK]: ink,
  [AppThemeEnum.CRIMSON]: crimson,
};

export function getAntdThemeConfig(appTheme: AppThemeEnum): ThemeConfig {
  return THEME_CONFIG[appTheme] || sky;
}
