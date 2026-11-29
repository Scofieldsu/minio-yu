<template>
  <div class="page">
    <SegTabs v-if="tabs.length > 1" v-model:value="tab" :options="tabs" class="tabs" />
    <!-- v-show：切换标签不丢失未保存的修改 -->
    <LauncherConfig v-if="hasLauncher" v-show="tab === 'launcher'" />
    <MinioRuntimeConfig v-if="isAdmin" v-show="tab === 'minio'" />
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { ControlOutlined, FileTextOutlined } from '@ant-design/icons-vue';
  import { SegTabs, type SegOption } from '@/components/Patterns';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useUserStore } from '@/store/modules/user';
  import { RoleEnum } from '@/enums/roleEnum';
  import LauncherConfig from './LauncherConfig.vue';
  import MinioRuntimeConfig from './MinioRuntimeConfig.vue';

  defineOptions({ name: 'MinioConfig' });

  const { t } = useI18n();
  const userStore = useUserStore();

  // 启动配置（config.env）要启动器会话；MinIO 运行时配置要 ADMIN 且 minio 在运行
  const roles = computed(() => userStore.getRoleList || []);
  const hasLauncher = computed(() => roles.value.includes(RoleEnum.LAUNCHER));
  const isAdmin = computed(() => roles.value.includes(RoleEnum.ADMIN));

  const tabs = computed(() => {
    const list: SegOption[] = [];
    if (hasLauncher.value) {
      list.push({ value: 'launcher', label: t('yu.launcherConfig.tab'), icon: FileTextOutlined });
    }
    if (isAdmin.value)
      list.push({ value: 'minio', label: t('yu.config.tabRuntime'), icon: ControlOutlined });
    return list;
  });
  const tab = ref(hasLauncher.value ? 'launcher' : 'minio');
</script>

<style lang="less" scoped>
  .page {
    padding: 16px;
  }

  .tabs {
    margin-bottom: 16px;
  }
</style>
