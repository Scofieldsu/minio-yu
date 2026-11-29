<template>
  <div v-if="quitted" class="page">
    <a-card class="theme-card">
      <a-result
        status="success"
        :title="t('yu.service.quitDone')"
        :sub-title="t('yu.service.quitDoneHint')"
      />
    </a-card>
  </div>
  <div v-else class="page">
    <a-alert
      v-if="needRelogin"
      type="info"
      show-icon
      class="mb-4"
      :message="t('yu.service.relogin')"
    >
      <template #action>
        <a-button size="small" type="primary" @click="userStore.logout(true)">
          {{ t('yu.service.reloginBtn') }}
        </a-button>
      </template>
    </a-alert>

    <div class="grid">
      <a-card class="theme-card">
        <template #title>
          <span class="sec-title tint-green"
            ><DashboardOutlined />{{ t('yu.service.status') }}</span
          >
        </template>
        <template #extra>
          <a-button size="small" :loading="refreshing" @click="refresh(true)"
            ><ReloadOutlined
          /></a-button>
        </template>
        <a-skeleton v-if="!st" active />
        <template v-else>
          <div class="state-row">
            <span class="state-pill" :class="`is-${st.state}`">
              <span class="state-dot"></span>{{ t(`yu.service.state.${st.state}`) }}
            </span>
            <span v-if="st.state === 'running'" class="state-meta">
              {{ t('yu.service.uptime', { d: fmtDuration(st.uptime_sec) }) }}
            </span>
          </div>
          <dl class="kv">
            <dt>{{ t('yu.service.mode') }}</dt>
            <dd>{{ t(`yu.service.modes.${st.mode}`) }}</dd>
            <dt>PID</dt>
            <dd class="mono">{{ st.pid || '—' }}</dd>
            <dt>{{ t('yu.service.restarts') }}</dt>
            <dd>{{ st.restarts }}</dd>
            <dt>{{ t('yu.service.version') }}</dt>
            <dd class="mono">{{ st.version }}</dd>
            <dt>{{ t('yu.service.home') }}</dt>
            <dd class="mono">{{ st.home }}</dd>
          </dl>
          <a-alert
            v-if="st.last_error"
            type="error"
            show-icon
            class="mt-3"
            :message="t('yu.service.lastError')"
            :description="st.last_error"
          />
          <div class="actions">
            <a-button
              type="primary"
              :disabled="busy || st.state === 'running' || st.state === 'starting'"
              :loading="action === 'start'"
              @click="doStart"
            >
              <PlayCircleOutlined />{{ t('yu.service.start') }}
            </a-button>
            <a-button
              danger
              :disabled="busy || st.state === 'stopped' || st.state === 'failed'"
              :loading="action === 'stop'"
              @click="doStop"
            >
              <PauseCircleOutlined />{{ t('yu.service.stop') }}
            </a-button>
            <a-button :disabled="busy" :loading="action === 'restart'" @click="doRestart">
              <RedoOutlined />{{ t('yu.service.restart') }}
            </a-button>
            <a-button
              v-if="st.mode === 'desktop'"
              class="quit-btn"
              type="text"
              danger
              :disabled="!!action"
              :loading="action === 'quit'"
              @click="doQuit"
            >
              <LogoutOutlined />{{ t('yu.service.quit') }}
            </a-button>
          </div>
        </template>
      </a-card>

      <a-card class="theme-card">
        <template #title>
          <span class="sec-title tint-blue"><LinkOutlined />{{ t('yu.service.access') }}</span>
        </template>
        <a-skeleton v-if="!st" active />
        <div v-else class="links">
          <div v-for="l in links" :key="l.key" class="link-row">
            <div class="link-label">{{ l.label }}</div>
            <div class="link-value mono">{{ l.url }}</div>
            <div class="link-ops">
              <a-tooltip :title="t('yu.service.copy')">
                <a-button size="small" type="text" @click="copy(l.url)"><CopyOutlined /></a-button>
              </a-tooltip>
              <a-tooltip v-if="l.open" :title="t('yu.service.open')">
                <a-button size="small" type="text" @click="openWindow(l.url, { target: '_blank' })">
                  <ExportOutlined />
                </a-button>
              </a-tooltip>
            </div>
          </div>
          <div class="link-note">{{ t('yu.service.s3Note') }}</div>
        </div>
      </a-card>

      <a-card class="theme-card">
        <template #title>
          <span class="sec-title tint-violet"
            ><PoweroffOutlined />{{ t('yu.service.autostart') }}</span
          >
        </template>
        <a-skeleton v-if="!st" active />
        <template v-else>
          <div class="auto-row">
            <a-switch
              :checked="st.autostart"
              :loading="action === 'autostart' || st.switching"
              :disabled="!st.service_supported || busy || st.switching"
              @change="(v) => toggleAutostart(!!v)"
            />
            <span class="auto-text">{{ autostartText }}</span>
          </div>
          <div class="auto-desc">{{ autostartDesc }}</div>
          <a-alert
            v-if="st.switching"
            type="info"
            show-icon
            class="mt-3"
            :message="t('yu.service.switching')"
          />
          <a-alert
            v-else-if="st.switch_error"
            type="warning"
            show-icon
            class="mt-3"
            :message="t('yu.service.switchFailed')"
            :description="st.switch_error"
          />
        </template>
      </a-card>
    </div>

    <a-card class="theme-card mt-4">
      <template #title>
        <span class="sec-title tint-orange"><FileTextOutlined />{{ t('yu.service.logs') }}</span>
      </template>
      <template #extra>
        <span class="log-state" :class="{ on: logLive }">
          <span class="state-dot"></span
          >{{ logLive ? t('yu.service.logLive') : t('yu.service.logOffline') }}
        </span>
      </template>
      <LogViewer :text="logText" height="480px" :placeholder="t('yu.service.logEmpty')" />
    </a-card>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, onUnmounted, ref } from 'vue';
  import {
    CopyOutlined,
    DashboardOutlined,
    ExportOutlined,
    FileTextOutlined,
    LinkOutlined,
    LogoutOutlined,
    PauseCircleOutlined,
    PlayCircleOutlined,
    PoweroffOutlined,
    RedoOutlined,
    ReloadOutlined,
  } from '@ant-design/icons-vue';
  import { LogViewer } from '@/components/Patterns';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useMessage } from '@/hooks/web/useMessage';
  import { useUserStore } from '@/store/modules/user';
  import { RoleEnum } from '@/enums/roleEnum';
  import { errMsg } from '@/api/http';
  import { openWindow } from '@/utils';
  import {
    LAUNCHER_LOGS_URL,
    getLauncherStatus,
    launcherError,
    launcherPing,
    quitLauncher,
    restartMinio,
    setAutostart,
    startMinio,
    stopMinio,
    type LauncherStatus,
  } from '@/api/launcher';
  import { gotoWebPort } from './gotoWebPort';

  defineOptions({ name: 'ServiceManage' });

  const { t } = useI18n();
  const { createMessage, createConfirm, createErrorModal } = useMessage();
  const userStore = useUserStore();

  const st = ref<LauncherStatus>();
  const refreshing = ref(false);
  const action = ref<'' | 'start' | 'stop' | 'restart' | 'autostart' | 'quit'>('');
  const quitted = ref(false);
  const busy = computed(() => !!action.value || st.value?.state === 'stopping');

  // 只持有启动器会话（登录时 minio 未运行）：服务起来后需要重新登录才能用文件存储
  const needRelogin = computed(() => {
    const roles = userStore.getRoleList || [];
    return (
      st.value?.state === 'running' &&
      !roles.includes(RoleEnum.ADMIN) &&
      !roles.includes(RoleEnum.USER)
    );
  });

  const links = computed(() => {
    const s = st.value;
    if (!s) return [];
    const list = [{ key: 'web', label: t('yu.service.webURL'), url: s.web_url, open: true }];
    const local = `http://127.0.0.1:${new URL(s.web_url).port}`;
    if (s.web_url !== local)
      list.push({ key: 'local', label: t('yu.service.localURL'), url: local, open: true });
    list.push({ key: 's3', label: t('yu.service.s3URL'), url: s.s3_url, open: false });
    return list;
  });

  const autostartText = computed(() => {
    const s = st.value!;
    if (!s.service_supported) return t('yu.service.autoUnsupported');
    if (s.autostart) return t('yu.service.autoOn');
    return s.service_installed ? t('yu.service.autoOffInstalled') : t('yu.service.autoOff');
  });
  const autostartDesc = computed(() => {
    const s = st.value!;
    if (!s.service_supported) return '';
    if (s.mode === 'service') return t('yu.service.autoDescService');
    return s.autostart ? t('yu.service.autoDescOnDesktop') : t('yu.service.autoDescDesktop');
  });

  function fmtDuration(sec: number) {
    const d = Math.floor(sec / 86400);
    const h = Math.floor((sec % 86400) / 3600);
    const m = Math.floor((sec % 3600) / 60);
    if (d) return t('yu.service.dur.dh', { d, h });
    if (h) return t('yu.service.dur.hm', { h, m });
    if (m) return t('yu.service.dur.m', { m });
    return t('yu.service.dur.s', { s: sec });
  }

  async function refresh(manual = false) {
    if (manual) refreshing.value = true;
    try {
      st.value = await getLauncherStatus();
    } catch (err) {
      if (manual) createMessage.error(errMsg(err));
    } finally {
      refreshing.value = false;
    }
  }

  async function run(name: typeof action.value, fn: () => Promise<unknown>, ok: string) {
    action.value = name;
    try {
      await fn();
      createMessage.success(ok);
    } catch (err) {
      createMessage.error(launcherError(err)?.error || errMsg(err));
    } finally {
      action.value = '';
      refresh();
    }
  }

  function doStart() {
    run('start', async () => (st.value = await startMinio()), t('yu.service.started'));
  }

  function doStop() {
    createConfirm({
      iconType: 'warning',
      title: t('yu.service.stopTitle'),
      content: t('yu.service.stopConfirm'),
      onOk: () => run('stop', async () => (st.value = await stopMinio()), t('yu.service.stopped')),
    });
  }

  function doRestart() {
    createConfirm({
      iconType: 'warning',
      title: t('yu.service.restartTitle'),
      content: t('yu.service.restartConfirm'),
      onOk: () =>
        run(
          'restart',
          async () => {
            const r = await restartMinio();
            st.value = r.status;
            gotoWebPort(r.web_port);
          },
          t('yu.service.restarted'),
        ),
    });
  }

  function doQuit() {
    createConfirm({
      iconType: 'warning',
      title: t('yu.service.quitTitle'),
      content: t('yu.service.quitConfirm'),
      onOk: async () => {
        action.value = 'quit';
        try {
          await quitLauncher();
          quitted.value = true;
          stopLive();
        } catch (err) {
          createMessage.error(launcherError(err)?.error || errMsg(err));
        } finally {
          action.value = '';
        }
      },
    });
  }

  function toggleAutostart(enabled: boolean) {
    const s = st.value!;
    const takeover = enabled && s.mode !== 'service';
    const apply = async () => {
      action.value = 'autostart';
      try {
        const r = await setAutostart(enabled);
        if (r.switching) {
          createMessage.info(t('yu.service.switching'));
          await refresh();
          waitTakeover();
        } else {
          createMessage.success(
            enabled ? t('yu.service.autoEnabled') : t('yu.service.autoDisabled'),
          );
        }
      } catch (err) {
        const e = launcherError(err);
        if (e?.code === 'elevation_cancelled') createMessage.info(t('yu.service.uacCancelled'));
        else
          createErrorModal({ title: t('yu.service.autoFailed'), content: e?.error || errMsg(err) });
      } finally {
        action.value = '';
        refresh();
      }
    };
    if (!takeover && s.mode === 'service') return apply();
    createConfirm({
      iconType: 'info',
      title: enabled ? t('yu.service.autoEnableTitle') : t('yu.service.autoDisableTitle'),
      content: takeover ? t('yu.service.autoEnableConfirm') : t('yu.service.autoDisableConfirm'),
      onOk: apply,
    });
  }

  // 桌面实例退出、系统服务在同一地址接管：等 ping 显示 service 模式
  let stopped = false;
  const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));
  async function waitTakeover() {
    const deadline = Date.now() + 180_000;
    while (!stopped && Date.now() < deadline) {
      await sleep(1500);
      const p = await launcherPing().catch(() => null);
      if (p?.mode === 'service') {
        createMessage.success(t('yu.service.takeoverDone'));
        refresh();
        return;
      }
      if (p && !p.switching) {
        refresh();
        return;
      }
    }
  }

  async function copy(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      createMessage.success(t('yu.service.copied'));
    } catch {
      createMessage.warning(text);
    }
  }

  // 实时日志：EventSource 断线会自动重连，重连时服务端重新推送最近的行，所以先清空
  const MAX_LINES = 2000;
  const logLines = ref<string[]>([]);
  const logText = computed(() => logLines.value.join('\n'));
  const logLive = ref(false);
  let es: EventSource | null = null;
  let pending: string[] = [];
  let flushTimer = 0;

  function flush() {
    flushTimer = 0;
    const next = logLines.value.concat(pending);
    pending = [];
    logLines.value = next.length > MAX_LINES ? next.slice(next.length - MAX_LINES) : next;
  }

  function openLogs() {
    es = new EventSource(LAUNCHER_LOGS_URL);
    es.onopen = () => {
      logLive.value = true;
      logLines.value = [];
      pending = [];
    };
    es.onmessage = (e) => {
      pending.push(e.data);
      if (!flushTimer) flushTimer = window.setTimeout(flush, 200);
    };
    es.onerror = () => (logLive.value = false);
  }

  let timer = 0;
  onMounted(() => {
    refresh();
    timer = window.setInterval(() => !document.hidden && refresh(), 3000);
    openLogs();
  });
  function stopLive() {
    stopped = true;
    clearInterval(timer);
    clearTimeout(flushTimer);
    es?.close();
  }
  onUnmounted(stopLive);
