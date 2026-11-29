<template>
  <div class="yu-setup">
    <div class="setup-bg" aria-hidden="true"></div>
    <div class="setup-locale">
      <AppLocalePicker :reload="false" />
    </div>

    <div class="setup-card">
      <div class="setup-head">
        <div class="setup-brand">MinIO Yu</div>
        <div class="setup-title">{{ t('yu.setup.title') }}</div>
        <div class="setup-sub">{{ t('yu.setup.subtitle') }}</div>
      </div>

      <a-spin v-if="!defaults && !loadError" class="setup-loading" />
      <a-alert v-else-if="loadError" type="error" show-icon :message="loadError" />
      <a-alert
        v-else-if="defaults && !defaults.home_writable"
        type="error"
        show-icon
        :message="t('yu.setup.homeNotWritable')"
        :description="defaults.home"
      />

      <template v-else-if="phase === 'form'">
        <a-steps :current="step" size="small" class="setup-steps" :items="stepItems" />

        <a-form
          ref="formRef"
          layout="vertical"
          :model="form"
          :rules="rules"
          class="setup-form"
          @keypress.enter.prevent="next"
        >
          <div v-show="step === 0">
            <a-form-item name="user" :label="t('yu.setup.user')" v-bind="serverError('user')">
              <a-input v-model:value="form.user" autocomplete="username" />
            </a-form-item>
            <a-form-item
              name="password"
              :label="t('yu.setup.password')"
              :extra="t('yu.setup.passwordHint')"
              v-bind="serverError('password')"
            >
              <a-input-password v-model:value="form.password" autocomplete="new-password" />
            </a-form-item>
            <a-form-item name="confirm" :label="t('yu.setup.confirm')">
              <a-input-password v-model:value="form.confirm" autocomplete="new-password" />
            </a-form-item>
          </div>

          <div v-show="step === 1">
            <a-form-item
              name="volumes"
              :label="t('yu.setup.volumes')"
              :extra="t('yu.setup.volumesHint', { home: defaults?.home })"
              v-bind="serverError('volumes')"
            >
              <a-input v-model:value="form.volumes" />
            </a-form-item>
            <div class="setup-row">
              <a-form-item
                name="web_port"
                :label="t('yu.setup.webPort')"
                :extra="t('yu.setup.webPortHint')"
                v-bind="serverError('web_port')"
              >
                <a-input-number
                  v-model:value="form.web_port"
                  :min="1"
                  :max="65535"
                  class="w-full"
                />
              </a-form-item>
              <a-form-item
                name="s3_port"
                :label="t('yu.setup.s3Port')"
                :extra="t('yu.setup.s3PortHint')"
                v-bind="serverError('s3_port')"
              >
                <a-input-number v-model:value="form.s3_port" :min="1" :max="65535" class="w-full" />
              </a-form-item>
            </div>
            <a-form-item class="setup-check">
              <a-checkbox v-model:checked="form.lan">{{ t('yu.setup.lan') }}</a-checkbox>
              <div class="setup-hint">
                {{
                  form.lan && defaults?.lan_ip
                    ? t('yu.setup.lanOn', { url: lanURL })
                    : t('yu.setup.lanOff')
                }}
              </div>
            </a-form-item>
            <a-form-item v-if="defaults?.service_supported" class="setup-check">
              <a-checkbox v-model:checked="form.autostart">{{
                t('yu.setup.autostart')
              }}</a-checkbox>
              <div class="setup-hint">{{ t('yu.setup.autostartHint') }}</div>
            </a-form-item>
          </div>

          <dl v-show="step === 2" class="setup-summary">
            <dt>{{ t('yu.setup.user') }}</dt>
            <dd class="mono">{{ form.user }}</dd>
            <dt>{{ t('yu.setup.volumes') }}</dt>
            <dd class="mono">{{ form.volumes }}</dd>
            <dt>{{ t('yu.setup.webURL') }}</dt>
            <dd class="mono">{{ localURL(form.web_port) }}</dd>
            <template v-if="form.lan && defaults?.lan_ip">
              <dt>{{ t('yu.setup.lanURL') }}</dt>
              <dd class="mono">{{ lanURL }}</dd>
            </template>
            <dt>{{ t('yu.setup.s3URL') }}</dt>
            <dd class="mono">{{ localURL(form.s3_port) }}</dd>
            <template v-if="defaults?.service_supported">
              <dt>{{ t('yu.setup.autostart') }}</dt>
              <dd>{{ form.autostart ? t('yu.setup.yes') : t('yu.setup.no') }}</dd>
            </template>
          </dl>
        </a-form>

        <a-alert
          v-if="submitError"
          type="error"
          show-icon
          :message="submitError"
          class="setup-error"
        />
        <a-alert
          v-if="step === 2 && form.autostart"
          type="info"
          show-icon
          :message="t('yu.setup.uacNotice')"
          class="setup-error"
        />

        <div class="setup-actions">
          <a-button v-if="step > 0" :disabled="submitting" @click="step--">
            {{ t('yu.setup.prev') }}
          </a-button>
          <span class="grow"></span>
          <a-button type="primary" :loading="submitting" @click="next">
            {{ step < 2 ? t('yu.setup.next') : t('yu.setup.finish') }}
          </a-button>
        </div>
      </template>

      <div v-else class="setup-progress">
        <div class="progress-icon" :class="phase">
          <CheckCircleFilled v-if="phase === 'ready'" />
          <WarningFilled v-else-if="phase === 'timeout'" />
          <LoadingOutlined v-else />
        </div>
        <div class="progress-title">{{ progressTitle }}</div>
        <div class="progress-desc">{{ progressDesc }}</div>
        <a-alert
          v-if="switchError"
          type="warning"
          show-icon
          :message="switchError"
          class="setup-error"
        />
        <a-alert
          v-if="minioFailed"
          type="warning"
          show-icon
          :message="t('yu.setup.minioFailed')"
          class="setup-error"
        />
        <a-button
          v-if="phase === 'ready' || phase === 'timeout'"
          type="primary"
          size="large"
          class="progress-btn"
          @click="goLogin"
        >
          {{ t('yu.setup.goLogin') }}
        </a-button>
        <div v-if="phase === 'timeout'" class="progress-link mono">{{ targetURL }}</div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue';
  import type { FormInstance } from 'ant-design-vue';
  import type { Rule } from 'ant-design-vue/es/form';
  import { CheckCircleFilled, LoadingOutlined, WarningFilled } from '@ant-design/icons-vue';
  import { AppLocalePicker } from '@/components/Application';
  import { useI18n } from '@/hooks/web/useI18n';
  import { errMsg } from '@/api/http';
  import {
    getSetupDefaults,
    launcherError,
    pingOrigin,
    postSetup,
    type SetupDefaults,
  } from '@/api/launcher';

  defineOptions({ name: 'Setup' });

  type Phase = 'form' | 'starting' | 'switching' | 'ready' | 'timeout';

  const { t } = useI18n();

  const defaults = ref<SetupDefaults>();
  const loadError = ref('');
  const step = ref(0);
  const phase = ref<Phase>('form');
  const submitting = ref(false);
  const submitError = ref('');
  const switchError = ref('');
  const minioFailed = ref(false);
  const targetURL = ref('');
  const formRef = ref<FormInstance>();
  const fieldErrors = reactive<Record<string, string>>({});

  const form = reactive({
    user: 'admin',
    password: '',
    confirm: '',
    volumes: './data',
    web_port: 9001,
    s3_port: 9000,
    lan: true,
    autostart: false,
  });

  const STEP_FIELDS = [
    ['user', 'password', 'confirm'],
    ['volumes', 'web_port', 's3_port'],
  ];
  const FIELD_STEP: Record<string, number> = {
    user: 0,
    password: 0,
    volumes: 1,
    web_port: 1,
    s3_port: 1,
  };

  const stepItems = computed(() => [
    { title: t('yu.setup.stepAccount') },
    { title: t('yu.setup.stepStorage') },
    { title: t('yu.setup.stepConfirm') },
  ]);

  function checkPort(v: number) {
    if (!Number.isInteger(v) || v < 1 || v > 65535) throw t('yu.setup.errPort');
  }

  // 与服务端 config.ValidateUser / ValidatePassword 一致
  const rules = computed<Record<string, Rule[]>>(() => ({
    user: [
      {
        validator: async (_r, v: string) => {
          if (!v) throw t('yu.setup.errUserRequired');
          if (v.length < 3) throw t('yu.setup.errUserShort');
          if (/[\s"'=]/.test(v)) throw t('yu.setup.errUserChars');
        },
      },
    ],
    password: [
      {
        validator: async (_r, v: string) => {
          if (!v || v.length < 8 || v.length > 40) throw t('yu.setup.errPasswordLen');
          if (/[\s"']/.test(v)) throw t('yu.setup.errPasswordChars');
        },
      },
    ],
    confirm: [
      {
        validator: async (_r, v: string) => {
          if (v !== form.password) throw t('yu.setup.errConfirm');
        },
      },
    ],
    volumes: [
      {
        validator: async (_r, v: string) => {
          if (!v?.trim()) throw t('yu.setup.errVolumesRequired');
          if (/[{}]|:\/\//.test(v)) throw t('yu.setup.errVolumesSingle');
        },
      },
    ],
    web_port: [{ validator: async (_r, v: number) => checkPort(v) }],
    s3_port: [
      {
        validator: async (_r, v: number) => {
          checkPort(v);
          if (v === form.web_port) throw t('yu.setup.errSamePort');
        },
      },
    ],
  }));

  // 服务端返回的字段错误（端口被占用、目录不可写等），改动表单后清除
  function serverError(name: string) {
    return fieldErrors[name] ? { validateStatus: 'error' as const, help: fieldErrors[name] } : {};
  }
  watch(form, () => {
    for (const k of Object.keys(fieldErrors)) delete fieldErrors[k];
    submitError.value = '';
  });

  const host = location.hostname.includes(':') ? `[${location.hostname}]` : location.hostname;
  const localURL = (port: number) => `${location.protocol}//${host}:${port}`;
  const lanURL = computed(() => `http://${defaults.value?.lan_ip}:${form.web_port}`);

  const progressTitle = computed(() => {
    switch (phase.value) {
      case 'switching':
        return t('yu.setup.switching');
      case 'ready':
        return t('yu.setup.ready');
      case 'timeout':
        return t('yu.setup.timeout');
      default:
        return t('yu.setup.starting');
    }
  });
  const progressDesc = computed(() => {
    switch (phase.value) {
      case 'switching':
        return t('yu.setup.switchingDesc');
      case 'ready':
        return switchError.value || minioFailed.value ? '' : t('yu.setup.readyDesc');
      case 'timeout':
        return t('yu.setup.timeoutDesc');
      default:
        return t('yu.setup.startingDesc');
    }
  });

  async function next() {
    if (submitting.value) return;
    submitError.value = '';
    if (step.value < 2) {
      try {
        await formRef.value?.validateFields(STEP_FIELDS[step.value]);
      } catch {
        return;
      }
      step.value++;
      return;
    }
    await submit();
  }

  async function submit() {
    submitting.value = true;
    try {
      const res = await postSetup({
        user: form.user.trim(),
        password: form.password,
        volumes: form.volumes.trim(),
        web_port: form.web_port,
        s3_port: form.s3_port,
        lan: form.lan,
        autostart: form.autostart && !!defaults.value?.service_supported,
      });
      switchError.value = res.switch_error || '';
      // 开发时页面由 Vite 提供，始终留在当前地址
      const origin = import.meta.env.DEV ? location.origin : localURL(res.web_port);
      targetURL.value = `${origin}/#/login`;
      phase.value = res.switching ? 'switching' : 'starting';
      waitReady(origin, res.switching);
    } catch (err) {
      const e = launcherError(err);
      if (e?.code === 'initialized') {
        location.reload();
        return;
      }
      if (e?.field && FIELD_STEP[e.field] !== undefined) {
        step.value = FIELD_STEP[e.field];
        fieldErrors[e.field] = e.error;
      } else {
        submitError.value = e?.error || errMsg(err);
      }
    } finally {
      submitting.value = false;
    }
  }

  let stopped = false;
  onUnmounted(() => (stopped = true));
  const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

  // 等新地址上的启动器就绪且 minio 运行；开启自启时还要等系统服务接管
  async function waitReady(origin: string, switching: boolean) {
    const deadline = Date.now() + (switching ? 180_000 : 90_000);
    await sleep(800);
    while (!stopped && Date.now() < deadline) {
      const p = await pingOrigin(origin);
      if (p?.initialized) {
        if (switching && p.mode !== 'service' && !p.switching) {
          switchError.value ||= t('yu.setup.switchFailed');
          switching = false;
        }
        if (!switching || p.mode === 'service') {
          if (p.minio === 'running') return finish();
          if (p.minio === 'failed') {
            minioFailed.value = true;
            return finish();
          }
        }
      }
      await sleep(1000);
    }
    if (!stopped) phase.value = 'timeout';
  }

  function goLogin() {
    const url = new URL(targetURL.value);
    if (url.origin !== location.origin) {
      location.assign(url.href);
      return;
    }
    // 只差 # 时 assign 不会重新加载，路由守卫缓存的还是初始化前的状态，会把登录页挡回向导
    history.replaceState(null, '', url.href);
    location.reload();
  }

  function finish() {
    phase.value = 'ready';
    if (!switchError.value && !minioFailed.value) {
      setTimeout(() => !stopped && goLogin(), 1500);
    }
  }

  onMounted(async () => {
    try {
      const d = await getSetupDefaults();
      defaults.value = d;
      Object.assign(form, {
        user: d.user || 'admin',
        volumes: d.volumes || './data',
        web_port: d.web_port,
        s3_port: d.s3_port,
        lan: d.lan,
        autostart: d.service_supported && d.autostart,
      });
    } catch (err) {
      loadError.value = launcherError(err)?.error || errMsg(err);
    }
  });
</script>

<style lang="less" scoped>
  .yu-setup {
    display: flex;
    position: relative;
    align-items: center;
    justify-content: center;
    min-height: 100%;
    padding: 48px 16px;
    overflow: auto;
    background: var(--bg-page);
  }

  .setup-bg {
    position: fixed;
    z-index: 0;
    inset: 0;
    background:
      radial-gradient(ellipse at 50% 30%, rgba(var(--accent-rgb), 0.12), transparent 60%),
      repeating-linear-gradient(0deg, rgba(var(--accent-rgb), 0.045) 0 1px, transparent 1px 40px),
      repeating-linear-gradient(90deg, rgba(var(--accent-rgb), 0.045) 0 1px, transparent 1px 40px);
    pointer-events: none;
  }

  .setup-locale {
    position: absolute;
    z-index: 2;
    top: 20px;
    right: 24px;
    padding: 4px 10px;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    background: var(--bg-card);
    color: var(--text-primary);
  }

  .setup-card {
    position: relative;
    z-index: 1;
    width: 560px;
    max-width: 100%;
    padding: 36px 44px 32px;
    border: 1px solid rgba(var(--accent-rgb), 0.22);
    border-radius: 16px;
    background: color-mix(in srgb, var(--bg-card) 88%, transparent);
    box-shadow: 0 12px 40px rgba(var(--accent-rgb), 0.12);
    backdrop-filter: blur(16px) saturate(1.4);

    @media (max-width: 576px) {
      padding: 28px 20px 24px;
    }
  }

  .setup-head {
    margin-bottom: 24px;
    text-align: center;
  }

  .setup-brand {
    background: linear-gradient(
      135deg,
      rgba(var(--accent-rgb), 0.7),
      var(--accent) 55%,
      var(--hue-blue)
    );
    background-clip: text;
    font-family: Orbitron, 'Arial Black', sans-serif;
    font-size: 30px;
    font-weight: 700;
    letter-spacing: 4px;
    -webkit-text-fill-color: transparent;
  }

  .setup-title {
    margin-top: 8px;
    color: var(--text-primary);
    font-family: var(--font-heading);
    font-size: 20px;
    font-weight: 600;
  }

  .setup-sub {
    margin-top: 4px;
    color: var(--text-secondary);
    font-size: 13px;
  }

  .setup-loading {
    display: block;
    margin: 40px auto;
  }

  .setup-steps {
    margin-bottom: 24px;
  }

  .setup-form {
    min-height: 260px;
  }

  .setup-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 16px;

    @media (max-width: 576px) {
      grid-template-columns: 1fr;
    }
  }

  .setup-check {
    margin-bottom: 12px;
  }

  .setup-hint {
    margin: 2px 0 0 24px;
    color: var(--text-muted);
    font-size: 12px;
  }

  .setup-summary {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr);
    gap: 10px 20px;
    margin: 0;
    padding: 16px 20px;
    border: 1px solid var(--border-color);
    border-radius: 10px;
    background: var(--bg-card-alt);

    dt {
      color: var(--text-secondary);
    }

    dd {
      margin: 0;
      color: var(--text-primary);
      word-break: break-all;
    }
  }

  .setup-error {
    margin-top: 12px;
  }

  .setup-actions {
    display: flex;
    gap: 12px;
    margin-top: 24px;
  }

  .grow {
    flex: 1;
  }

  .setup-progress {
    padding: 16px 0 4px;
    text-align: center;
  }

  .progress-icon {
    color: var(--accent);
    font-size: 48px;

    &.ready {
      color: var(--hue-green);
    }

    &.timeout {
      color: var(--hue-orange);
    }
  }

  .progress-title {
    margin-top: 12px;
    color: var(--text-primary);
    font-size: 18px;
    font-weight: 600;
  }

  .progress-desc {
    margin-top: 6px;
    color: var(--text-secondary);
  }

  .progress-btn {
    margin-top: 24px;
  }

  .progress-link {
    margin-top: 8px;
    color: var(--text-muted);
    font-size: 12px;
  }

  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }

  html[data-app-theme='ink'] .setup-card {
    border-radius: 4px;
  }
</style>
