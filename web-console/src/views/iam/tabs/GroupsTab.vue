<template>
  <div class="page">
    <a-card class="theme-card" :body-style="{ padding: '0 4px 4px' }">
      <template #title>
        <div class="hdr">
          <span class="sec-title tint-violet"><TeamOutlined />{{ t('routes.yu.groups') }}</span>
          <div class="hdr-actions">
            <a-button @click="load"><ReloadOutlined /></a-button>
            <a-button type="primary" @click="openModal(null)">
              <PlusOutlined />{{ t('yu.iam.groups.create') }}
            </a-button>
          </div>
        </div>
      </template>
      <a-table
        :data-source="groups"
        :columns="columns"
        :loading="loading"
        :pagination="{ pageSize: 20, hideOnSinglePage: true }"
        row-key="name"
        size="small"
        :locale="{ emptyText: t('yu.iam.groups.empty') }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'name'">
            <span class="mono strong">{{ record.name }}</span>
          </template>
          <template v-else-if="column.key === 'status'">
            <a-tag :color="record.status === 'disabled' ? 'default' : 'success'">
              {{ record.status === 'disabled' ? t('yu.common.disabled') : t('yu.common.enabled') }}
            </a-tag>
          </template>
          <template v-else-if="column.key === 'members'">
            <a-tooltip :title="(record.members || []).join(', ')">
              <a-tag>{{ record.memberCount ?? record.members?.length ?? 0 }}</a-tag>
            </a-tooltip>
          </template>
          <template v-else-if="column.key === 'policy'">
            <div class="tag-list">
              <a-tag v-for="p in splitPolicies(record.policy)" :key="p">{{ p }}</a-tag>
              <span v-if="!record.policy" class="muted">-</span>
            </div>
          </template>
          <template v-else-if="column.key === 'actions'">
            <div class="row-actions">
              <a-button type="link" size="small" @click="openModal(record)">{{ t('yu.common.edit') }}</a-button>
              <a-button type="link" size="small" danger @click="remove(record.name)">
                {{ t('yu.common.delete') }}
              </a-button>
            </div>
          </template>
        </template>
      </a-table>
    </a-card>

    <GroupModal :open="modalOpen" :group="editing" @close="modalOpen = false" @saved="load" />
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, ref } from 'vue';
  import { PlusOutlined, ReloadOutlined, TeamOutlined } from '@ant-design/icons-vue';
  import { deleteGroup, listGroups } from '@/api/yu';
  import type { GroupInfo } from '@/api/types';
  import { useIamActions } from '../state';
  import { splitPolicies } from '../templates';
  import GroupModal from '../components/GroupModal.vue';

  const { t, confirmDelete, run } = useIamActions();

  const groups = ref<GroupInfo[]>([]);
  const loading = ref(false);
  const modalOpen = ref(false);
  const editing = ref<GroupInfo | null>(null);

  const columns = computed(() => [
    { title: t('yu.iam.groups.name'), key: 'name', ellipsis: true },
    { title: t('yu.common.status'), key: 'status', width: 100 },
    { title: t('yu.iam.groups.memberCount'), key: 'members', width: 100 },
    { title: t('yu.iam.groups.policy'), key: 'policy' },
    { title: t('yu.common.actions'), key: 'actions', width: 120 },
  ]);

  async function load() {
    loading.value = true;
    await run(async () => {
      groups.value = (await listGroups()).sort((a, b) => a.name.localeCompare(b.name));
    });
    loading.value = false;
  }

  function openModal(g: GroupInfo | null) {
    editing.value = g;
    modalOpen.value = true;
  }

  function remove(name: string) {
    confirmDelete(t('yu.iam.groups.deleteConfirm', { name }), () => deleteGroup(name), load);
  }

  onMounted(load);
</script>

<style lang="less" scoped>
  @import '../iam.less';
</style>
