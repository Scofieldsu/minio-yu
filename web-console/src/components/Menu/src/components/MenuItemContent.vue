<template>
  <span
    :class="[`${prefixCls} flex items-center`, { 'menu-hued': getHueStyle }]"
    :style="getHueStyle"
  >
    <img v-if="getImg" :src="getImg" class="w-18px h-18px align-top mr-2" />
    <Icon v-if="getIcon" :icon="getIcon" :size="18" :class="`${prefixCls}-wrapper__icon mr-2`" />
    <span>{{ getI18nName }}</span>
  </span>
</template>
<script lang="ts" setup>
  import { computed } from 'vue';
  import Icon from '@/components/Icon/Icon.vue';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useDesign } from '@/hooks/web/useDesign';
  import { contentProps } from '../props';

  defineOptions({ name: 'MenuItemContent' });

  const props = defineProps(contentProps);

  const { t } = useI18n();
  const { prefixCls } = useDesign('basic-menu-item-content');

  const getI18nName = computed(() => t(props.item?.meta?.title || props.item?.name));
  const getIcon = computed(() => (props.item?.img ? undefined : props.item?.icon));
  const getImg = computed(() => props.item?.img);
  // 一级分组配色：meta.color 是色相名（green 等）时取主题的 --hue-*，填了色值则原样使用。
  // 只暴露为 CSS 变量，文字 / 图标是否着色由各主题决定（design/themes/chrome.less）
  const getHueStyle = computed(() => {
    const color = props.item?.meta?.color as string | undefined;
    if (!color || !hasChildren()) return undefined;
    const isName = /^[a-z]+$/.test(color);
    return {
      '--menu-hue': isName ? `var(--hue-${color})` : color,
      '--menu-hue-text': isName ? `var(--hue-${color}-text)` : color,
    };
  });
  function hasChildren(): boolean {
    return !!props.item?.children && props.item.children.length > 0;
  }
</script>
