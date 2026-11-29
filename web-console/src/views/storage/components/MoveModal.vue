<template>
  <a-modal
    v-model:open="state.open"
    :title="state.copy ? t('yu.storage.move.copyTitle') : t('yu.storage.move.moveTitle')"
    :width="560"
    :confirm-loading="state.submitting"
    :ok-text="state.copy ? t('yu.storage.move.copyHere') : t('yu.storage.move.moveHere')"
    :cancel-text="t('yu.common.cancel')"
    :ok-button-props="{ disabled: !!blockReason }"
    @ok="submit"
  >
    <p class="move-desc">
      {{
        state.rows.length === 1
          ? t(state.copy ? 'yu.storage.move.copyOne' : 'yu.storage.move.moveOne', {
              name: baseName(state.rows[0].name),
            })
          : t(state.copy ? 'yu.storage.move.copyMany' : 'yu.storage.move.moveMany', {
              n: state.rows.length,
            })
      }}
      <span class="muted">{{
        t('yu.storage.move.from', { path: `${state.srcBucket}/${state.srcPrefix}` })
      }}</span>
    </p>

    <div class="move-target">
      <a-select v-model:value="state.bucket" style="width: 180px" show-search @change="goTo('')">
        <a-select-option v-for="b in buckets" :key="b.name" :value="b.name">{{
          b.name
        }}</a-select-option>
      </a-select>
      <a-breadcrumb class="move-crumbs">
        <a-breadcrumb-item
          ><a @click="goTo('')">{{ t('yu.storage.move.root') }}</a></a-breadcrumb-item
        >
        <a-breadcrumb-item v-for="(part, i) in parts" :key="i">
          <a @click="goTo(parts.slice(0, i + 1).join('/') + '/')">{{ part }}</a>
        </a-breadcrumb-item>
      </a-breadcrumb>
    </div>

    <a-spin :spinning="state.loading">
      <div class="folder-list">
        <div
          v-for="f in state.folders"
          :key="f"
          class="folder-item"
          :class="{ disabled: isBlocked(f) }"
          :title="isBlocked(f) ? t('yu.storage.move.intoSelf') : ''"
          @click="!isBlocked(f) && goTo(f)"
        >
          <FolderOutlined :style="{ color: FOLDER_COLOR }" />
          <span>{{ baseName(f) }}</span>
        </div>
        <div v-if="!state.loading && !state.folders.length" class="folder-empty">{{
          t('yu.storage.move.noFolders')
        }}</div>
      </div>
    </a-spin>

    <div class="move-footer">
      <span class="muted">{{
        t('yu.storage.move.target', { path: `${state.bucket}/${state.prefix}` })
      }}</span>
      <span v-if="blockReason" class="move-block">{{ blockReason }}</span>
    </div>

    <ConflictModal ref="conflictRef" />
  </a-modal>
</template>

