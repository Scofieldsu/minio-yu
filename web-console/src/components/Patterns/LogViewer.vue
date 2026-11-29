<template>
  <div class="lv">
    <div v-if="toolbar" class="lv-bar">
      <a-input
        v-model:value="keyword"
        size="small"
        allow-clear
        :placeholder="t('yu.logViewer.search')"
        class="lv-search"
      />
      <a-checkbox v-model:checked="errorsOnly">{{ t('yu.logViewer.errorsOnly') }}</a-checkbox>
      <span class="lv-count">{{
        t('yu.logViewer.count', { shown: shown.length, total: lines.length })
      }}</span>
      <span class="lv-grow"></span>
      <slot name="extra"></slot>
      <a-button size="small" :disabled="!text" @click="copy">{{ t('yu.logViewer.copy') }}</a-button>
    </div>
    <div ref="box" class="lv-body" :style="{ height }" @scroll="onScroll">
      <div v-if="!shown.length" class="lv-empty">
        {{ lines.length ? t('yu.logViewer.noMatch') : placeholder || t('yu.logViewer.empty') }}
      </div>
      <div v-for="row in shown" :key="row.no" class="lv-line" :class="row.level">
        <span class="lv-no">{{ row.no }}</span>
        <span class="lv-text">
          <template v-for="(seg, i) in row.segs" :key="i">
            <mark v-if="seg.hit">{{ seg.text }}</mark>
            <template v-else>{{ seg.text }}</template>
          </template>
        </span>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed, nextTick, ref, watch } from 'vue';
  import { message } from 'ant-design-vue';
  import { useI18n } from '@/hooks/web/useI18n';

  const props = withDefaults(
    defineProps<{
      text: string;
      height?: string;
      placeholder?: string;
      toolbar?: boolean;
      autoScroll?: boolean;
    }>(),
    { height: '420px', placeholder: '', toolbar: true, autoScroll: true },
  );

  const { t } = useI18n();

  const ERROR_RE = /\b(error|exception|traceback|fatal|critical|failed)\b|失败|错误|异常|✗/i;
  const WARN_RE = /\b(warn|warning)\b|警告/i;

  const keyword = ref('');
  const errorsOnly = ref(false);
  const box = ref<HTMLElement | null>(null);
  const stick = ref(true);

  const lines = computed(() => (props.text ? props.text.replace(/\n$/, '').split('\n') : []));

  function escapeRe(s: string) {
    return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  const shown = computed(() => {
    const kw = keyword.value.trim();
    const re = kw ? new RegExp(`(${escapeRe(kw)})`, 'gi') : null;
    const out: { no: number; level: string; segs: { text: string; hit: boolean }[] }[] = [];
    lines.value.forEach((line, i) => {
      const level = ERROR_RE.test(line) ? 'lv-err' : WARN_RE.test(line) ? 'lv-warn' : '';
      if (errorsOnly.value && level !== 'lv-err') return;
      if (kw && !line.toLowerCase().includes(kw.toLowerCase())) return;
      const segs = re
        ? line.split(re).map((text, j) => ({ text, hit: j % 2 === 1 }))
        : [{ text: line, hit: false }];
      out.push({ no: i + 1, level, segs });
    });
    return out;
  });

  function onScroll() {
    const el = box.value;
    if (!el) return;
    stick.value = el.scrollHeight - el.scrollTop - el.clientHeight < 40;
  }

  watch(
    () => props.text,
    async () => {
      if (!props.autoScroll || !stick.value) return;
      await nextTick();
      if (box.value) box.value.scrollTop = box.value.scrollHeight;
    },
    { immediate: true },
  );

  async function copy() {
    try {
      await navigator.clipboard.writeText(props.text);
      message.success(t('yu.logViewer.copied'));
    } catch {
      message.warning(t('yu.logViewer.copyFailed'));
    }
  }
</script>

<style scoped>
  .lv {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
  }

  .lv-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 12px;
  }

  .lv-search {
    width: 220px;
  }

  .lv-search :deep(input) {
    min-width: 0;
  }

  .lv-count {
    color: var(--text-muted);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }

  .lv-grow {
    flex: 1;
  }

  .lv-body {
    overflow: auto;
    padding: 8px 0;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    background: var(--bg-card-alt);
    color: var(--text-primary);
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px;
    line-height: 1.6;
  }

  .lv-empty {
    padding: 24px;
    color: var(--text-muted);
    text-align: center;
  }

  .lv-line {
    display: flex;
    padding: 0 12px 0 0;
    white-space: pre-wrap;
    word-break: break-all;
  }

  .lv-line.lv-err {
    background: rgba(var(--hue-red-rgb), 0.08);
    color: var(--hue-red-text);
  }

  .lv-line.lv-warn {
    color: var(--hue-orange-text);
  }

  .lv-no {
    flex: none;
    width: 48px;
    padding-right: 10px;
    color: var(--text-muted);
    text-align: right;
    user-select: none;
  }

  .lv-text {
    flex: 1;
    min-width: 0;
  }

  .lv-text mark {
    padding: 0 1px;
    border-radius: 2px;
    background: rgba(var(--hue-orange-rgb), 0.35);
    color: inherit;
  }
</style>
