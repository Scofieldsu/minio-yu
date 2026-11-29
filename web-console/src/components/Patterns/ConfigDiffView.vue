<template>
  <div class="diff-view">
    <div class="diff-bar">
      <span class="diff-stat add">+{{ stats.add }}</span>
      <span class="diff-stat del">−{{ stats.del }}</span>
      <span class="diff-labels">
        <span class="lbl del">{{ oldLabel }}</span>
        <span class="arrow">→</span>
        <span class="lbl add">{{ newLabel }}</span>
      </span>
      <span class="grow"></span>
      <a-checkbox v-if="stats.add || stats.del" v-model:checked="onlyChanges"
        >只看改动附近</a-checkbox
      >
      <slot name="extra"></slot>
    </div>
    <div v-if="note" class="diff-note">{{ note }}</div>
    <div class="diff-body">
      <div v-if="!stats.add && !stats.del" class="diff-empty">{{ emptyText }}</div>
      <table v-else class="diff-table">
        <tbody>
          <template v-for="row in rows" :key="row.key">
            <tr v-if="row.fold" class="fold" @click="expand(row.start)">
              <td colspan="4">⋯ 展开 {{ row.count }} 行相同内容</td>
            </tr>
            <tr v-else :class="row.line.op">
              <td class="no">{{ row.line.oldNo ?? '' }}</td>
              <td class="no">{{ row.line.newNo ?? '' }}</td>
              <td class="sign">{{ SIGN[row.line.op] }}</td>
              <td class="code">{{ row.line.text }}</td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { diffLines } from './lineDiff';
  import type { DiffLine, DiffOp } from './lineDiff';

  const props = withDefaults(
    defineProps<{
      oldText: string;
      newText: string;
      oldLabel?: string;
      newLabel?: string;
      /** 差异上方的一行说明 */
      note?: string;
      emptyText?: string;
      /** 只看改动附近时，改动前后保留的相同行数 */
      context?: number;
    }>(),
    { oldLabel: '旧', newLabel: '新', note: '', emptyText: '没有差异', context: 3 },
  );

  type Row =
    | { key: string; fold: false; line: DiffLine }
    | { key: string; fold: true; start: number; count: number };

  const SIGN: Record<DiffOp, string> = { same: '', add: '+', del: '−' };

  const onlyChanges = ref(true);
  const expanded = ref(new Set<number>());

  const lines = computed(() => diffLines(props.oldText, props.newText));
  watch(lines, () => (expanded.value = new Set()));

  const stats = computed(() => {
    let add = 0;
    let del = 0;
    for (const l of lines.value) {
      if (l.op === 'add') add++;
      else if (l.op === 'del') del++;
    }
    return { add, del };
  });

  const rows = computed<Row[]>(() => {
    const ls = lines.value;
    const plain = (l: DiffLine, i: number): Row => ({ key: `l${i}`, fold: false, line: l });
    if (!onlyChanges.value) return ls.map(plain);

    const keep = new Uint8Array(ls.length);
    ls.forEach((l, i) => {
      if (l.op === 'same') return;
      const from = Math.max(0, i - props.context);
      const to = Math.min(ls.length - 1, i + props.context);
      for (let k = from; k <= to; k++) keep[k] = 1;
    });

    const out: Row[] = [];
    let i = 0;
    while (i < ls.length) {
      if (keep[i]) {
        out.push(plain(ls[i], i));
        i++;
        continue;
      }
      const start = i;
      while (i < ls.length && !keep[i]) i++;
      const count = i - start;
      if (count <= 1 || expanded.value.has(start)) {
        for (let k = start; k < i; k++) out.push(plain(ls[k], k));
      } else {
        out.push({ key: `f${start}`, fold: true, start, count });
      }
    }
    return out;
  });

  function expand(start: number) {
    expanded.value.add(start);
  }
</script>

<style scoped>
  .diff-view {
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    background: var(--bg-card);
  }

  .diff-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px 12px;
    padding: 6px 10px;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-card-alt);
    font-size: 12px;
  }

  .diff-stat {
    font-family: Consolas, Monaco, monospace;
    font-weight: 700;
  }

  .diff-stat.add {
    color: var(--hue-green-text);
  }

  .diff-stat.del {
    color: var(--hue-red-text);
  }

  .diff-labels {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    color: var(--text-secondary);
  }

  .lbl {
    padding: 0 6px;
    border-radius: 4px;
    line-height: 20px;
    white-space: nowrap;
  }

  .lbl.del {
    background: rgba(var(--hue-red-rgb), 0.12);
    color: var(--hue-red-text);
  }

  .lbl.add {
    background: rgba(var(--hue-green-rgb), 0.12);
    color: var(--hue-green-text);
  }

  .arrow {
    color: var(--text-muted);
  }

  .grow {
    flex: 1;
  }

  .diff-note {
    padding: 6px 10px;
    border-bottom: 1px solid var(--border-color);
    color: var(--text-secondary);
    font-size: 12px;
  }

  .diff-body {
    flex: 1;
    min-height: 0;
    overflow: auto;
  }

  .diff-empty {
    padding: 24px;
    color: var(--text-muted);
    text-align: center;
  }

  .diff-table {
    width: 100%;
    border-collapse: collapse;
    font-family: Consolas, Monaco, monospace;
    font-size: 12.5px;
    line-height: 20px;
  }

  .diff-table td {
    padding: 0 8px;
    vertical-align: top;
  }

  .no {
    width: 1%;
    min-width: 40px;
    color: var(--text-muted);
    text-align: right;
    white-space: nowrap;
    user-select: none;
  }

  .sign {
    width: 1%;
    padding: 0 4px !important;
    font-weight: 700;
    text-align: center;
    user-select: none;
  }

  .code {
    color: var(--text-primary);
    white-space: pre-wrap;
    word-break: break-all;
  }

  tr.add {
    background: rgba(var(--hue-green-rgb), 0.12);
  }

  tr.add .sign {
    color: var(--hue-green-text);
  }

  tr.del {
    background: rgba(var(--hue-red-rgb), 0.12);
  }

  tr.del .sign {
    color: var(--hue-red-text);
  }

  tr.fold td {
    padding: 2px 12px;
    background: rgba(var(--hue-blue-rgb), 0.06);
    color: var(--hue-blue-text);
    cursor: pointer;
  }

  tr.fold:hover td {
    background: rgba(var(--hue-blue-rgb), 0.12);
  }
</style>
