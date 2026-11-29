<template>
  <a-drawer v-model:open="state.open" :title="t('yu.storage.trash.title')" :width="900">
    <template #extra>
      <a-space>
        <a-button @click="load"><ReloadOutlined /></a-button>
        <a-popconfirm
          :title="t('yu.storage.trash.emptyConfirm')"
          :ok-text="t('yu.storage.trash.empty')"
          :cancel-text="t('yu.common.cancel')"
          ok-type="danger"
          :disabled="!state.items.length"
          @confirm="emptyAll"
        >
          <a-button danger :disabled="!state.items.length"
            ><ClearOutlined /> {{ t('yu.storage.trash.emptyAll') }}</a-button
          >
        </a-popconfirm>
      </a-space>
    </template>

    <a-alert
      type="info"
      show-icon
      :message="t('yu.storage.trash.retention', { days: state.retentionDays })"
      style="margin-bottom: 12px"
    />

    <a-table
      :data-source="state.items"
      :columns="columns"
      :loading="state.loading"
      row-key="id"
      size="small"
      :pagination="{
        pageSize: 20,
        showTotal: (n: number) => t('yu.storage.totalItems', { n }),
      }"
      :locale="{ emptyText: t('yu.storage.trash.emptyText') }"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'name'">
          <div class="trash-name">
            <DatabaseOutlined v-if="record.kind === 'bucket'" style="color: var(--hue-indigo)" />
            <FolderOutlined v-else-if="record.is_folder" :style="{ color: FOLDER_COLOR }" />
            <component
              :is="getFileIcon(record.name)"
              v-else
              :style="{ color: getFileIconColor(record.name) }"
            />
            <span>{{ record.name }}</span>
            <a-tag v-if="record.kind === 'bucket'" color="purple">{{
              t('yu.storage.trash.bucketTag')
            }}</a-tag>
          </div>
          <div class="sub">{{
            record.kind === 'bucket'
              ? t('yu.storage.trash.wholeBucket')
              : `${record.bucket}/${record.path}`
          }}</div>
        </template>
        <template v-else-if="column.key === 'size'">
          {{ formatSize(record.size) }}
          <div v-if="record.is_folder || record.kind === 'bucket'" class="sub">{{
            t('yu.storage.fileCount', { n: formatCount(record.count) })
          }}</div>
        </template>
        <template v-else-if="column.key === 'deleted'">
          <div>{{ record.deleted_by_name || record.deleted_by || '-' }}</div>
          <div class="sub">{{ formatDate(record.deleted_at) }}</div>
        </template>
        <template v-else-if="column.key === 'left'">
          <span :class="{ soon: daysLeft(record) <= 1 }">{{ daysLeftText(record) }}</span>
        </template>
        <template v-else-if="column.key === 'actions'">
          <a-space>
            <a-button
              size="small"
              type="link"
              :loading="state.busy === record.id"
              @click="restore(record)"
            >
              <UndoOutlined /> {{ t('yu.storage.trash.restore') }}
            </a-button>
            <a-popconfirm
              :title="t('yu.storage.trash.purgeConfirm')"
              :ok-text="t('yu.storage.trash.purge')"
              :cancel-text="t('yu.common.cancel')"
              ok-type="danger"
              @confirm="purge(record)"
            >
              <a-button size="small" type="link" danger>{{ t('yu.storage.trash.purge') }}</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </template>
    </a-table>

    <ConflictModal ref="conflictRef" />
  </a-drawer>
</template>

