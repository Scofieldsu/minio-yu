<template>
  <RouterView>
    <template #default="{ Component, route }">
      <transition
        v-if="getEnableTransition"
        :name="
          getTransitionName({
            route,
            enableTransition: getEnableTransition,
            def: getBasicTransition,
          })
        "
        mode="out-in"
        appear
      >
        <keep-alive v-if="openCache" :include="getCaches">
          <component :is="Component" :key="getViewKey(route)" />
        </keep-alive>
        <component v-else :is="Component" :key="getViewKey(route)" />
      </transition>
      <template v-else>
        <keep-alive v-if="openCache" :include="getCaches">
          <component :is="Component" :key="getViewKey(route)" />
        </keep-alive>
        <component v-else :is="Component" :key="getViewKey(route)" />
      </template>
    </template>
  </RouterView>
  <FrameLayout v-if="getCanEmbedIFramePage" />
</template>

<script lang="ts" setup>
  import type { RouteLocationNormalizedLoaded } from 'vue-router';
  import { computed, unref } from 'vue';

  import FrameLayout from '@/layouts/iframe/index.vue';

  import { useRootSetting } from '@/hooks/setting/useRootSetting';

  import { useTransitionSetting } from '@/hooks/setting/useTransitionSetting';
  import { useMultipleTabSetting } from '@/hooks/setting/useMultipleTabSetting';
  import { getTransitionName } from './transition';

  import { useMultipleTabStore } from '@/store/modules/multipleTab';

  defineOptions({ name: 'PageLayout' });

  const { getShowMultipleTab } = useMultipleTabSetting();
  const tabStore = useMultipleTabStore();

  const { getOpenKeepAlive, getCanEmbedIFramePage } = useRootSetting();

  const { getBasicTransition, getEnableTransition } = useTransitionSetting();

  const openCache = computed(() => unref(getOpenKeepAlive) && unref(getShowMultipleTab));

  const getCaches = computed((): string[] => {
    if (!unref(getOpenKeepAlive)) {
      return [];
    }
    return tabStore.getCachedTabList;
  });

  // 同一中心页的各标签路由（meta.hub 相同）共用一个页面实例：切标签只换内容，不重建整页、不播页面过渡
  function getViewKey(route: RouteLocationNormalizedLoaded) {
    return route.meta.hub || route.fullPath;
  }
</script>
