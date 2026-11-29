<template>
  <a-popover
    :title="title"
    trigger="click"
    :placement="placement"
    overlay-class-name="app-help-pop"
  >
    <template #content>
      <div class="app-help-pop__body">
        <slot></slot>
      </div>
    </template>
    <a-button size="small" type="text" class="app-help-btn" :title="title">
      <QuestionCircleOutlined />
    </a-button>
  </a-popover>
</template>

<script lang="ts" setup>
  import { QuestionCircleOutlined } from '@ant-design/icons-vue';

  withDefaults(defineProps<{ title?: string; placement?: 'bottomRight' | 'bottomLeft' | 'bottom' }>(), {
    title: '使用说明',
    placement: 'bottomRight',
  });
</script>

<style lang="less" scoped>
  .app-help-btn {
    color: var(--text-secondary);

    &:hover {
      color: var(--accent);
    }
  }
</style>

<!-- 弹出层挂在 body 下，插槽内容用全局类名设置样式 -->
<style lang="less">
  .app-help-pop {
    max-width: 560px;

    .app-help-pop__body {
      display: flex;
      flex-direction: column;
      gap: 4px;
      color: var(--text-primary);
      font-size: 12px;
      line-height: 1.7;
    }

    .tips-item {
      position: relative;
      padding-left: 12px;

      &::before {
        content: '';
        position: absolute;
        top: 9px;
        left: 2px;
        width: 4px;
        height: 4px;
        border-radius: 50%;
        background: var(--hue-blue);
      }
    }

    code {
      font-size: 12px;
      word-break: break-all;
    }
  }
</style>
