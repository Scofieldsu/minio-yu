<template>
  <a-drawer
    v-model:open="state.open"
    :title="state.mine ? t('yu.storage.shares.titleMine') : t('yu.storage.shares.titleAll')"
    :width="960"
  >
    <template #extra>
      <a-space>
        <a-switch
          v-if="isAdmin"
          v-model:checked="state.mine"
          :checked-children="t('yu.storage.shares.onlyMine')"
          :un-checked-children="t('yu.storage.shares.all')"
          @change="load"
        />
        <a-button @click="load"><ReloadOutlined /></a-button>
      </a-space>
    </template>

    <a-table
      :data-source="state.items"
      :columns="columns"
      :loading="state.loading"
      row-key="code"
      size="small"
      :pagination="{
        pageSize: 20,
        showTotal: (n: number) => t('yu.storage.shares.total', { n }),
      }"
      :locale="{ emptyText: t('yu.storage.shares.empty') }"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'title'">
          <div
            class="share-name"
            :title="record.items.map((p: string) => `${record.bucket}/${p}`).join('\n')"
          >
            <FolderOutlined
              v-if="record.items.length === 1 && record.items[0].endsWith('/')"
              :style="{ color: FOLDER_COLOR }"
            />
            <PaperClipOutlined v-else />
            <span>{{ shareTitle(record) }}</span>
          </div>
          <div class="sub">{{ record.bucket }}/{{ record.base_prefix }}</div>
        </template>
        <template v-else-if="column.key === 'creator'">
          {{ record.created_by_name || record.created_by || '-' }}
        </template>
        <template v-else-if="column.key === 'created'">{{
          formatDate(record.created_at)
        }}</template>
        <template v-else-if="column.key === 'expires'">
          <a-tag v-if="record.expired" color="default">{{ t('yu.storage.shares.expired') }}</a-tag>
          <span v-else-if="!record.expires_at">{{ t('yu.storage.ttl.forever') }}</span>
          <span v-else>{{ formatDate(record.expires_at) }}</span>
        </template>
        <template v-else-if="column.key === 'password'">
          <span class="mono">{{ record.password || '-' }}</span>
        </template>
        <template v-else-if="column.key === 'downloads'">
          <a-tooltip
            :title="
              record.last_access
                ? t('yu.storage.shares.lastAccess', { time: formatDate(record.last_access) })
                : t('yu.storage.shares.noDownloads')
            "
          >
            {{ record.downloads }}
          </a-tooltip>
        </template>
        <template v-else-if="column.key === 'actions'">
          <a-space>
            <a-tooltip :title="t('yu.storage.share.copyLink')">
              <a-button size="small" type="text" :disabled="record.expired" @click="copy(record)"
                ><CopyOutlined
              /></a-button>
            </a-tooltip>
            <a-tooltip :title="t('yu.storage.shares.open')">
              <a-button
                size="small"
                type="text"
                :disabled="record.expired"
                @click="openWindow(record.url, { target: '_blank' })"
              >
                <ExportOutlined />
              </a-button>
            </a-tooltip>
            <a-popconfirm
              :title="t('yu.storage.shares.revokeConfirm')"
              :ok-text="t('yu.storage.shares.revoke')"
              :cancel-text="t('yu.common.cancel')"
              ok-type="danger"
              @confirm="revoke(record)"
            >
              <a-button size="small" type="text" danger><DeleteOutlined /></a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </template>
    </a-table>
  </a-drawer>
</template>

<script setup lang="ts">
  import { computed, reactive } from 'vue';
  import { message } from 'ant-design-vue';
  import { openWindow } from '@/utils';
  import {
    CopyOutlined,
    DeleteOutlined,
    ExportOutlined,
    FolderOutlined,
    PaperClipOutlined,
    ReloadOutlined,
  } from '@ant-design/icons-vue';
  import * as storageApi from '@/api/storage';
  import type { ShareRecord } from '@/api/storage';
  import { errMsg } from '@/api/http';
  import { RoleEnum } from '@/enums/roleEnum';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useUserStore } from '@/store/modules/user';
  import { copyText } from '@/utils/copyTextToClipboard';
  import { FOLDER_COLOR, formatDate, shareTitle } from '../utils';

  const { t } = useI18n();
  const userStore = useUserStore();

  const isAdmin = computed(() => !!userStore.getRoleList?.includes(RoleEnum.ADMIN));
  const state = reactive({ open: false, mine: true, loading: false, items: [] as ShareRecord[] });

  const columns = computed(() => [
    { title: t('yu.storage.shares.content'), key: 'title', ellipsis: true },
    { title: t('yu.storage.shares.creator'), key: 'creator', width: 110 },
    { title: t('yu.storage.shares.createdAt'), key: 'created', width: 170 },
    { title: t('yu.storage.shares.expiresAt'), key: 'expires', width: 170 },
    { title: t('yu.storage.shares.code'), key: 'password', width: 80 },
    { title: t('yu.storage.shares.downloads'), key: 'downloads', width: 70 },
    { title: t('yu.common.actions'), key: 'actions', width: 120 },
  ]);

  async function load() {
    state.loading = true;
    try {
      const { data } = await storageApi.listShares(state.mine || !isAdmin.value);
      state.items = data.items;
    } catch (err) {
      message.error(t('yu.common.loadFailed', { msg: errMsg(err) }));
    } finally {
      state.loading = false;
    }
  }

  function open() {
    state.open = true;
    if (!isAdmin.value) state.mine = true;
    load();
  }

  function copy(rec: ShareRecord) {
    copyText(
      rec.password
        ? t('yu.storage.share.copyText', {
            title: shareTitle(rec),
            url: rec.url,
            code: rec.password,
          })
        : rec.url,
      t('yu.common.copied'),
    );
  }

  async function revoke(rec: ShareRecord) {
    try {
      await storageApi.revokeShare(rec.code);
      message.success(t('yu.storage.shares.revoked'));
      await load();
    } catch (err) {
      message.error(t('yu.storage.shares.revokeFailed', { msg: errMsg(err) }));
    }
  }

  defineExpose({ open });
</script>

<style scoped lang="less">
  .share-name {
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

  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }
</style>
