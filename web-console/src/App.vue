<template>
  <ConfigProvider :locale="getAntdLocale" :theme="themeConfig">
    <AppProvider>
      <RouterView />
    </AppProvider>
  </ConfigProvider>
</template>

<script lang="ts" setup>
  import { AppProvider } from '@/components/Application';
  import { useTitle } from '@/hooks/web/useTitle';
  import { useLocale } from '@/locales/useLocale';
  import { ConfigProvider } from 'ant-design-vue';

  import { useRootSetting } from '@/hooks/setting/useRootSetting';
  import { getAntdThemeConfig } from '@/logics/theme/antdTheme';
  import 'dayjs/locale/zh-cn';
  import { computed } from 'vue';

  // support Multi-language
  const { getAntdLocale } = useLocale();

  const { getAppTheme } = useRootSetting();
  const themeConfig = computed(() => getAntdThemeConfig(getAppTheme.value));

  // Listening to page changes and dynamically changing site titles
  useTitle();
</script>
