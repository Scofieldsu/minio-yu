<template>
  <div v-if="dirty || saving" class="save-bar">
    <span class="save-bar__dot"></span>
    <span class="save-bar__text">{{ text || (count ? `${count} 处未保存` : '有未保存的修改') }}</span>
    <slot name="extra"></slot>
    <span class="save-bar__grow"></span>
    <a-button v-if="discardable" :disabled="saving" @click="emit('discard')">放弃</a-button>
    <a-button type="primary" :loading="saving" @click="emit('save')">{{ saveText }}</a-button>
  </div>
</template>

<script lang="ts" setup>
  withDefaults(
    defineProps<{
      dirty: boolean;
      saving?: boolean;
      count?: number;
      text?: string;
      saveText?: string;
      discardable?: boolean;
    }>(),
    { saving: false, count: 0, text: '', saveText: '保存', discardable: true },
  );
  const emit = defineEmits<{ save: []; discard: [] }>();
</script>

<style scoped>
  .save-bar {
    position: sticky;
    bottom: 0;
    z-index: 5;
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 16px;
    padding: 10px 16px;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    background: var(--bg-card);
    box-shadow: 0 -4px 16px rgba(var(--fg-rgb), 0.06);
  }

  .save-bar__dot {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--hue-orange);
  }

  .save-bar__text {
    color: var(--text-primary);
    font-weight: 600;
  }

  .save-bar__grow {
    flex: 1;
  }
</style>
