<template>
  <FlowTabs :tabs="tabs" :dots="dots" />
</template>

<script lang="ts" setup>
  import { computed, onMounted } from 'vue';
  import {
    FileProtectOutlined,
    KeyOutlined,
    TeamOutlined,
    UserOutlined,
  } from '@ant-design/icons-vue';
  import { FlowTabs } from '@/components/FlowTabs';
  import type { FlowTab, TabDot } from '@/components/FlowTabs';
  import { useI18n } from '@/hooks/web/useI18n';
  import { listUsers } from '@/api/yu';
  import { disabledUserCount } from './state';
  import UsersTab from './tabs/UsersTab.vue';
  import GroupsTab from './tabs/GroupsTab.vue';
  import PoliciesTab from './tabs/PoliciesTab.vue';
  import AccessKeysTab from './tabs/AccessKeysTab.vue';

  defineOptions({ name: 'IamHub' });

  const { t } = useI18n();

  const tabs = computed<FlowTab[]>(() => [
    { key: 'users', title: t('routes.yu.users'), icon: UserOutlined, view: UsersTab },
    { key: 'groups', title: t('routes.yu.groups'), icon: TeamOutlined, view: GroupsTab },
    { key: 'policies', title: t('routes.yu.policies'), icon: FileProtectOutlined, view: PoliciesTab },
    { key: 'access-keys', title: t('routes.yu.accessKeys'), icon: KeyOutlined, view: AccessKeysTab },
  ]);

  const dots = computed(() => {
    const next: Record<string, TabDot> = {};
    if (disabledUserCount.value) {
      next.users = { level: 'warn', title: t('yu.iam.disabledUsers', { n: disabledUserCount.value }) };
    }
    return next;
  });

  onMounted(async () => {
    try {
      const users = await listUsers();
      disabledUserCount.value = users.filter((u) => u.status === 'disabled').length;
    } catch {
      // 状态点只是提示，拉取失败不打扰
    }
  });
</script>
