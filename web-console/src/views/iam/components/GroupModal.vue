<template>
  <a-modal
    :open="open"
    :title="group ? `${t('yu.iam.groups.edit')}: ${group.name}` : t('yu.iam.groups.create')"
    :confirm-loading="saving"
    :ok-text="group ? t('yu.common.save') : t('yu.common.create')"
    :cancel-text="t('yu.common.cancel')"
    :ok-button-props="{ disabled: !group && !name.trim() }"
    destroy-on-close
    @ok="submit"
    @cancel="emit('close')"
  >
    <a-form layout="vertical" class="pt-2">
      <a-form-item v-if="!group" :label="t('yu.iam.groups.name')" required>
        <a-input v-model:value="name" autocomplete="off" />
      </a-form-item>
      <a-form-item v-else>
        <a-switch v-model:checked="enabled" />
        <span class="ml-2">{{ t('yu.iam.groups.enabled') }}</span>
      </a-form-item>
      <a-form-item :label="t('yu.iam.groups.members')">
        <a-select v-model:value="members" mode="multiple" :options="userOptions" allow-clear />
      </a-form-item>
      <a-form-item :label="t('yu.iam.groups.policy')">
        <a-select v-model:value="policies" mode="multiple" :options="policyOptions" allow-clear />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import {
    attachPolicy,
    createGroup,
    detachPolicy,
    listPolicies,
    listUsers,
    setGroupStatus,
    updateGroupMembers,
  } from '@/api/yu';
  import type { GroupInfo } from '@/api/types';
  import { useIamActions } from '../state';
  import { splitPolicies } from '../templates';

  const props = defineProps<{ open: boolean; group?: GroupInfo | null }>();
  const emit = defineEmits<{ close: []; saved: [] }>();
  const { t, run } = useIamActions();

  const name = ref('');
  const enabled = ref(true);
  const members = ref<string[]>([]);
  const policies = ref<string[]>([]);
  const users = ref<string[]>([]);
  const allPolicies = ref<string[]>([]);
  const saving = ref(false);

  const userOptions = computed(() => users.value.map((u) => ({ label: u, value: u })));
  const policyOptions = computed(() => allPolicies.value.map((p) => ({ label: p, value: p })));

  watch(
    () => props.open,
    async (open) => {
      if (!open) return;
      name.value = '';
      enabled.value = props.group?.status !== 'disabled';
      members.value = [...(props.group?.members ?? [])];
      policies.value = splitPolicies(props.group?.policy);
      await run(async () => {
        const [us, ps] = await Promise.all([listUsers(), listPolicies()]);
        users.value = us.map((u) => u.accessKey).sort();
        allPolicies.value = ps.map((p) => p.name).sort();
      });
    },
  );

  const diff = (a: string[], b: string[]) => a.filter((x) => !b.includes(x));

  async function submit() {
    saving.value = true;
    const g = props.group;
    const ok = await run(async () => {
      if (!g) {
        const n = name.value.trim();
        await createGroup(n, members.value);
        if (policies.value.length) await attachPolicy(policies.value, { group: n });
        return;
      }
      const origMembers = g.members ?? [];
      const origPolicies = splitPolicies(g.policy);
      const add = diff(members.value, origMembers);
      const remove = diff(origMembers, members.value);
      if (add.length) await updateGroupMembers(g.name, add, false);
      if (remove.length) await updateGroupMembers(g.name, remove, true);
      const attach = diff(policies.value, origPolicies);
      const detach = diff(origPolicies, policies.value);
      if (attach.length) await attachPolicy(attach, { group: g.name });
      if (detach.length) await detachPolicy(detach, { group: g.name });
      if (enabled.value !== (g.status !== 'disabled')) {
        await setGroupStatus(g.name, enabled.value ? 'enabled' : 'disabled');
      }
    }, t('yu.common.saved'));
    saving.value = false;
    // 部分步骤失败时也刷新列表，避免显示过期数据
    emit('saved');
    if (ok) emit('close');
  }
</script>