<script setup lang="ts">
  import { computed, reactive, ref } from 'vue';
  import { message } from 'ant-design-vue';
  import { FolderOutlined } from '@ant-design/icons-vue';
  import * as storageApi from '@/api/storage';
  import type { BucketInfo, MoveItem } from '@/api/storage';
  import { errMsg } from '@/api/http';
  import { useI18n } from '@/hooks/web/useI18n';
  import ConflictModal from './ConflictModal.vue';
  import { FOLDER_COLOR, baseName, conflictsOf, runJob } from '../utils';

  interface Target {
    name: string;
    isFolder: boolean;
  }

  defineProps<{ buckets: BucketInfo[] }>();
  const emit = defineEmits<{
    (e: 'done', payload: { srcBucket: string; dstBucket: string; copy: boolean }): void;
  }>();

  const { t } = useI18n();

  const conflictRef = ref<InstanceType<typeof ConflictModal>>();

  const state = reactive({
    open: false,
    copy: false,
    srcBucket: '',
    srcPrefix: '',
    rows: [] as Target[],
    bucket: '',
    prefix: '',
    folders: [] as string[],
    loading: false,
    submitting: false,
  });

  let listSeq = 0;

  const parts = computed(() => state.prefix.split('/').filter(Boolean));

  const movingFolders = computed(() => state.rows.filter((r) => r.isFolder).map((r) => r.name));

  function isBlocked(folder: string) {
    return (
      state.bucket === state.srcBucket && movingFolders.value.some((m) => folder.startsWith(m))
    );
  }

  const blockReason = computed(() => {
    if (!state.copy && state.bucket === state.srcBucket && state.prefix === state.srcPrefix)
      return t('yu.storage.move.samePlace');
    if (isBlocked(state.prefix)) return t('yu.storage.move.intoSelf');
    return '';
  });

  function open(opts: { bucket: string; prefix: string; rows: Target[]; copy: boolean }) {
    Object.assign(state, {
      open: true,
      copy: opts.copy,
      srcBucket: opts.bucket,
      srcPrefix: opts.prefix,
      rows: opts.rows,
      bucket: opts.bucket,
    });
    goTo(opts.prefix);
  }

  async function goTo(prefix: string) {
    state.prefix = prefix;
    const seq = ++listSeq;
    state.loading = true;
    try {
      const { data } = await storageApi.listObjects(state.bucket, { prefix });
      if (seq === listSeq) state.folders = data.folders;
    } catch (err) {
      if (seq === listSeq) {
        state.folders = [];
        message.error(t('yu.storage.move.loadFailed', { msg: errMsg(err) }));
      }
    } finally {
      if (seq === listSeq) state.loading = false;
    }
  }

  async function submit() {
    const dstBucket = state.bucket;
    let items: MoveItem[] = state.rows.map((r) => ({
      src: r.name,
      dst: state.prefix + baseName(r.name) + (r.isFolder ? '/' : ''),
    }));
    state.submitting = true;
    try {
      // 复制到原位置：直接生成副本名
      if (state.copy && dstBucket === state.srcBucket && state.prefix === state.srcPrefix) {
        const { data } = await storageApi.checkExists(
          dstBucket,
          items.map((i) => i.dst),
        );
        items = items.map((i) => ({ ...i, dst: data.suggestions[i.dst] || i.dst }));
      }
      for (;;) {
        try {
          const result = await runJob(
            storageApi.moveObjects(state.srcBucket, items, dstBucket, state.copy),
            state.copy ? t('yu.storage.move.copying') : t('yu.storage.move.moving'),
          );
          message.success(
            t(state.copy ? 'yu.storage.move.copied' : 'yu.storage.move.moved', {
              n: items.length,
              objects: result?.objects ?? 0,
            }),
          );
          break;
        } catch (err) {
          const conflicts = conflictsOf(err);
          if (!conflicts) throw err;
          const { data } = await storageApi.checkExists(dstBucket, conflicts);
          const decisions = await conflictRef.value!.ask({
            title: state.copy
              ? t('yu.storage.move.copyConflict')
              : t('yu.storage.move.moveConflict'),
            location: `${dstBucket}/`,
            items: conflicts.map((key) => ({ key, suggestion: data.suggestions[key] })),
          });
          if (!decisions) return;
          items = items.flatMap((it) => {
            const d = decisions[it.dst];
            if (!d) return [it];
            if (d === 'skip') return [];
            if (d === 'overwrite') return [{ ...it, overwrite: true }];
            return [{ ...it, dst: data.suggestions[it.dst] || it.dst }];
          });
          if (!items.length) {
            message.info(t('yu.storage.allSkipped'));
            break;
          }
        }
      }
      state.open = false;
      emit('done', { srcBucket: state.srcBucket, dstBucket, copy: state.copy });
    } catch (err) {
      message.error(
        t(state.copy ? 'yu.storage.move.copyFailed' : 'yu.storage.move.moveFailed', {
          msg: errMsg(err),
        }),
      );
    } finally {
      state.submitting = false;
    }
  }

  defineExpose({ open });
</script>

<style scoped lang="less">
  .move-desc {
    margin-bottom: 12px;
    word-break: break-all;
  }

  .muted {
    color: var(--text-secondary);
    font-size: 12px;
  }

  .move-target {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 8px;

    .move-crumbs {
      flex: 1;
      min-width: 0;
      overflow: hidden;
    }
  }

  .folder-list {
    height: 260px;
    padding: 4px;
    overflow-y: auto;
    border: 1px solid var(--border-color);
    border-radius: 6px;
  }

  .folder-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 10px;
    border-radius: 4px;
    word-break: break-all;
    cursor: pointer;

    &:hover {
      background: var(--accent-bg);
      color: var(--accent);
    }

    &.disabled {
      opacity: 0.45;
      cursor: not-allowed;

      &:hover {
        background: transparent;
        color: inherit;
      }
    }
  }

  .folder-empty {
    padding: 40px 0;
    color: var(--text-secondary);
    text-align: center;
  }

  .move-footer {
    margin-top: 10px;

    .move-block {
      margin-left: 12px;
      color: var(--error-color);
      font-size: 12px;
    }
  }
</style>
