<template>
  <div class="page">
    <a-card class="theme-card" :body-style="{ padding: '0 4px 4px' }">
      <template #title>
        <div class="hdr">
          <span class="sec-title tint-violet"><KeyOutlined />{{ t('routes.yu.accessKeys') }}</span>
          <div class="hdr-actions">
            <span class="muted">{{ t('yu.iam.accessKeys.filterUser') }}</span>
            <a-select v-model:value="user" :options="userOptions" style="width: 180px" @change="load" />
            <a-button @click="load"><ReloadOutlined /></a-button>
            <a-button type="primary" @click="modalOpen = true">
              <PlusOutlined />{{ t('yu.iam.accessKeys.create') }}
            </a-button>
          </div>
        </div>
      </template>
      <a-table
        :data-source="keys"
        :columns="columns"
        :loading="loading"
        :pagination="{ pageSize: 20, hideOnSinglePage: true }"
        row-key="accessKey"
        size="small"
        :locale="{ emptyText: t('yu.iam.accessKeys.empty') }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'accessKey'">
            <span class="mono strong">{{ record.accessKey }}</span>
          </template>
          <template v-else-if="column.key === 'name'">
            <span v-if="record.name">{{ record.name }}</span>
            <span v-else class="muted">-</span>
          </template>
          <template v-else-if="column.key === 'parentUser'">
            <span class="mono">{{ record.parentUser }}</span>
          </template>
          <template v-else-if="column.key === 'status'">
            <a-tag :color="record.accountStatus === 'on' ? 'success' : 'default'">
              {{ record.accountStatus === 'on' ? t('yu.common.enabled') : t('yu.common.disabled') }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'expiration'">
            {{ expiration(record.expiration) }}
          </template>
          <template v-else-if="column.key === 'actions'">
            <div class="row-actions">
              <a-button type="link" size="small" @click="toggle(record)">
                {{ record.accountStatus === 'on' ? t('yu.common.disable') : t('yu.common.enable') }}
              </a-button>
              <a-button type="link" size="small" danger @click="remove(record.accessKey)">
                {{ t('yu.common.delete') }}
              </a-button>
            </div>
          </template>
        </template>
      </a-table>
    </a-card>

    <AccessKeyModal
      :open="modalOpen"
      :users="users"
      :default-user="user"
      @close="modalOpen = false"
      @saved="load"
    />
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, ref } from 'vue';
  import { KeyOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons-vue';
  import { deleteAccessKey, listAccessKeys, listUsers, updateAccessKey } from '@/api/yu';
  import type { AccessKeyInfo } from '@/api/types';
  import { formatTime } from '@/utils/yuFormat';
  import { useIamActions } from '../state';
  import AccessKeyModal from '../components/AccessKeyModal.vue';

  const { t, confirmDelete, run } = useIamActions();

  const keys = ref<AccessKeyInfo[]>([]);
  const users = ref<string[]>([]);
  const user = ref('');
  const loading = ref(false);
  const modalOpen = ref(false);

  const userOptions = computed(() => [
    { label: t('yu.iam.accessKeys.currentUser'), value: '' },
    ...users.value.map((u) => ({ label: u, value: u })),
  ]);

  const columns = computed(() => [
    { title: t('yu.iam.accessKeys.accessKey'), key: 'accessKey', ellipsis: true },
    { title: t('yu.iam.accessKeys.name'), key: 'name', ellipsis: true },
    { title: t('yu.iam.accessKeys.parentUser'), key: 'parentUser', width: 140 },
    { title: t('yu.common.status'), key: 'status', width: 100 },
    { title: t('yu.iam.accessKeys.expiration'), key: 'expiration', width: 160 },
    { title: t('yu.common.actions'), key: 'actions', width: 140 },
  ]);

  // madmin 用 1970 年的哨兵值表示永不过期
  function expiration(v?: string) {
    const d = v ? new Date(v) : null;
    return d && d.getFullYear() > 1970 ? formatTime(d) : t('yu.iam.accessKeys.never');
  }

  async function load() {
    loading.value = true;
    await run(async () => {
      keys.value = await listAccessKeys(user.value || undefined);
    });
    loading.value = false;
  }

  async function toggle(k: AccessKeyInfo) {
    const next = k.accountStatus === 'on' ? 'off' : 'on';
    if (await run(() => updateAccessKey(k.accessKey, { newStatus: next }), t('yu.common.saved'))) load();
  }

  function remove(key: string) {
    confirmDelete(t('yu.iam.accessKeys.deleteConfirm', { name: key }), () => deleteAccessKey(key), load);
  }

  onMounted(async () => {
    load();
    await run(async () => {
      users.value = (await listUsers()).map((u) => u.accessKey).sort();
    });
  });
</script>

<style lang="less" scoped>
  @import '../iam.less';
</style>
