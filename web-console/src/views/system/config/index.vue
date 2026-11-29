<template>
  <div class="page">
    <div class="layout">
      <a-card class="theme-card side" :body-style="{ padding: '4px 8px 8px' }">
        <template #title>
          <span class="sec-title tint-blue"><ControlOutlined />{{ t('yu.config.subsystem') }}</span>
        </template>
        <a-spin :spinning="listLoading">
          <div class="subsys-list">
            <div
              v-for="k in subsystems"
              :key="k"
              class="subsys-item mono"
              :class="{ active: k === selected }"
              @click="select(k)"
            >
              {{ k }}
            </div>
          </div>
        </a-spin>
      </a-card>

      <a-card class="theme-card main">
        <template #title>
          <div class="hdr">
            <div class="hdr-title">
              <span class="sec-title tint-blue mono">{{ selected }}</span>
              <span v-if="data?.help.description" class="hdr-desc">{{ data.help.description }}</span>
            </div>
            <a-button @click="loadSubsys"><ReloadOutlined /></a-button>
          </div>
        </template>
        <a-spin :spinning="loading">
          <a-alert v-if="loadError" type="error" show-icon :message="loadError" />
          <a-empty v-else-if="data && !data.help.keysHelp?.length" :description="t('yu.config.noKeys')" />
          <template v-else-if="data">
            <section v-for="tg in targets" :key="tg.id" class="target">
              <div class="target-head">
                <span v-if="tg.target" class="target-name">
                  {{ t('yu.config.target') }}: <span class="mono strong">{{ tg.target }}</span>
                </span>
                <span class="grow"></span>
                <a-button size="small" @click="reset(tg.target)">{{ t('yu.config.reset') }}</a-button>
              </div>
              <a-form layout="vertical">
                <a-form-item v-for="h in data.help.keysHelp" :key="h.key" class="kv-item">
                  <template #label>
                    <span class="mono">{{ h.key }}</span>
                    <a-tag v-if="!h.optional" class="ml-2" color="orange">{{ t('yu.config.required') }}</a-tag>
                    <a-tag v-if="tg.env[h.key]" class="ml-2">
                      {{ t('yu.config.envOverride', { name: tg.env[h.key].name }) }}
                    </a-tag>
                  </template>
                  <a-input-password
                    v-if="h.type === 'sensitive'"
                    :value="tg.env[h.key] ? tg.env[h.key].value : values[tg.id][h.key]"
                    :disabled="!!tg.env[h.key]"
                    :placeholder="h.type"
                    autocomplete="new-password"
                    @update:value="(v) => (values[tg.id][h.key] = v)"
                  />
                  <a-input
                    v-else
                    :value="tg.env[h.key] ? tg.env[h.key].value : values[tg.id][h.key]"
                    :disabled="!!tg.env[h.key]"
                    :placeholder="h.type"
                    @update:value="(v) => (values[tg.id][h.key] = v)"
                  />
                  <div v-if="h.description" class="kv-desc">{{ h.description }}</div>
                </a-form-item>
              </a-form>
            </section>
          </template>
        </a-spin>
        <StickySaveBar :dirty="changedCount > 0" :saving="saving" :count="changedCount" @save="save" @discard="discard" />
      </a-card>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, reactive, ref } from 'vue';
  import { ControlOutlined, ReloadOutlined } from '@ant-design/icons-vue';
  import { StickySaveBar } from '@/components/Patterns';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useMessage } from '@/hooks/web/useMessage';
  import { confirmDiscard, useUnsavedGuard } from '@/hooks/web/useUnsavedGuard';
  import { getConfigSubsys, listConfigSubsystems, resetConfigSubsys, setConfigSubsys } from '@/api/yu';
  import { errMsg } from '@/api/http';
  import type { ConfigKV, ConfigSubsys } from '@/api/types';

  defineOptions({ name: 'MinioConfig' });

  // 常用子系统排前面，其余按字母
  const ORDERED = [
    'region',
    'site',
    'storage_class',
    'compression',
    'scanner',
    'api',
    'heal',
    'audit_webhook',
    'audit_kafka',
    'logger_webhook',
    'logger_kafka',
  ];

  const { t } = useI18n();
  const { createMessage, createConfirm } = useMessage();

  const subsystems = ref<string[]>([]);
  const listLoading = ref(false);
  const selected = ref('region');
  const data = ref<ConfigSubsys | null>(null);
  const loading = ref(false);
  const loadError = ref('');
  const saving = ref(false);

  interface TargetView {
    id: string;
    target?: string;
    env: Record<string, { name: string; value: string }>;
    original: Record<string, string>;
  }
  const targets = ref<TargetView[]>([]);
  const values = reactive<Record<string, Record<string, string>>>({});

  const changes = computed(() =>
    targets.value
      .map((tg) => {
        const kv: Record<string, string> = {};
        for (const [k, v] of Object.entries(values[tg.id] || {})) {
          if (!tg.env[k] && (tg.original[k] ?? '') !== v) kv[k] = v;
        }
        return { target: tg.target, kv };
      })
      .filter((c) => Object.keys(c.kv).length),
  );
  const changedCount = computed(() => changes.value.reduce((n, c) => n + Object.keys(c.kv).length, 0));

  useUnsavedGuard(() => changedCount.value > 0);

  function buildTargets(d: ConfigSubsys) {
    const list = d.targets?.length ? d.targets : [{ subSystem: d.subSys, kv: [] as ConfigKV[] }];
    targets.value = list.map((tg) => {
      const id = tg.target || '_';
      const original = Object.fromEntries((tg.kv || []).map((e) => [e.key, e.value]));
      const env = Object.fromEntries(
        (tg.kv || []).filter((e) => e.envOverride).map((e) => [e.key, e.envOverride!]),
      );
      values[id] = Object.fromEntries((d.help.keysHelp || []).map((h) => [h.key, original[h.key] ?? '']));
      return { id, target: tg.target, env, original };
    });
  }

  async function loadSubsys() {
    loading.value = true;
    loadError.value = '';
    try {
      const d = await getConfigSubsys(selected.value);
      for (const k of Object.keys(values)) delete values[k];
      data.value = d;
      buildTargets(d);
    } catch (err) {
      data.value = null;
      targets.value = [];
      loadError.value = errMsg(err);
    } finally {
      loading.value = false;
    }
  }

  async function select(k: string) {
    if (k === selected.value) return;
    if (changedCount.value && !(await confirmDiscard(t('yu.config.switchConfirm')))) return;
    selected.value = k;
    loadSubsys();
  }

  function discard() {
    if (data.value) buildTargets(data.value);
  }

  function notifyResult(restart: boolean) {
    if (restart) createMessage.warning(t('yu.config.restartRequired'));
    else createMessage.success(t('yu.config.applied'));
  }

  async function save() {
    saving.value = true;
    let restart = false;
    try {
      for (const c of changes.value) {
        const r = await setConfigSubsys(selected.value, c.kv, c.target);
        restart = restart || !!r?.restart;
      }
      notifyResult(restart);
      await loadSubsys();
    } catch (err) {
      createMessage.error(errMsg(err));
    } finally {
      saving.value = false;
    }
  }

  function reset(target?: string) {
    const name = selected.value + (target ? `:${target}` : '');
    createConfirm({
      iconType: 'warning',
      title: t('yu.config.reset'),
      content: t('yu.config.resetConfirm', { name }),
      onOk: async () => {
        try {
          const r = await resetConfigSubsys(selected.value, target);
          notifyResult(!!r?.restart);
          await loadSubsys();
        } catch (err) {
          createMessage.error(errMsg(err));
        }
      },
    });
  }

  onMounted(async () => {
    listLoading.value = true;
    try {
      const keys = (await listConfigSubsystems()).map((s) => s.key);
      const ordered = ORDERED.filter((k) => keys.includes(k));
      const rest = keys.filter((k) => !ORDERED.includes(k)).sort();
      subsystems.value = [...ordered, ...rest];
      if (subsystems.value.length && !subsystems.value.includes(selected.value)) {
        selected.value = subsystems.value[0];
      }
    } catch (err) {
      createMessage.error(t('yu.common.loadFailed', { msg: errMsg(err) }));
    } finally {
      listLoading.value = false;
    }
    loadSubsys();
  });
