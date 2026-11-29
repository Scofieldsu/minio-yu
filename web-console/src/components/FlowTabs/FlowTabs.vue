<template>
  <div class="flow-page" :style="hueVars">
    <a-tabs class="flow-tabs" :activeKey="tab" destroy-inactive-tab-pane @change="onTabChange">
      <a-tab-pane v-for="item in tabs" :key="item.key">
        <template #tab>
          <span class="menu-chip">
            <component :is="item.icon" />{{ item.title }}
            <a-tooltip v-if="dots?.[item.key]" :title="dots[item.key]!.title">
              <span class="tab-dot" :class="dots[item.key]!.level"></span>
            </a-tooltip>
          </span>
        </template>
        <component :is="item.view" />
      </a-tab-pane>
    </a-tabs>
  </div>
</template>

<script lang="ts" setup>
  import type { Component } from 'vue';
  import { computed } from 'vue';
  import { useRoute, useRouter } from 'vue-router';
  import { moduleHueVars } from './moduleHue';

  export interface FlowTab {
    key: string;
    title: string;
    icon: Component;
    view: Component;
  }

  /** 标签右上角状态点：warn 表示有故障 / 任务在生效，bad 表示异常 */
  export interface TabDot {
    level: 'ok' | 'warn' | 'bad';
    title: string;
  }

  const props = defineProps<{ tabs: FlowTab[]; dots?: Partial<Record<string, TabDot>> }>();

  const route = useRoute();
  const router = useRouter();

  const hueVars = computed(() => moduleHueVars(route));

  // 每个标签是一条带 meta.hub / meta.tab 的路由（router/routes/modules/example.ts）；
  // 找不到对应路由时退回 ?tab= 参数
  function tabRoutePath(key: string) {
    const hub = route.meta.hub;
    if (!hub) return undefined;
    return router.getRoutes().find((r) => r.meta.hub === hub && r.meta.tab === key)?.path;
  }

  const tab = computed(() => {
    const current = route.meta.tab || String(route.query.tab || '');
    return props.tabs.some((item) => item.key === current) ? current : props.tabs[0]?.key || '';
  });

  function onTabChange(key: string | number) {
    const next = String(key);
    if (next === tab.value) return;
    const { tab: _tab, ...query } = route.query;
    const path = tabRoutePath(next);
    router.push(path ? { path, query } : { path: route.path, query: { ...query, tab: next } });
  }
</script>

<style lang="less" scoped>
  @import './module-tabs.less';

  .flow-page {
    padding: 16px;

    // 标签内容复用独立页面时，去掉页面自带的外边距，避免双重留白
    :deep(.page) {
      padding: 0;
    }
  }

  .flow-tabs :deep(.ant-tabs-nav-list) {
    gap: 8px;
  }

  .tab-dot {
    display: inline-block;
    width: 7px;
    height: 7px;
    margin-left: 6px;
    border-radius: 50%;
    vertical-align: 1px;

    &.ok {
      background: var(--hue-green);
    }

    &.warn {
      background: var(--hue-orange);
      box-shadow: 0 0 0 3px rgba(var(--hue-orange-rgb), 0.18);
    }

    &.bad {
      background: var(--hue-red);
      box-shadow: 0 0 0 3px rgba(var(--hue-red-rgb), 0.18);
    }
  }
</style>
