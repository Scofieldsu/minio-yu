<template>
  <a-modal
    :open="state.open"
    :title="state.title"
    :footer="null"
    :width="500"
    :mask-closable="false"
    @cancel="finish(null)"
  >
    <template v-if="current">
      <div class="conflict-main">
        <FolderOutlined v-if="isFolder" class="conflict-icon" :style="{ color: FOLDER_COLOR }" />
        <component
          :is="getFileIcon(currentName)"
          v-else
          class="conflict-icon"
          :style="{ color: getFileIconColor(currentName) }"
        />
        <div>
          <div class="conflict-text">
            {{
              isFolder ? t('yu.storage.conflict.folderExists') : t('yu.storage.conflict.fileExists')
            }}
            <b>{{ currentName }}</b>
          </div>
          <div class="conflict-path">{{ state.location }}{{ parentPrefix(current.key) || '' }}</div>
        </div>
      </div>

      <div class="conflict-options">
        <div v-if="state.allowOverwrite" class="conflict-option" @click="decide('overwrite')">
          <div class="opt-title danger">{{ t('yu.storage.conflict.overwrite') }}</div>
          <div class="opt-desc">{{
            isFolder
              ? t('yu.storage.conflict.overwriteFolder')
              : t('yu.storage.conflict.overwriteFile')
          }}</div>
        </div>
        <div v-if="current.suggestion" class="conflict-option" @click="decide('rename')">
          <div class="opt-title">{{ t('yu.storage.conflict.keepBoth') }}</div>
          <div class="opt-desc">{{
            t('yu.storage.conflict.keepBothDesc', { name: baseName(current.suggestion) })
          }}</div>
        </div>
        <div v-if="state.allowSkip" class="conflict-option" @click="decide('skip')">
          <div class="opt-title muted-title">{{ t('yu.storage.conflict.skip') }}</div>
          <div class="opt-desc">{{ t('yu.storage.conflict.skipDesc') }}</div>
        </div>
      </div>

      <div class="conflict-footer">
        <a-checkbox v-if="remaining > 0" v-model:checked="state.applyAll">
          {{ t('yu.storage.conflict.applyAll', { n: remaining }) }}
        </a-checkbox>
        <span v-else></span>
        <span class="conflict-count">
          <template v-if="state.items.length > 1">{{
            t('yu.storage.conflict.progress', { i: state.index + 1, n: state.items.length })
          }}</template>
          <a class="cancel-link" @click="finish(null)">{{ t('yu.storage.conflict.cancelAll') }}</a>
        </span>
      </div>
    </template>
  </a-modal>
</template>

<script setup lang="ts">
  import { computed, reactive } from 'vue';
  import { FolderOutlined } from '@ant-design/icons-vue';
  import { useI18n } from '@/hooks/web/useI18n';
  import { FOLDER_COLOR, baseName, getFileIcon, getFileIconColor, parentPrefix } from '../utils';

  export type ConflictDecision = 'overwrite' | 'skip' | 'rename';

  export interface ConflictItem {
    key: string;
    suggestion?: string;
  }

  interface AskOptions {
    title?: string;
    /** 展示在路径前面，一般是 "bucket/" */
    location?: string;
    items: ConflictItem[];
    allowSkip?: boolean;
    allowOverwrite?: boolean;
  }

  const { t } = useI18n();

  const state = reactive({
    open: false,
    title: '',
    location: '',
    items: [] as ConflictItem[],
    index: 0,
    applyAll: false,
    allowSkip: true,
    allowOverwrite: true,
    decisions: {} as Record<string, ConflictDecision>,
  });

  let resolver: ((v: Record<string, ConflictDecision> | null) => void) | null = null;

  const current = computed(() => state.items[state.index]);
  const currentName = computed(() => (current.value ? baseName(current.value.key) : ''));
  const isFolder = computed(() => !!current.value?.key.endsWith('/'));
  const remaining = computed(() => state.items.length - state.index - 1);

  /** 逐个询问冲突的处理方式；取消返回 null。返回 { key: 决定 } */
  function ask(opts: AskOptions): Promise<Record<string, ConflictDecision> | null> {
    resolver?.(null);
    Object.assign(state, {
      open: true,
      title: opts.title || t('yu.storage.conflict.title'),
      location: opts.location || '',
      items: opts.items,
      index: 0,
      applyAll: false,
      allowSkip: opts.allowSkip ?? true,
      allowOverwrite: opts.allowOverwrite ?? true,
      decisions: {},
    });
    return new Promise((resolve) => (resolver = resolve));
  }

  function decide(d: ConflictDecision) {
    const targets = state.applyAll ? state.items.slice(state.index) : [current.value];
    for (const it of targets) {
      // 没有建议名的项无法"保留两者"，退回到跳过
      state.decisions[it.key] = d === 'rename' && !it.suggestion ? 'skip' : d;
    }
    state.index += targets.length;
    if (state.index >= state.items.length) finish(state.decisions);
  }

  function finish(result: Record<string, ConflictDecision> | null) {
    state.open = false;
    const r = resolver;
    resolver = null;
    r?.(result);
  }

  defineExpose({ ask });
</script>

<style scoped lang="less">
  .conflict-main {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    margin-bottom: 16px;

    .conflict-icon {
      margin-top: 2px;
      font-size: 28px;
    }

    .conflict-text {
      color: var(--text-primary);
      font-size: 14px;
      word-break: break-all;
    }

    .conflict-path {
      color: var(--text-secondary);
      font-size: 12px;
      word-break: break-all;
    }
  }

  .conflict-options {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .conflict-option {
    padding: 10px 14px;
    transition:
      border-color 0.2s,
      background 0.2s;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    cursor: pointer;

    &:hover {
      border-color: var(--accent);
      background: var(--accent-bg);
    }

    .opt-title {
      color: var(--accent);
      font-weight: 600;

      &.danger {
        color: var(--error-color);
      }

      &.muted-title {
        color: var(--text-primary);
      }
    }

    .opt-desc {
      color: var(--text-secondary);
      font-size: 12px;
      word-break: break-all;
    }
  }

  .conflict-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 16px;
    font-size: 13px;

    .conflict-count {
      color: var(--text-secondary);
    }

    .cancel-link {
      margin-left: 12px;
    }
  }
</style>
