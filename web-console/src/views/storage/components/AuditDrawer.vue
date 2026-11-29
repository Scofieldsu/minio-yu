<template>
  <a-drawer v-model:open="state.open" :title="t('yu.storage.audit.title')" :width="1000">
    <div class="audit-filters">
      <a-select
        v-model:value="filters.bucket"
        style="width: 160px"
        allow-clear
        :placeholder="t('yu.storage.audit.allBuckets')"
        @change="load"
      >
        <a-select-option v-for="b in buckets" :key="b" :value="b">{{ b }}</a-select-option>
      </a-select>
      <a-select
        v-model:value="filters.action"
        style="width: 140px"
        allow-clear
        :placeholder="t('yu.storage.audit.allActions')"
        @change="load"
      >
        <a-select-option v-for="key in actions" :key="key" :value="key">{{
          actionLabel(key)
        }}</a-select-option>
      </a-select>
      <a-input-search
        v-if="isAdmin"
        v-model:value="filters.user"
        style="width: 160px"
        :placeholder="t('yu.storage.audit.user')"
        allow-clear
        @search="load"
      />
      <a-input-search
        v-model:value="filters.q"
        style="width: 240px"
        :placeholder="t('yu.storage.audit.keyword')"
        allow-clear
        @search="load"
      />
      <a-button @click="load"><ReloadOutlined /></a-button>
    </div>

    <a-table
      :data-source="state.items"
      :columns="columns"
      :loading="state.loading"
      :row-key="(r: AuditEntry, i: number) => `${r.ts}-${i}`"
      size="small"
      :pagination="{
        pageSize: 30,
        showTotal: (n: number) => t('yu.storage.audit.total', { n }),
      }"
      :locale="{ emptyText: t('yu.storage.audit.empty') }"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'ts'">{{ formatDate(record.ts) }}</template>
        <template v-else-if="column.key === 'user'">
          <a-tooltip :title="record.ip ? `IP ${record.ip}` : ''">
            {{ record.name || record.user || t('yu.storage.audit.anonymous') }}
          </a-tooltip>
        </template>
        <template v-else-if="column.key === 'action'">
          <a-tag :color="ACTION_COLORS[record.action] || 'default'">{{
            actionLabel(record.action)
          }}</a-tag>
        </template>
        <template v-else-if="column.key === 'target'">
          <a-tooltip
            :title="record.paths.length > 1 ? record.paths.join('\n') : ''"
            overlay-class-name="audit-paths-tip"
          >
            <span class="target">
              <span v-if="record.bucket" class="bucket">{{ record.bucket }}</span>
              {{ record.paths[0] || '' }}
              <span v-if="record.count > 1" class="sub">{{
                t('yu.storage.audit.more', { n: record.count })
              }}</span>
            </span>
          </a-tooltip>
        </template>
        <template v-else-if="column.key === 'detail'">
          <span class="sub">{{ record.detail }}</span>
        </template>
      </template>
    </a-table>
  </a-drawer>
</template>

<script setup lang="ts">
  import { computed, reactive, ref } from 'vue';
  import { message } from 'ant-design-vue';
  import { ReloadOutlined } from '@ant-design/icons-vue';
  import * as storageApi from '@/api/storage';
  import type { AuditEntry } from '@/api/storage';
  import { errMsg } from '@/api/http';
  import { RoleEnum } from '@/enums/roleEnum';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useUserStore } from '@/store/modules/user';
  import { formatDate } from '../utils';

  defineProps<{ buckets: string[] }>();

  const { t } = useI18n();
  const userStore = useUserStore();

  const isAdmin = computed(() => !!userStore.getRoleList?.includes(RoleEnum.ADMIN));

  const ACTION_COLORS: Record<string, string> = {
    upload: 'blue',
    download: 'cyan',
    zip: 'cyan',
    delete: 'red',
    purge: 'red',
    bucket_delete: 'red',
    restore: 'green',
    move: 'purple',
    copy: 'purple',
    rename: 'purple',
    mkdir: 'geekblue',
    bucket_create: 'geekblue',
    share_create: 'gold',
    share_revoke: 'orange',
    share_download: 'lime',
  };

  const columns = computed(() => [
    { title: t('yu.storage.audit.time'), key: 'ts', width: 170 },
    { title: t('yu.storage.audit.user'), key: 'user', width: 110 },
    { title: t('yu.storage.audit.action'), key: 'action', width: 120 },
    { title: t('yu.storage.audit.target'), key: 'target', ellipsis: true },
    { title: t('yu.storage.audit.detail'), key: 'detail', width: 260, ellipsis: true },
  ]);

  const state = reactive({ open: false, loading: false, items: [] as AuditEntry[] });
  const filters = reactive({
    bucket: undefined as string | undefined,
    action: undefined as string | undefined,
    user: '',
    q: '',
  });
  const actions = ref<string[]>([]);

  /** 后端新增的动作没有文案时显示原始 key */
  function actionLabel(action: string) {
    const key = `yu.storage.actions.${action}`;
    const label = t(key);
    return label === key ? action : label;
  }

  async function load() {
    state.loading = true;
    try {
      const { data } = await storageApi.listAudit({
        bucket: filters.bucket || undefined,
        action: filters.action || undefined,
        user: (isAdmin.value && filters.user.trim()) || undefined,
        q: filters.q.trim() || undefined,
        limit: 500,
      });
      state.items = data.items;
      actions.value = data.actions || [];
    } catch (err) {
      message.error(t('yu.common.loadFailed', { msg: errMsg(err) }));
    } finally {
      state.loading = false;
    }
  }

  function open(bucket?: string) {
    state.open = true;
    filters.bucket = bucket || undefined;
    load();
  }

  defineExpose({ open });
</script>

<style scoped lang="less">
  .audit-filters {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 12px;

    // 带清除按钮时输入框默认不会比自身固有宽度更窄，会把搜索按钮挤出去
    :deep(.ant-input-affix-wrapper),
    :deep(input.ant-input) {
      min-width: 0;
    }
  }

  .target {
    word-break: break-all;

    .bucket {
      display: inline-block;
      margin-right: 6px;
      padding: 0 6px;
      border-radius: 4px;
      background: var(--hue-blue-soft);
      color: var(--hue-blue-text);
      font-size: 12px;
    }
  }

  .sub {
    color: var(--text-secondary);
    font-size: 12px;
  }
</style>

<style lang="less">
  .audit-paths-tip .ant-tooltip-inner {
    max-height: 300px;
    overflow-y: auto;
    white-space: pre-line;
  }
</style>
