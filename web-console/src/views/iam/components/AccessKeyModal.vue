<template>
  <a-modal
    :open="open"
    :title="creds ? t('yu.iam.accessKeys.created') : t('yu.iam.accessKeys.create')"
    :confirm-loading="saving"
    :ok-text="creds ? t('yu.common.confirm') : t('yu.common.create')"
    :cancel-text="t('yu.common.cancel')"
    :cancel-button-props="creds ? { style: { display: 'none' } } : {}"
    :mask-closable="!creds"
    destroy-on-close
    @ok="creds ? emit('close') : submit()"
    @cancel="emit('close')"
  >
    <template v-if="creds">
      <a-alert type="warning" show-icon :message="t('yu.iam.accessKeys.saveSecret')" class="mb-4" />
      <div class="cred-label">Access Key</div>
      <div class="cred-row">
        <code class="cred-value">{{ creds.accessKey }}</code>
        <a-button @click="copy(creds.accessKey)"><CopyOutlined /></a-button>
      </div>
      <div class="cred-label">Secret Key</div>
      <div class="cred-row">
        <code class="cred-value">{{ creds.secretKey }}</code>
        <a-button @click="copy(creds.secretKey)"><CopyOutlined /></a-button>
      </div>
    </template>
    <a-form v-else layout="vertical" class="pt-2">
      <a-form-item :label="t('yu.iam.accessKeys.user')">
        <a-select v-model:value="user" :options="userOptions" />
      </a-form-item>
      <a-form-item :label="t('yu.iam.accessKeys.name')">
        <a-input v-model:value="name" :placeholder="t('yu.iam.accessKeys.namePlaceholder')" />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { CopyOutlined } from '@ant-design/icons-vue';
  import { createAccessKey } from '@/api/yu';
  import type { CreateAccessKeyResponse } from '@/api/types';
  import { copyText } from '@/utils/copyTextToClipboard';
  import { useIamActions } from '../state';

  const props = defineProps<{ open: boolean; users: string[]; defaultUser?: string }>();
  const emit = defineEmits<{ close: []; saved: [] }>();
  const { t, run } = useIamActions();

  const user = ref('');
  const name = ref('');
  const saving = ref(false);
  const creds = ref<CreateAccessKeyResponse | null>(null);

  const userOptions = computed(() => [
    { label: t('yu.iam.accessKeys.currentUser'), value: '' },
    ...props.users.map((u) => ({ label: u, value: u })),
  ]);

  watch(
    () => props.open,
    (open) => {
      if (!open) return;
      user.value = props.defaultUser ?? '';
      name.value = '';
      creds.value = null;
    },
  );

  async function submit() {
    saving.value = true;
    await run(async () => {
      creds.value = await createAccessKey({
        targetUser: user.value || undefined,
        name: name.value.trim() || undefined,
      });
      emit('saved');
    });
    saving.value = false;
  }

  function copy(text: string) {
    copyText(text, t('yu.common.copied'));
  }
</script>

<style lang="less" scoped>
  .cred-label {
    margin: 12px 0 4px;
    color: var(--text-secondary);
    font-size: var(--vben-font-size-sm);
  }

  .cred-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .cred-value {
    flex: 1;
    padding: 6px 10px;
    overflow-wrap: anywhere;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    background: var(--bg-hover);
    color: var(--text-primary);
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px;
  }
</style>
