<template>
  <a-modal
    :open="open"
    :title="title"
    :width="760"
    :confirm-loading="saving"
    :ok-text="mode === 'create' ? t('yu.common.create') : t('yu.common.save')"
    :cancel-text="t('yu.common.cancel')"
    :ok-button-props="{ disabled: !name.trim() || !!jsonError }"
    :footer="readonly ? null : undefined"
    destroy-on-close
    @ok="submit"
    @cancel="emit('close')"
  >
    <a-form layout="vertical" class="pt-2">
      <a-form-item :label="t('yu.iam.policies.name')" required>
        <a-input v-model:value="name" :disabled="mode !== 'create'" autocomplete="off" />
      </a-form-item>
      <a-form-item v-if="!readonly" :label="t('yu.iam.policies.templateBucket')">
        <div class="tpl-row">
          <a-input v-model:value="bucket" placeholder="my-bucket" />
          <a-select
            :value="undefined"
            :placeholder="t('yu.iam.policies.fromTemplate')"
            :options="templateOptions"
            style="width: 200px"
            @change="applyTemplate"
          />
        </div>
      </a-form-item>
      <a-form-item
        :label="t('yu.iam.policies.document')"
        :validate-status="jsonError ? 'error' : ''"
        :help="jsonError ? t('yu.iam.policies.invalidJson', { msg: jsonError }) : ''"
      >
        <a-textarea v-model:value="doc" :rows="16" :readonly="readonly" spellcheck="false" class="mono doc" />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { savePolicy } from '@/api/yu';
  import type { PolicyInfo } from '@/api/types';
  import { useIamActions } from '../state';
  import { POLICY_TEMPLATES, formatPolicy, renderTemplate } from '../templates';

  const props = defineProps<{ open: boolean; mode: 'create' | 'edit' | 'view'; policy?: PolicyInfo | null }>();
  const emit = defineEmits<{ close: []; saved: [] }>();
  const { t, run } = useIamActions();

  const name = ref('');
  const doc = ref('');
  const bucket = ref('');
  const saving = ref(false);
  const readonly = computed(() => props.mode === 'view');

  const title = computed(() =>
    props.mode === 'create'
      ? t('yu.iam.policies.create')
      : `${t(props.mode === 'view' ? 'yu.iam.policies.view' : 'yu.iam.policies.edit')}: ${props.policy?.name}`,
  );

  const templateOptions = computed(() =>
    Object.keys(POLICY_TEMPLATES).map((k) => ({ value: k, label: t(`yu.iam.policies.tpl.${k}`) })),
  );

  const jsonError = computed(() => {
    try {
      JSON.parse(doc.value);
      return '';
    } catch (e) {
      return (e as Error).message;
    }
  });

  watch(
    () => props.open,
    (open) => {
      if (!open) return;
      name.value = props.policy?.name ?? '';
      doc.value = formatPolicy(props.policy?.policy);
      bucket.value = '';
    },
  );

  function applyTemplate(key: string) {
    doc.value = renderTemplate(key, bucket.value.trim());
  }

  async function submit() {
    saving.value = true;
    const ok = await run(
      () => savePolicy(name.value.trim(), JSON.parse(doc.value), props.mode === 'create'),
      t('yu.common.saved'),
    );
    saving.value = false;
    if (ok) {
      emit('saved');
      emit('close');
    }
  }
</script>

<style lang="less" scoped>
  .tpl-row {
    display: flex;
    gap: 8px;
  }

  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }

  .doc {
    font-size: 12px;
  }
</style>
