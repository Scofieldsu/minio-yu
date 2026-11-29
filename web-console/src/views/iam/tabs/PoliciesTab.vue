<template>
  <div class="page">
    <a-card class="theme-card" :body-style="{ padding: '0 4px 4px' }">
      <template #title>
        <div class="hdr">
          <span class="sec-title tint-violet"><FileProtectOutlined />{{ t('routes.yu.policies') }}</span>
          <div class="hdr-actions">
            <a-button @click="load"><ReloadOutlined /></a-button>
            <a-button type="primary" @click="openPolicy('create', null)">
              <PlusOutlined />{{ t('yu.iam.policies.create') }}
            </a-button>
          </div>
        </div>
      </template>
      <a-table
        :data-source="policies"
        :columns="columns"
        :loading="loading"
        :pagination="{ pageSize: 20, hideOnSinglePage: true }"
        row-key="name"
        size="small"
        :locale="{ emptyText: t('yu.iam.policies.empty') }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'name'">
            <span class="mono strong">{{ record.name }}</span>
          </template>
          <template v-else-if="column.key === 'type'">
            <a-tag v-if="isBuiltin(record.name)">{{ t('yu.iam.policies.builtin') }}</a-tag>
            <a-tag v-else color="purple">{{ t('yu.iam.policies.custom') }}</a-tag>
          </template>
          <template v-else-if="column.key === 'actions'">
            <div class="row-actions">
              <a-button v-if="isBuiltin(record.name)" type="link" size="small" @click="openPolicy('view', record)">
                {{ t('yu.iam.policies.view') }}
              </a-button>
              <a-button v-else type="link" size="small" @click="openPolicy('edit', record)">
                {{ t('yu.common.edit') }}
              </a-button>
              <a-button type="link" size="small" @click="openAttach(record.name)">
                {{ t('yu.iam.policies.attach') }}
              </a-button>
              <a-button v-if="!isBuiltin(record.name)" type="link" size="small" danger @click="remove(record.name)">
                {{ t('yu.common.delete') }}
              </a-button>
            </div>
          </template>
        </template>
      </a-table>
    </a-card>

    <PolicyModal
      :open="policyOpen"
      :mode="policyMode"
      :policy="current"
      @close="policyOpen = false"
      @saved="load"
    />
    <AttachPolicyModal :open="attachOpen" :policy-name="attachName" @close="attachOpen = false" />
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, ref } from 'vue';
  import { FileProtectOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons-vue';
  import { deletePolicy, listPolicies } from '@/api/yu';
  import type { PolicyInfo } from '@/api/types';
  import { useIamActions } from '../state';
  import { BUILTIN_POLICIES } from '../templates';
  import PolicyModal from '../components/PolicyModal.vue';
  import AttachPolicyModal from '../components/AttachPolicyModal.vue';

  const { t, confirmDelete, run } = useIamActions();

  const policies = ref<PolicyInfo[]>([]);
  const loading = ref(false);
  const isBuiltin = (name: string) => BUILTIN_POLICIES.includes(name);

  const columns = computed(() => [
    { title: t('yu.iam.policies.name'), key: 'name', ellipsis: true },
    { title: t('yu.iam.policies.type'), key: 'type', width: 120 },
    { title: t('yu.common.actions'), key: 'actions', width: 200 },
  ]);

  async function load() {
    loading.value = true;
    await run(async () => {
      const list = await listPolicies();
      // 自定义策略排前面，内置策略垫底
      policies.value = list.sort(
        (a, b) => Number(isBuiltin(a.name)) - Number(isBuiltin(b.name)) || a.name.localeCompare(b.name),
      );
    });
    loading.value = false;
  }

  const policyOpen = ref(false);
  const policyMode = ref<'create' | 'edit' | 'view'>('create');
  const current = ref<PolicyInfo | null>(null);

  function openPolicy(mode: 'create' | 'edit' | 'view', p: PolicyInfo | null) {
    policyMode.value = mode;
    current.value = p;
    policyOpen.value = true;
  }

  const attachOpen = ref(false);
  const attachName = ref('');

  function openAttach(name: string) {
    attachName.value = name;
    attachOpen.value = true;
  }

  function remove(name: string) {
    confirmDelete(t('yu.iam.policies.deleteConfirm', { name }), () => deletePolicy(name), load);
  }

  onMounted(load);
</script>

<style lang="less" scoped>
  @import '../iam.less';
</style>
