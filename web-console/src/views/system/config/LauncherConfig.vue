<template>
  <a-card class="theme-card">
    <template #title>
      <div class="hdr">
        <span class="sec-title tint-green"
          ><FileTextOutlined />{{ t('yu.launcherConfig.title') }}</span
        >
        <span v-if="view?.home" class="hdr-desc mono">{{ cfgPath }}</span>
      </div>
    </template>
    <template #extra>
      <a-button size="small" :disabled="saving" @click="reload"><ReloadOutlined /></a-button>
    </template>

    <a-spin :spinning="loading">
      <a-alert v-if="loadError" type="error" show-icon :message="loadError" />
      <a-form v-else-if="view" layout="vertical" :model="form" class="lc-form">
        <section class="lc-sec">
          <div class="lc-sec-title">{{ t('yu.launcherConfig.secNetwork') }}</div>
          <div class="lc-grid">
            <a-form-item
              v-bind="fieldError('web_port')"
              :extra="t('yu.launcherConfig.webPortHint')"
            >
              <template #label><FieldLabel name="web_port" /></template>
              <a-input-number v-model:value="form.web_port" :min="1" :max="65535" class="w-full" />
            </a-form-item>
            <a-form-item v-bind="fieldError('s3_port')" :extra="t('yu.launcherConfig.s3PortHint')">
              <template #label><FieldLabel name="s3_port" /></template>
              <a-input-number v-model:value="form.s3_port" :min="1" :max="65535" class="w-full" />
            </a-form-item>
            <a-form-item :extra="t('yu.launcherConfig.lanHint')">
              <template #label><FieldLabel name="lan" /></template>
              <a-switch v-model:checked="form.lan" />
            </a-form-item>
          </div>
        </section>

        <section class="lc-sec">
          <div class="lc-sec-title">{{ t('yu.launcherConfig.secStorage') }}</div>
          <div class="lc-grid">
            <a-form-item
              class="span-all"
              v-bind="fieldError('volumes')"
              :extra="t('yu.launcherConfig.volumesHint')"
            >
              <template #label><FieldLabel name="volumes" /></template>
              <a-input v-model:value="form.volumes" class="mono" />
            </a-form-item>
            <a-form-item v-bind="fieldError('trash_retention_days')">
              <template #label><FieldLabel name="trash_retention_days" /></template>
              <a-input-number
                v-model:value="form.trash_retention_days"
                :min="1"
                :max="3650"
                :addon-after="t('yu.launcherConfig.days')"
                class="w-full"
              />
            </a-form-item>
            <a-form-item v-bind="fieldError('audit_retention_days')">
              <template #label><FieldLabel name="audit_retention_days" /></template>
              <a-input-number
                v-model:value="form.audit_retention_days"
                :min="1"
                :max="3650"
                :addon-after="t('yu.launcherConfig.days')"
                class="w-full"
              />
            </a-form-item>
          </div>
        </section>

        <section class="lc-sec">
          <div class="lc-sec-title">{{ t('yu.launcherConfig.secLauncher') }}</div>
          <div class="lc-grid">
            <a-form-item :extra="t('yu.launcherConfig.autoRestartHint')">
              <template #label><FieldLabel name="auto_restart" /></template>
              <a-switch v-model:checked="form.auto_restart" />
            </a-form-item>
            <a-form-item :extra="t('yu.launcherConfig.openBrowserHint')">
              <template #label><FieldLabel name="open_browser" /></template>
              <a-switch v-model:checked="form.open_browser" />
            </a-form-item>
            <a-form-item
              v-bind="fieldError('log_max_mb')"
              :extra="t('yu.launcherConfig.logMaxHint')"
            >
              <template #label><FieldLabel name="log_max_mb" /></template>
              <a-input-number
                v-model:value="form.log_max_mb"
                :min="1"
                :max="1024"
                addon-after="MB"
                class="w-full"
              />
            </a-form-item>
          </div>
        </section>
      </a-form>

      <ConfigDiffView
        v-if="view && dirty"
        class="lc-diff"
        :old-text="view.raw"
        :new-text="previewRaw ?? view.raw"
        :old-label="t('yu.launcherConfig.current')"
        :new-label="t('yu.launcherConfig.after')"
        :note="previewError"
      />
    </a-spin>

    <StickySaveBar
      :dirty="dirty"
      :saving="saving"
      :count="changed.length"
      :save-text="restartNeeded && restartAfter ? t('yu.launcherConfig.saveRestart') : ''"
      @save="save"
      @discard="discard"
    >
      <template #extra>
        <a-checkbox v-if="restartNeeded" v-model:checked="restartAfter" class="ml-2">
          {{ t('yu.launcherConfig.restartAfter') }}
        </a-checkbox>
      </template>
    </StickySaveBar>
  </a-card>
</template>

