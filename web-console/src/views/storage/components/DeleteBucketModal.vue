<template>
  <a-modal
    v-model:open="state.open"
    :title="t('yu.storage.deleteBucket.title', { name: state.bucket?.name || '' })"
    :ok-text="t('yu.common.delete')"
    :cancel-text="t('yu.common.cancel')"
    :ok-button-props="{ danger: true, disabled: !canDelete }"
    :cancel-button-props="{ disabled: state.running }"
    :closable="!state.running"
    :mask-closable="false"
    :confirm-loading="state.running"
    @ok="submit"
  >
    <p class="del-desc">
      {{
        state.usage
          ? t('yu.storage.deleteBucket.descUsage', {
              count: formatCount(state.usage.count),
              size: formatSize(state.usage.size),
              days: state.retentionDays,
            })
          : t('yu.storage.deleteBucket.desc', { days: state.retentionDays })
      }}
    </p>
    <p class="del-label">
      {{ t('yu.storage.deleteBucket.confirmLabel') }} <b>{{ state.bucket?.name }}</b>
    </p>
    <a-input
      v-model:value="state.confirm"
      :disabled="state.running"
      :placeholder="t('yu.storage.deleteBucket.placeholder')"
      @press-enter="submit"
    />

    <div v-if="state.running" class="del-progress">
      <a-progress :percent="percent" size="small" />
      <span class="muted">{{
        t('yu.storage.deleteBucket.progress', { done: state.done, total: state.total })
      }}</span>
    </div>
  </a-modal>
</template>

<script setup lang="ts">
  import { computed, reactive } from 'vue';
  import { message } from 'ant-design-vue';
  import * as storageApi from '@/api/storage';
  import type { BucketInfo, UsageInfo } from '@/api/storage';
  import { errMsg } from '@/api/http';
  import { useI18n } from '@/hooks/web/useI18n';
  import { formatCount, formatSize, waitJob } from '../utils';

  const emit = defineEmits<{ (e: 'deleted', name: string): void }>();

  const { t } = useI18n();

  const state = reactive({
    open: false,
    bucket: null as BucketInfo | null,
    usage: null as UsageInfo | null,
    retentionDays: 7,
    confirm: '',
    running: false,
    done: 0,
    total: 0,
  });

  const canDelete = computed(() => !!state.bucket && state.confirm === state.bucket.name);
  const percent = computed(() => (state.total ? Math.floor((state.done / state.total) * 100) : 0));

  function open(bucket: BucketInfo, retentionDays: number, usage?: UsageInfo) {
    Object.assign(state, {
      open: true,
      bucket,
      usage: usage || null,
      retentionDays,
      confirm: '',
      running: false,
      done: 0,
      total: 0,
    });
  }

  async function submit() {
    if (!canDelete.value || state.running) return;
    const name = state.bucket!.name;
    state.running = true;
    try {
      const { data } = await storageApi.deleteBucket(name, state.confirm);
      const result = await waitJob<{ objects: number }>(data.job, (j) => {
        state.done = j.done;
        state.total = j.total;
      });
      message.success(t('yu.storage.deleteBucket.done', { name, n: result?.objects ?? 0 }));
      state.open = false;
      emit('deleted', name);
    } catch (err) {
      message.error(t('yu.storage.deleteFailed', { msg: errMsg(err) }));
    } finally {
      state.running = false;
    }
  }

  defineExpose({ open });
</script>

<style scoped lang="less">
  .del-desc {
    color: var(--text-secondary);
  }

  .del-label {
    margin-bottom: 8px;
  }

  .del-progress {
    margin-top: 12px;

    .muted {
      color: var(--text-secondary);
      font-size: 12px;
    }
  }
</style>
