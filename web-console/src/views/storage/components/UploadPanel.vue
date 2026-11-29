<template>
  <div v-if="queue.tasks.value.length" class="upload-panel">
    <div class="up-head">
      <div class="up-title">
        <LoadingOutlined v-if="queue.active.value" class="up-spin" />
        <CloseCircleFilled v-else-if="counts.error" class="up-err" />
        <CheckCircleFilled v-else class="up-ok" />
        <span>{{ headline }}</span>
      </div>
      <div class="up-actions">
        <a-tooltip v-if="counts.error" :title="t('yu.storage.upload.retryFailed')">
          <a-button type="text" size="small" @click="queue.retryFailed"><RedoOutlined /></a-button>
        </a-tooltip>
        <a-tooltip v-if="queue.active.value" :title="t('yu.storage.upload.cancelAll')">
          <a-button type="text" size="small" @click="queue.cancelAll"><StopOutlined /></a-button>
        </a-tooltip>
        <a-tooltip v-if="finishedCount" :title="t('yu.storage.upload.clearFinished')">
          <a-button type="text" size="small" @click="queue.clearFinished"
            ><ClearOutlined
          /></a-button>
        </a-tooltip>
        <a-button type="text" size="small" @click="collapsed = !collapsed">
          <UpOutlined v-if="collapsed" /><DownOutlined v-else />
        </a-button>
        <a-tooltip v-if="!queue.active.value" :title="t('yu.storage.upload.close')">
          <a-button type="text" size="small" @click="queue.clearAll"><CloseOutlined /></a-button>
        </a-tooltip>
      </div>
    </div>
    <a-progress
      v-if="queue.active.value"
      :percent="queue.percent.value"
      size="small"
      :show-info="false"
      class="up-overall"
    />

    <div v-show="!collapsed" class="up-list">
      <div
        v-for="task in visible"
        :key="task.id"
        class="up-item"
        :title="`${task.bucket}/${task.key}`"
      >
        <component
          :is="getFileIcon(task.name)"
          class="up-icon"
          :style="{ color: getFileIconColor(task.name) }"
        />
        <div class="up-body">
          <div class="up-name">{{ task.name }}</div>
          <a-progress
            v-if="task.status === 'uploading'"
            :percent="task.size ? Math.floor((task.loaded / task.size) * 100) : 0"
            size="small"
            class="up-bar"
          />
          <div v-else class="up-status" :class="task.status">
            {{ statusText(task) }}
          </div>
        </div>
        <div class="up-op">
          <a-tooltip
            v-if="task.status === 'pending' || task.status === 'uploading'"
            :title="t('yu.common.cancel')"
          >
            <a-button type="text" size="small" @click="queue.cancel(task)"
              ><CloseOutlined
            /></a-button>
          </a-tooltip>
          <a-tooltip
            v-else-if="task.status === 'error' || task.status === 'canceled'"
            :title="t('yu.storage.upload.retry')"
          >
            <a-button type="text" size="small" @click="queue.retry(task)"
              ><RedoOutlined
            /></a-button>
          </a-tooltip>
        </div>
      </div>
      <div v-if="hiddenCount" class="up-more">{{
        t('yu.storage.upload.hidden', { n: hiddenCount })
      }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { computed, ref } from 'vue';
  import {
    CheckCircleFilled,
    ClearOutlined,
    CloseCircleFilled,
    CloseOutlined,
    DownOutlined,
    LoadingOutlined,
    RedoOutlined,
    StopOutlined,
    UpOutlined,
  } from '@ant-design/icons-vue';
  import { useI18n } from '@/hooks/web/useI18n';
  import type { UploadQueue, UploadStatus, UploadTask } from '../useUploadQueue';
  import { formatSize, getFileIcon, getFileIconColor } from '../utils';

  const props = defineProps<{ queue: UploadQueue }>();

  const { t } = useI18n();

  const MAX_ROWS = 200;
  const ORDER: Record<UploadStatus, number> = {
    uploading: 0,
    error: 1,
    pending: 2,
    canceled: 3,
    done: 4,
  };

  const collapsed = ref(false);
  const counts = computed(() => props.queue.counts.value);
  const finishedCount = computed(() => counts.value.done + counts.value.canceled);

  const headline = computed(() => {
    const c = counts.value;
    const total = props.queue.tasks.value.length;
    if (props.queue.active.value) {
      return t('yu.storage.upload.uploading', { done: c.done, total: total - c.canceled });
    }
    const parts = [t('yu.storage.upload.finished', { n: c.done })];
    if (c.error) parts.push(t('yu.storage.upload.failedCount', { n: c.error }));
    if (c.canceled) parts.push(t('yu.storage.upload.canceledCount', { n: c.canceled }));
    return parts.join(t('yu.storage.listSep'));
  });

  const sorted = computed(() =>
    props.queue.tasks.value
      .slice()
      .sort((a, b) => ORDER[a.status] - ORDER[b.status] || a.id - b.id),
  );
  const visible = computed(() => sorted.value.slice(0, MAX_ROWS));
  const hiddenCount = computed(() => Math.max(0, sorted.value.length - MAX_ROWS));

  function statusText(task: UploadTask) {
    switch (task.status) {
      case 'pending':
        return t('yu.storage.upload.pending', { size: formatSize(task.size) });
      case 'done':
        return t('yu.storage.upload.done', { size: formatSize(task.size) });
      case 'canceled':
        return t('yu.storage.upload.canceled');
      default:
        return t('yu.storage.upload.failed', { msg: task.error });
    }
  }
</script>

<style scoped lang="less">
  .upload-panel {
    position: fixed;
    z-index: 1000;
    right: 24px;
    bottom: 24px;
    width: 380px;
    padding: 10px 12px;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    background: var(--bg-popup);
    box-shadow: var(--shadow-popup);
  }

  .up-head {
    display: flex;
    align-items: center;
    justify-content: space-between;

    .up-title {
      display: flex;
      align-items: center;
      gap: 8px;
      color: var(--text-primary);
      font-weight: 600;
    }

    .up-spin {
      color: var(--accent);
    }

    .up-ok {
      color: var(--success-color);
    }

    .up-err {
      color: var(--error-color);
    }

    .up-actions {
      display: flex;
    }
  }

  .up-overall {
    margin: 4px 0 0;
  }

  .up-list {
    max-height: 320px;
    margin-top: 8px;
    overflow-y: auto;
    border-top: 1px solid var(--border-color);
  }

  .up-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 0;
    border-bottom: 1px dashed var(--border-color);

    .up-icon {
      flex-shrink: 0;
      font-size: 18px;
    }

    .up-body {
      flex: 1;
      min-width: 0;
    }

    .up-name {
      overflow: hidden;
      color: var(--text-primary);
      font-size: 13px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .up-bar {
      margin: 0;
    }

    .up-status {
      overflow: hidden;
      color: var(--text-secondary);
      font-size: 12px;
      text-overflow: ellipsis;
      white-space: nowrap;

      &.done {
        color: var(--hue-green-text);
      }

      &.error {
        color: var(--error-color);
      }
    }
  }

  .up-more {
    padding: 8px 0 2px;
    color: var(--text-secondary);
    font-size: 12px;
    text-align: center;
  }
</style>