</script>

<style lang="less" scoped>
  .page {
    padding: 16px;
  }

  .layout {
    display: grid;
    grid-template-columns: 240px minmax(0, 1fr);
    gap: 16px;
    align-items: start;
  }

  .side {
    position: sticky;
    top: 16px;
  }

  .subsys-list {
    max-height: calc(100vh - 220px);
    overflow-y: auto;
  }

  .subsys-item {
    padding: 6px 10px;
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 13px;
    cursor: pointer;

    &:hover {
      background: var(--bg-hover);
    }

    &.active {
      background: rgba(var(--hue-blue-rgb), 0.12);
      color: var(--hue-blue-text);
      font-weight: 600;
    }
  }

  .hdr {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .hdr-title {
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

  .target {
    & + & {
      margin-top: 16px;
      padding-top: 16px;
      border-top: 1px dashed var(--border-color);
    }
  }

  .target-head {
    display: flex;
    align-items: center;
    margin-bottom: 8px;
  }

  .target-name {
    color: var(--text-secondary);
  }

  .grow {
    flex: 1;
  }

  .kv-item {
    margin-bottom: 14px;
  }

  .kv-desc {
    margin-top: 4px;
    color: var(--text-muted);
    font-size: 12px;
  }

  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }

  .strong {
    font-weight: 600;
  }
</style>
