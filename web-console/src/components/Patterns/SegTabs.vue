<template>
  <div class="seg-tabs" :class="`seg-${size}`" role="tablist">
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      role="tab"
      class="seg-item"
      :class="{ 'is-active': o.value === value }"
      :aria-selected="o.value === value"
      :title="o.title"
      @click="o.value !== value && emit('update:value', o.value)"
    >
      <span v-if="o.dot" class="seg-dot" :class="o.dot"></span>
      <component :is="o.icon" v-if="o.icon" class="seg-icon" />
      <span>{{ o.label }}</span>
      <span v-if="o.count !== undefined" class="seg-count">{{ o.count }}</span>
      <span v-if="o.badge" class="seg-badge">{{ o.badge }}</span>
    </button>
  </div>
</template>

<script lang="ts" setup>
  import type { Component } from 'vue';

  export interface SegOption {
    value: string;
    label: string;
    icon?: Component;
    /** 跟在文字后的计数 */
    count?: number;
    /** 醒目提示（如「2 运行中」） */
    badge?: string;
    /** 文字前的状态点 */
    dot?: 'ok' | 'warn' | 'bad' | 'run' | 'idle';
    title?: string;
  }

  withDefaults(defineProps<{ value: string; options: SegOption[]; size?: 'small' | 'default' }>(), {
    size: 'default',
  });
  const emit = defineEmits<{ 'update:value': [value: string] }>();
</script>

<style lang="less" scoped>
  // 分段切换：中性底槽 + 选中项浮起（卡片底色、轻阴影、强调色图标），和中心页标签同一套语言
  .seg-tabs {
    display: inline-flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 2px;
    padding: 3px;
    border-radius: 9px;
    background: rgba(var(--fg-rgb), 0.06);
  }

  .seg-item {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 12px;
    transition:
      color 150ms ease-out,
      background-color 150ms ease-out,
      box-shadow 150ms ease-out;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    font-size: 13px;
    line-height: 20px;
    white-space: nowrap;
    cursor: pointer;

    &:hover:not(.is-active) {
      color: var(--text-primary);
    }

    &:focus-visible {
      outline: 2px solid rgba(var(--accent-rgb), 0.5);
      outline-offset: 1px;
    }

    &.is-active {
      background: var(--bg-card);
      box-shadow:
        0 1px 2px rgba(0, 0, 0, 0.1),
        0 0 0 1px rgba(var(--fg-rgb), 0.06);
      color: var(--text-primary);
      font-weight: 600;

      .seg-icon {
        color: var(--accent);
      }

      .seg-count {
        background: rgba(var(--accent-rgb), 0.14);
        color: var(--accent);
      }
    }
  }

  .seg-small .seg-item {
    padding: 3px 10px;
    font-size: 12px;
  }

  .seg-icon {
    color: var(--text-muted);
  }

  .seg-count {
    min-width: 18px;
    padding: 0 5px;
    border-radius: 9px;
    background: rgba(var(--fg-rgb), 0.08);
    color: var(--text-muted);
    font-size: 11px;
    font-variant-numeric: tabular-nums;
    font-weight: 600;
    line-height: 16px;
    text-align: center;
  }

  .seg-badge {
    padding: 0 6px;
    border-radius: 9px;
    background: rgba(var(--hue-orange-rgb), 0.16);
    color: var(--hue-orange-text);
    font-size: 11px;
    font-weight: 600;
    line-height: 16px;
  }

  .seg-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--text-muted);

    &.ok {
      background: var(--hue-green);
    }

    &.warn {
      background: var(--hue-orange);
    }

    &.bad {
      background: var(--hue-red);
    }

    &.run {
      background: var(--hue-blue);
    }
  }

  // 绯红：和中心页标签一致，不填底，选中项强调色字 + 2px 下划线
  html[data-app-theme='crimson'] .seg-tabs {
    gap: 4px;
    padding: 0;
    border-bottom: 1px solid var(--border-color);
    border-radius: 0;
    background: transparent;

    .seg-item {
      border-radius: 0;
      box-shadow: none;
    }

    .seg-item.is-active {
      background: transparent;
      box-shadow: inset 0 -2px 0 var(--accent);
      color: var(--accent);
    }
  }

  // 水墨：方角，选中项像压在纸上的一块浅墨
  html[data-app-theme='ink'] .seg-tabs {
    border-radius: 3px;

    .seg-item {
      border-radius: 2px;
    }
  }
</style>