<script setup lang="ts">
  import { computed, reactive, ref } from 'vue';
  import { message, Modal } from 'ant-design-vue';
  import {
    ClearOutlined,
    DatabaseOutlined,
    FolderOutlined,
    ReloadOutlined,
    UndoOutlined,
  } from '@ant-design/icons-vue';
  import * as storageApi from '@/api/storage';
  import type { TrashEntry } from '@/api/storage';
  import { errMsg, httpStatus } from '@/api/http';
  import { useI18n } from '@/hooks/web/useI18n';
  import ConflictModal from './ConflictModal.vue';
  import {
    FOLDER_COLOR,
    formatCount,
    formatDate,
    formatSize,
    getFileIcon,
    getFileIconColor,
    parentPrefix,
    runJob,
  } from '../utils';

  const emit = defineEmits<{ (e: 'changed', entry: TrashEntry): void }>();

  const { t } = useI18n();

  const conflictRef = ref<InstanceType<typeof ConflictModal>>();
  const state = reactive({
    open: false,
    loading: false,
    busy: '',
    retentionDays: 7,
    items: [] as TrashEntry[],
  });

  const columns = computed(() => [
    { title: t('yu.storage.columns.name'), key: 'name', ellipsis: true },
    { title: t('yu.storage.columns.size'), key: 'size', width: 120 },
    { title: t('yu.storage.trash.deleted'), key: 'deleted', width: 170 },
    { title: t('yu.storage.trash.left'), key: 'left', width: 90 },
    { title: t('yu.common.actions'), key: 'actions', width: 190 },
  ]);

  const DAY = 86400000;
  const daysLeft = (e: TrashEntry) => (new Date(e.expires_at).getTime() - Date.now()) / DAY;

  function daysLeftText(e: TrashEntry) {
    const d = daysLeft(e);
    if (d >= 1) return t('yu.storage.trash.days', { n: Math.ceil(d) });
    const h = Math.max(0, Math.ceil(d * 24));
    return h ? t('yu.storage.trash.hours', { n: h }) : t('yu.storage.trash.soon');
  }

  async function load() {
    state.loading = true;
    try {
      const { data } = await storageApi.listTrash();
      state.items = data.items;
      state.retentionDays = data.retention_days;
    } catch (err) {
      message.error(t('yu.common.loadFailed', { msg: errMsg(err) }));
    } finally {
      state.loading = false;
    }
  }

  function open() {
    state.open = true;
    load();
  }

  function confirmMerge(entry: TrashEntry) {
    return new Promise<boolean>((resolve) =>
      Modal.confirm({
        title: t('yu.storage.trash.mergeTitle', { name: entry.bucket }),
        content: t('yu.storage.trash.mergeContent'),
        okText: t('yu.storage.trash.mergeOk'),
        cancelText: t('yu.common.cancel'),
        onOk: () => resolve(true),
        onCancel: () => resolve(false),
      }),
    );
  }

  async function restore(entry: TrashEntry) {
    state.busy = entry.id;
    let mode: '' | 'rename' | 'overwrite' = '';
    try {
      for (;;) {
        try {
          const result = await runJob(
            storageApi.restoreTrash(entry.id, mode),
            t('yu.storage.trash.restoring', { name: entry.name }),
          );
          const where =
            entry.kind === 'bucket'
              ? entry.bucket
              : `${entry.bucket}/${result?.path ?? entry.path}`;
          message.success(t('yu.storage.trash.restored', { path: where }));
          break;
        } catch (err: any) {
          if (httpStatus(err) !== 409 || mode) throw err;
          if (entry.kind === 'bucket') {
            if (!(await confirmMerge(entry))) return;
            mode = 'overwrite';
            continue;
          }
          const suggestion: string | undefined = err.response.data?.suggestion;
          const decisions = await conflictRef.value!.ask({
            title: t('yu.storage.trash.conflictTitle'),
            location: `${entry.bucket}/`,
            items: [
              {
                key: entry.path,
                suggestion: suggestion
                  ? parentPrefix(entry.path) + suggestion + (entry.path.endsWith('/') ? '/' : '')
                  : undefined,
              },
            ],
            allowSkip: false,
          });
          const d = decisions?.[entry.path];
          if (!d) return;
          mode = d === 'rename' ? 'rename' : 'overwrite';
        }
      }
      emit('changed', entry);
      await load();
    } catch (err) {
      message.error(t('yu.storage.trash.restoreFailed', { msg: errMsg(err) }));
    } finally {
      state.busy = '';
    }
  }

  async function purge(entry: TrashEntry) {
    try {
      await storageApi.purgeTrash(entry.id);
      message.success(t('yu.storage.trash.purged'));
      await load();
    } catch (err) {
      message.error(t('yu.storage.deleteFailed', { msg: errMsg(err) }));
    }
  }

  async function emptyAll() {
    try {
      const { data } = await storageApi.emptyTrash();
      message.success(t('yu.storage.trash.emptied', { n: data.purged }));
      await load();
    } catch (err) {
      message.error(t('yu.storage.trash.emptyFailed', { msg: errMsg(err) }));
    }
  }

  defineExpose({ open });
</script>

<style scoped lang="less">
  .trash-name {
    display: flex;
    align-items: center;
    gap: 6px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sub {
    overflow: hidden;
    color: var(--text-secondary);
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .soon {
    color: var(--warning-color);
  }
</style>
