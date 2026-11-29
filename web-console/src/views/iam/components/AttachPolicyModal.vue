<template>
  <a-modal
    :open="open"
    :title="t('yu.iam.policies.attachTitle', { name: policyName })"
    :confirm-loading="saving"
    :ok-text="t('yu.iam.policies.attach')"
    :cancel-text="t('yu.common.cancel')"
    :ok-button-props="{ disabled: !selected.length }"
    destroy-on-close
    @ok="submit"
    @cancel="emit('close')"
  >
    <a-form layout="vertical" class="pt-2">
      <a-form-item :label="t('yu.iam.policies.targetType')">
        <a-radio-group v-model:value="targetType" button-style="solid" @change="selected = []">
          <a-radio-button value="user">{{ t('yu.iam.policies.user') }}</a-radio-button>
          <a-radio-button value="group">{{ t('yu.iam.policies.group') }}</a-radio-button>
        </a-radio-group>
      </a-form-item>
      <a-form-item :label="t('yu.iam.policies.targets')">
        <a-select v-model:value="selected" mode="multiple" :options="options" allow-clear />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { attachPolicy, listGroups, listUsers } from '@/api/yu';
  import { useIamActions } from '../state';

  const props = defineProps<{ open: boolean; policyName: string }>();
  const emit = defineEmits<{ close: [] }>();
  const { t, run } = useIamActions();

  const targetType = ref<'user' | 'group'>('user');
  const selected = ref<string[]>([]);
  const users = ref<string[]>([]);
  const groups = ref<string[]>([]);
  const saving = ref(false);

  const options = computed(() =>
    (targetType.value === 'user' ? users.value : groups.value).map((v) => ({ label: v, value: v })),
  );

  watch(
    () => props.open,
    async (open) => {
      if (!open) return;
      targetType.value = 'user';
      selected.value = [];
      await run(async () => {
        const [us, gs] = await Promise.all([listUsers(), listGroups()]);
        users.value = us.map((u) => u.accessKey).sort();
        groups.value = gs.map((g) => g.name).sort();
      });
    },
  );

  async function submit() {
    saving.value = true;
    const ok = await run(async () => {
      for (const name of selected.value) {
        await attachPolicy([props.policyName], targetType.value === 'user' ? { user: name } : { group: name });
      }
    }, t('yu.iam.policies.attached'));
    saving.value = false;
    if (ok) emit('close');
  }
</script>
