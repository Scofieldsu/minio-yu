<template>
  <div class="page">
    <a-card class="theme-card" :body-style="{ padding: '0 4px 4px' }">
      <template #title>
        <div class="hdr">
          <span class="sec-title tint-violet"><UserOutlined />{{ t('routes.yu.users') }}</span>
          <div class="hdr-actions">
            <a-input v-model:value="keyword" :placeholder="t('yu.iam.users.search')" allow-clear style="width: 200px">
              <template #prefix><SearchOutlined class="muted" /></template>
            </a-input>
            <a-button @click="load"><ReloadOutlined /></a-button>
            <a-button type="primary" @click="openCreate"><PlusOutlined />{{ t('yu.iam.users.create') }}</a-button>
          </div>
        </div>
      </template>
      <a-table
        :data-source="filtered"
        :columns="columns"
        :loading="loading"
        :pagination="{ pageSize: 20, hideOnSinglePage: true }"
        row-key="accessKey"
        size="small"
        :locale="{ emptyText: t('yu.iam.users.empty') }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'accessKey'">
            <span class="mono strong">{{ record.accessKey }}</span>
          </template>
          <template v-else-if="column.key === 'status'">
            <a-tag :color="record.status === 'enabled' ? 'success' : 'default'">
              {{ record.status === 'enabled' ? t('yu.common.enabled') : t('yu.common.disabled') }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'policy'">
            <div class="tag-list">
              <a-tag v-for="p in splitPolicies(record.policyName)" :key="p">{{ p }}</a-tag>
              <span v-if="!record.policyName" class="muted">-</span>
            </div>
          </template>
          <template v-else-if="column.key === 'groups'">
            <div class="tag-list">
              <a-tag v-for="g in record.memberOf || []" :key="g" color="purple">{{ g }}</a-tag>
              <span v-if="!record.memberOf?.length" class="muted">-</span>
            </div>
          </template>
          <template v-else-if="column.key === 'actions'">
            <div class="row-actions">
              <a-button type="link" size="small" @click="toggle(record)">
                {{ record.status === 'enabled' ? t('yu.common.disable') : t('yu.common.enable') }}
              </a-button>
              <a-button type="link" size="small" danger @click="remove(record.accessKey)">
                {{ t('yu.common.delete') }}
              </a-button>
            </div>
          </template>
        </template>
      </a-table>
    </a-card>

    <a-modal
      v-model:open="createOpen"
      :title="t('yu.iam.users.create')"
      :confirm-loading="saving"
      :ok-text="t('yu.common.create')"
      :cancel-text="t('yu.common.cancel')"
      destroy-on-close
      @ok="submitCreate"
    >
      <a-form ref="formRef" :model="form" :rules="rules" layout="vertical" class="pt-2">
        <a-form-item :label="t('yu.iam.users.accessKey')" name="accessKey">
          <a-input v-model:value="form.accessKey" autocomplete="off" />
        </a-form-item>
        <a-form-item :label="t('yu.iam.users.secretKey')" name="secretKey">
          <a-input-password v-model:value="form.secretKey" autocomplete="new-password" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, reactive, ref } from 'vue';
  import type { FormInstance } from 'ant-design-vue';
  import { PlusOutlined, ReloadOutlined, SearchOutlined, UserOutlined } from '@ant-design/icons-vue';
  import { createUser, deleteUser, listUsers, setUserStatus } from '@/api/yu';
  import type { UserInfo } from '@/api/types';
  import { disabledUserCount, useIamActions } from '../state';
  import { splitPolicies } from '../templates';

  const { t, confirmDelete, run } = useIamActions();

  const users = ref<UserInfo[]>([]);
  const loading = ref(false);
  const keyword = ref('');

  const filtered = computed(() => {
    const k = keyword.value.trim().toLowerCase();
    return k ? users.value.filter((u) => u.accessKey.toLowerCase().includes(k)) : users.value;
  });

  const columns = computed(() => [
    { title: t('yu.iam.users.accessKey'), key: 'accessKey', ellipsis: true },
    { title: t('yu.common.status'), key: 'status', width: 100 },
    { title: t('yu.iam.users.policy'), key: 'policy' },
    { title: t('yu.iam.users.groups'), key: 'groups' },
    { title: t('yu.common.actions'), key: 'actions', width: 140 },
  ]);

  async function load() {
    loading.value = true;
    await run(async () => {
      users.value = (await listUsers()).sort((a, b) => a.accessKey.localeCompare(b.accessKey));
      disabledUserCount.value = users.value.filter((u) => u.status === 'disabled').length;
    });
    loading.value = false;
  }

  async function toggle(u: UserInfo) {
    const next = u.status === 'enabled' ? 'disabled' : 'enabled';
    if (await run(() => setUserStatus(u.accessKey, next), t('yu.common.saved'))) load();
  }

  function remove(name: string) {
    confirmDelete(t('yu.iam.users.deleteConfirm', { name }), () => deleteUser(name), load);
  }

  const createOpen = ref(false);
  const saving = ref(false);
  const formRef = ref<FormInstance>();
  const form = reactive({ accessKey: '', secretKey: '' });
  const rules = computed(() => ({
    accessKey: [{ required: true, min: 3, message: t('yu.iam.users.nameRule'), trigger: 'blur' }],
    secretKey: [{ required: true, min: 8, message: t('yu.iam.users.secretRule'), trigger: 'blur' }],
  }));

  function openCreate() {
    form.accessKey = '';
    form.secretKey = '';
    createOpen.value = true;
  }

  async function submitCreate() {
    try {
      await formRef.value?.validate();
    } catch {
      return;
    }
    saving.value = true;
    const ok = await run(() => createUser(form.accessKey.trim(), form.secretKey), t('yu.common.saved'));
    saving.value = false;
    if (ok) {
      createOpen.value = false;
      load();
    }
  }

  onMounted(load);
</script>

<style lang="less" scoped>
  @import '../iam.less';
</style>
