import type { RouteLocationNormalizedLoaded } from 'vue-router';

/** 当前页面所属一级菜单的色相（meta.color），写成 --tab-hue* 变量给中心页标签用 */
export function moduleHueVars(route: RouteLocationNormalizedLoaded): Record<string, string> {
  const color = route.matched[0]?.meta?.color;
  const hue = color && /^[a-z]+$/.test(color) ? color : 'indigo';
  return {
    '--tab-hue': `var(--hue-${hue})`,
    '--tab-hue-text': `var(--hue-${hue}-text)`,
    '--tab-hue-rgb': `var(--hue-${hue}-rgb)`,
  };
}