</script>

<style lang="less" scoped>
  .page {
    padding: 16px;
  }

  .grid {
    display: grid;
    grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr) minmax(0, 1fr);
    gap: 16px;
    align-items: stretch;

    @media (max-width: 1280px) {
      grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    }

    @media (max-width: 768px) {
      grid-template-columns: minmax(0, 1fr);
    }
  }

  .state-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
    margin-bottom: 16px;
  }

  .state-pill {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 4px 12px;
    border-radius: 999px;
    background: rgba(var(--fg-rgb), 0.06);
    color: var(--text-secondary);
    font-weight: 600;

    &.is-running {
      background: rgba(var(--hue-green-rgb), var(--soft-alpha));
      color: var(--hue-green-text);
    }

    &.is-starting,
    &.is-stopping {
      background: rgba(var(--hue-blue-rgb), var(--soft-alpha));
      color: var(--hue-blue-text);
    }

    &.is-failed {
      background: rgba(var(--hue-red-rgb), var(--soft-alpha));
      color: var(--hue-red-text);
    }
  }

  .state-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: currentcolor;
  }

  .is-starting .state-dot,
  .is-stopping .state-dot {
    animation: pulse 1.2s ease-in-out infinite;
  }

  .state-meta {
    color: var(--text-muted);
    font-size: 13px;
  }

  .kv {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr);
    gap: 8px 16px;
    margin: 0;

    dt {
      color: var(--text-secondary);
    }

    dd {
      margin: 0;
      color: var(--text-primary);
      word-break: break-all;
    }
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 20px;

    .anticon {
      margin-right: 4px;
    }
  }

  .quit-btn {
    margin-left: auto;
  }

  .links {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .link-row {
    display: grid;
    grid-template-columns: 88px minmax(0, 1fr) 64px;
    align-items: center;
    gap: 4px 8px;
  }

  .link-ops {
    display: flex;
  }

  .link-label {
    color: var(--text-secondary);
  }

  .link-value {
    overflow: hidden;
    color: var(--text-primary);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .link-note,
  .auto-desc {
    margin-top: 6px;
    color: var(--text-muted);
    font-size: 12px;
    line-height: 1.6;
  }

  .auto-row {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .auto-text {
    color: var(--text-primary);
    font-weight: 600;
  }

  .log-state {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--text-muted);
    font-size: 12px;

    &.on {
      color: var(--hue-green-text);
    }
  }

  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }

  @keyframes pulse {
    50% {
      opacity: 0.35;
    }
  }
</style>
