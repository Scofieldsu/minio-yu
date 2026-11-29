/**
 * 读取当前主题的设计令牌（design/themes/*.less 定义在 html 上）。
 * 只给 ECharts 这类必须拿到实际颜色值的地方用；样式里直接写 var(--xxx)。
 * 切换主题后令牌会变，图表要在主题变化时重新取色（watch useRootSetting().getAppTheme）。
 */
export function cssVar(name: string): string {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim();
}

/** 图表常用色：色相、坐标轴文字、分隔线。xxxRgb 为 "r, g, b"，配合 rgba(${c.xxxRgb}, a) 使用 */
export function chartPalette() {
  return {
    accent: cssVar('--accent'),
    accentRgb: cssVar('--accent-rgb'),
    indigo: cssVar('--hue-indigo'),
    blue: cssVar('--hue-blue'),
    orange: cssVar('--hue-orange'),
    red: cssVar('--hue-red'),
    green: cssVar('--hue-green'),
    axis: cssVar('--text-muted'),
    split: cssVar('--border-light'),
  };
}