<script lang="ts" setup>
  import { computed, h, onMounted, reactive, ref, watch } from 'vue';
  import { Tag } from 'ant-design-vue';
  import { FileTextOutlined, ReloadOutlined } from '@ant-design/icons-vue';
  import { ConfigDiffView, StickySaveBar } from '@/components/Patterns';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useMessage } from '@/hooks/web/useMessage';
  import { useUnsavedGuard } from '@/hooks/web/useUnsavedGuard';
  import { useDebounceFn } from '@vueuse/core';
  import { errMsg } from '@/api/http';
  import {
    getLauncherConfig,
    launcherError,
    previewLauncherConfig,
    restartMinio,
    saveLauncherConfig,
    type LauncherConfigView,
    type LauncherFields,
  } from '@/api/launcher';
  import { gotoWebPort } from '../service/gotoWebPort';

  defineOptions({ name: 'LauncherConfig' });

  const { t } = useI18n();
  const { createMessage } = useMessage();

  // 与服务端 config.RestartRequired 一致：改地址、数据目录或保留天数要重启 minio
  const RESTART_FIELDS = [
    'web_port',
    's3_port',
    'lan',
    'volumes',
    'trash_retention_days',
    'audit_retention_days',
  ];

  const FieldLabel = (props: { name: string }) =>
    h('span', [
      t(`yu.launcherConfig.f.${props.name}`),
      RESTART_FIELDS.includes(props.name)
        ? h(Tag, { class: 'lc-tag', bordered: false }, () => t('yu.launcherConfig.needRestart'))
        : null,
    ]);

  const view = ref<LauncherConfigView>();
  const form = reactive({} as LauncherFields);
  const loading = ref(false);
  const loadError = ref('');
  const saving = ref(false);
  const restartAfter = ref(true);
  const previewRaw = ref<string>();
  const previewError = ref('');
  const fieldErrors = reactive<Record<string, string>>({});

  const cfgPath = computed(() => {
    const home = view.value?.home || '';
    return `${home}${home.includes('\\') ? '\\' : '/'}config.env`;
  });

  const changed = computed(() => {
    const cur = view.value?.fields;
    if (!cur) return [];
    return (Object.keys(cur) as (keyof LauncherFields)[]).filter((k) => form[k] !== cur[k]);
  });
  const dirty = computed(() => changed.value.length > 0);
  const restartNeeded = computed(() => changed.value.some((k) => RESTART_FIELDS.includes(k)));

  useUnsavedGuard(() => dirty.value);

  function fieldError(name: string) {
    return fieldErrors[name] ? { validateStatus: 'error' as const, help: fieldErrors[name] } : {};
  }

  function clearErrors() {
    for (const k of Object.keys(fieldErrors)) delete fieldErrors[k];
    previewError.value = '';
  }

  function applyError(err: unknown) {
    const e = launcherError(err);
    const msg = e?.error || errMsg(err);
    if (e?.field) fieldErrors[e.field] = msg;
    return msg;
  }

  const refreshPreview = useDebounceFn(async () => {
    if (!dirty.value) return;
    try {
      previewRaw.value = await previewLauncherConfig({ ...form });
      clearErrors();
    } catch (err) {
      clearErrors();
      previewError.value = applyError(err);
    }
  }, 300);

  watch(form, () => {
    if (dirty.value) refreshPreview();
    else {
      previewRaw.value = undefined;
      clearErrors();
    }
  });

  async function load() {
    loading.value = true;
    loadError.value = '';
    try {
      view.value = await getLauncherConfig();
      Object.assign(form, view.value.fields);
      previewRaw.value = undefined;
      clearErrors();
    } catch (err) {
      loadError.value = launcherError(err)?.error || errMsg(err);
    } finally {
      loading.value = false;
    }
  }

  async function reload() {
    if (dirty.value) discard();
    await load();
  }

  function discard() {
    if (view.value) Object.assign(form, view.value.fields);
  }

  async function save() {
    saving.value = true;
    try {
      const res = await saveLauncherConfig({ ...form });
      if (res.restart_required && restartAfter.value) {
        const r = await restartMinio();
        createMessage.success(t('yu.launcherConfig.savedRestarted'));
        gotoWebPort(r.web_port);
      } else if (res.restart_required) {
        createMessage.warning(t('yu.launcherConfig.savedNeedRestart'));
      } else {
        createMessage.success(t('yu.launcherConfig.saved'));
      }
      await load();
    } catch (err) {
      createMessage.error(applyError(err));
    } finally {
      saving.value = false;
    }
  }

  onMounted(load);
</script>

<style lang="less" scoped>
  .hdr {
    display: flex;
    align-items: baseline;
    gap: 12px;
    min-width: 0;
  }

  .hdr-desc {
    overflow: hidden;
    color: var(--text-muted);
    font-size: var(--vben-font-size-sm);
    font-weight: normal;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .lc-sec + .lc-sec {
    margin-top: 8px;
    padding-top: 16px;
    border-top: 1px dashed var(--border-color);
  }

  .lc-sec-title {
    margin-bottom: 12px;
    color: var(--text-primary);
    font-weight: 600;
  }

  .lc-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 0 24px;

    @media (max-width: 1100px) {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    @media (max-width: 640px) {
      grid-template-columns: minmax(0, 1fr);
    }
  }

  .span-all {
    grid-column: 1 / -1;
  }

  :deep(.lc-tag) {
    margin-left: 8px;
    background: rgba(var(--hue-orange-rgb), var(--soft-alpha));
    color: var(--hue-orange-text);
    font-size: 11px;
    line-height: 18px;
  }

  .lc-diff {
    margin-top: 16px;
  }

  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }
</style>
