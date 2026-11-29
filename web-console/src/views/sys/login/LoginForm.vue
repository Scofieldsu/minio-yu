<template>
  <Form
    class="login-form"
    :model="formData"
    :rules="getFormRules"
    ref="formRef"
    v-show="getShow"
    @keypress.enter="handleLogin"
  >
    <div class="login-head">
      <div class="login-title">{{ t('yu.login.title') }}</div>
      <div class="login-subtitle">{{ t('yu.login.subtitle') }}</div>
    </div>
    <FormItem name="account" class="form-item-space">
      <Input
        ref="accountRef"
        size="large"
        v-model:value="formData.account"
        :placeholder="t('yu.login.accessKey')"
        autocomplete="username"
        class="fix-auto-fill login-input"
        @change="loginError = ''"
      >
        <template #prefix><UserOutlined class="login-input-icon" /></template>
      </Input>
    </FormItem>
    <FormItem name="password" class="form-item-space">
      <InputPassword
        ref="passwordRef"
        size="large"
        v-model:value="formData.password"
        :placeholder="t('yu.login.secretKey')"
        autocomplete="current-password"
        class="login-input pass-dots"
        @change="loginError = ''"
        @keydown="syncCapsLock"
        @keyup="syncCapsLock"
        @blur="capsLock = false"
      >
        <template #prefix><LockOutlined class="login-input-icon" /></template>
      </InputPassword>
    </FormItem>

    <div v-if="capsLock || loginError" class="login-notes">
      <div v-if="loginError" class="login-note is-error" role="alert">
        <CloseCircleFilled />
        <span>{{ loginError }}</span>
      </div>
      <div v-if="capsLock" class="login-note is-warn">
        <ExclamationCircleFilled />
        <span>{{ t('yu.login.capsLock') }}</span>
      </div>
    </div>

    <FormItem class="form-item-space">
      <Button
        type="primary"
        size="large"
        block
        class="login-btn-glow"
        @click="handleLogin"
        :loading="loading"
      >
        {{ t('sys.login.loginButton') }}
      </Button>
    </FormItem>
  </Form>
</template>
<script lang="ts" setup>
  import { reactive, ref, unref, computed, nextTick, onMounted } from 'vue';

  import { Form, Input, Button } from 'ant-design-vue';
  import {
    CloseCircleFilled,
    ExclamationCircleFilled,
    LockOutlined,
    UserOutlined,
  } from '@ant-design/icons-vue';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useMessage } from '@/hooks/web/useMessage';

  import { useUserStore } from '@/store/modules/user';
  import { LoginStateEnum, useLoginState, useFormRules, useFormValid } from './useLogin';
  import { loadLastAccount, saveLastAccount } from '@/utils/loginCredentials';

  const FormItem = Form.Item;
  const InputPassword = Input.Password;
  const { t } = useI18n();
  const { notification } = useMessage();
  const userStore = useUserStore();

  const { getLoginState } = useLoginState();
  const { getFormRules } = useFormRules();

  const formRef = ref();
  const accountRef = ref();
  const passwordRef = ref();
  const loading = ref(false);
  const loginError = ref('');
  const capsLock = ref(false);

  const formData = reactive({
    account: loadLastAccount(),
    password: '',
  });

  const { validForm } = useFormValid(formRef);

  const getShow = computed(() => unref(getLoginState) === LoginStateEnum.LOGIN);

  function syncCapsLock(e: KeyboardEvent) {
    if (typeof e.getModifierState === 'function') capsLock.value = e.getModifierState('CapsLock');
  }

  function focusPassword(selectAll = false) {
    const el: HTMLInputElement | null = passwordRef.value?.$el?.querySelector?.('input') ?? null;
    el?.focus();
    if (selectAll) el?.select();
  }

  onMounted(() => {
    nextTick(() => (formData.account ? focusPassword() : accountRef.value?.focus()));
  });

  async function handleLogin() {
    const data = await validForm();
    if (!data) return;
    loginError.value = '';
    try {
      loading.value = true;
      const userInfo = await userStore.login({
        password: data.password,
        username: data.account,
        mode: 'none', //不要默认的错误提示
      });
      if (userInfo) {
        saveLastAccount(data.account);
        notification.success({
          message: t('sys.login.loginSuccessTitle'),
          description: `${t('sys.login.loginSuccessDesc')}: ${userInfo.realName}`,
          duration: 1,
        });
      }
    } catch (error) {
      loginError.value = (error as Error)?.message || t('sys.api.networkExceptionMsg');
      nextTick(() => focusPassword(true));
    } finally {
      loading.value = false;
    }
  }
</script>
