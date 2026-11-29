<template>
  <div class="action-result">
    <a-alert :type="ok ? (warn ? 'warning' : 'success') : 'error'" show-icon closable @close="emit('close')">
      <template #message>{{ title }}</template>
      <template v-if="lines.length" #description>
        <div v-for="(line, i) in lines" :key="i" class="ar-line">{{ line }}</div>
      </template>
    </a-alert>
    <a-collapse v-if="raw != null" ghost class="ar-raw">
      <a-collapse-panel key="raw" header="原始返回（JSON）">
        <pre class="ar-json">{{ rawText }}</pre>
      </a-collapse-panel>
    </a-collapse>
  </div>
</template>

<script lang="ts" setup>
  import { computed } from 'vue';

  const props = withDefaults(
    defineProps<{ ok: boolean; title: string; lines?: string[]; warn?: boolean; raw?: unknown }>(),
    { lines: () => [], warn: false, raw: undefined },
  );
  const emit = defineEmits<{ close: [] }>();

  const rawText = computed(() =>
    typeof props.raw === 'string' ? props.raw : JSON.stringify(props.raw, null, 2),
  );
</script>

<style scoped>
  .action-result {
    margin-top: 12px;
  }

  .ar-line {
    word-break: break-all;
  }

  .ar-raw {
    margin-top: 4px;
  }

  .ar-raw :deep(.ant-collapse-header) {
    padding: 4px 0 !important;
    color: var(--text-secondary) !important;
    font-size: 12px;
  }

  .ar-raw :deep(.ant-collapse-content-box) {
    padding: 0 !important;
  }

  .ar-json {
    max-height: 280px;
    margin: 0;
    padding: 12px;
    overflow: auto;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    background: var(--bg-card-alt);
    color: var(--text-primary);
    font-size: var(--vben-font-size-sm);
    line-height: 1.6;
    white-space: pre-wrap;
  }
</style>
