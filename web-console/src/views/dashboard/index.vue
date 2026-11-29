<template>
  <div class="dash">
    <div class="cards" :class="{ 'cards--admin': isAdmin }">
      <template v-if="!me">
        <div v-for="i in isAdmin ? 4 : 3" :key="i" class="stat-card theme-card skeleton-card">
          <a-skeleton active avatar :title="{ width: '50%' }" :paragraph="{ rows: 1, width: '80%' }" />
        </div>
      </template>
      <template v-else>
        <div class="stat-card theme-card">
          <div class="stat-icon neutral"><DatabaseOutlined :style="{ fontSize: '22px' }" /></div>
          <div class="stat-body">
            <div class="stat-label">{{ t('yu.dashboard.buckets') }}</div>
            <div class="stat-value">{{ me.buckets.length }}</div>
          </div>
        </div>
        <div class="stat-card theme-card">
          <div class="stat-icon ok"><FileOutlined :style="{ fontSize: '22px' }" /></div>
          <div class="stat-body">
            <div class="stat-label">{{ t('yu.dashboard.objects') }}</div>
            <div class="stat-value">{{ totals.objects.toLocaleString() }}</div>
          </div>
        </div>
        <div class="stat-card theme-card">
          <div class="stat-icon busy"><HddOutlined :style="{ fontSize: '22px' }" /></div>
          <div class="stat-body">
            <div class="stat-label">{{ t('yu.dashboard.usedSpace') }}</div>
            <div class="stat-value">{{ formatBytes(totals.size) }}</div>
          </div>
        </div>
        <div v-if="isAdmin" class="stat-card theme-card">
          <div class="ring" :style="ringStyle">
            <span class="ring-num">{{ capacityPct === null ? '—' : capacityPct + '%' }}</span>
          </div>
          <div class="stat-body">
            <div class="stat-label">{{ t('yu.dashboard.cluster') }}</div>
            <div class="stat-value">
              {{ capacity ? `${formatBytes(capacity.used)} / ${formatBytes(capacity.total)}` : '—' }}
            </div>
            <div class="stat-sub">
              <template v-if="capacity">
                {{ t('yu.dashboard.drives') }}
                {{ t('yu.dashboard.drivesOnline', { online: capacity.drivesOnline, total: capacity.drives }) }}
              </template>
              <template v-if="servers !== null"> · {{ t('yu.dashboard.servers') }} {{ servers }}</template>
            </div>
          </div>
        </div>
      </template>
    </div>

    <a-card class="theme-card" :body-style="{ padding: '0 4px 4px' }">
      <template #title>
        <div class="hdr">
          <span class="sec-title tint-green"><DatabaseOutlined />{{ t('yu.dashboard.bucketList') }}</span>
          <a-button type="link" size="small" :loading="loading" @click="load">
            <ReloadOutlined />{{ t('yu.common.refresh') }}
          </a-button>
        </div>
      </template>
      <a-table
        :data-source="me?.buckets || []"
        :columns="columns"
        :pagination="false"
        :loading="loading"
        row-key="name"
        size="small"
        :locale="{ emptyText: t('yu.dashboard.noBuckets') }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'name'">
            <span class="strong">{{ record.name }}</span>
          </template>
          <template v-else-if="column.key === 'size'">{{ formatBytes(record.size) }}</template>
          <template v-else-if="column.key === 'objects'">{{ record.objects.toLocaleString() }}</template>
          <template v-else-if="column.key === 'access'">
            <a-tag v-if="record.read" color="success">{{ t('yu.dashboard.read') }}</a-tag>
            <a-tag v-if="record.write" color="processing">{{ t('yu.dashboard.write') }}</a-tag>
            <span v-if="!record.read && !record.write" class="muted">{{ t('yu.dashboard.noAccess') }}</span>
          </template>
        </template>
      </a-table>
    </a-card>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, ref } from 'vue';
  import {
    DatabaseOutlined,
    FileOutlined,
    HddOutlined,
    ReloadOutlined,
  } from '@ant-design/icons-vue';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useMessage } from '@/hooks/web/useMessage';
  import { useUserStore } from '@/store/modules/user';
  import { RoleEnum } from '@/enums/roleEnum';
  import { getCapacity, getWhoami } from '@/api/yu';
  import { getAdminInfo } from '@/api/console';
  import { errMsg } from '@/api/http';
  import type { CapacityInfo, Whoami } from '@/api/types';
  import { formatBytes } from '@/utils/yuFormat';

  defineOptions({ name: 'Dashboard' });

  const { t } = useI18n();
  const { createMessage } = useMessage();
  const userStore = useUserStore();

  const isAdmin = computed(() => userStore.getRoleList?.includes(RoleEnum.ADMIN));
  const me = ref<Whoami | null>(null);
  const capacity = ref<CapacityInfo | null>(null);
  const servers = ref<number | null>(null);
  const loading = ref(false);

  const columns = computed(() => [
    { title: t('yu.dashboard.bucketName'), key: 'name', ellipsis: true },
    { title: t('yu.dashboard.size'), key: 'size', width: 140 },
    { title: t('yu.dashboard.objects'), key: 'objects', width: 140 },
    { title: t('yu.dashboard.access'), key: 'access', width: 160 },
  ]);

  const totals = computed(() =>
    (me.value?.buckets || []).reduce(
      (acc, b) => ({ size: acc.size + b.size, objects: acc.objects + b.objects }),
      { size: 0, objects: 0 },
    ),
  );

  const capacityPct = computed(() => {
    const c = capacity.value;
    if (!c || !c.total) return null;
    return Math.round((c.used / c.total) * 100);
  });

  const ringStyle = computed(() => {
    const pct = capacityPct.value ?? 0;
    const color = pct >= 90 ? 'var(--hue-red)' : pct >= 75 ? 'var(--hue-orange)' : 'var(--hue-green)';
    return { background: `conic-gradient(${color} ${pct * 3.6}deg, var(--border-color) 0deg)` };
  });

  async function load() {
    loading.value = true;
    try {
      me.value = await getWhoami();
      if (isAdmin.value) {
        const [cap, info] = await Promise.allSettled([getCapacity(), getAdminInfo()]);
        if (cap.status === 'fulfilled') capacity.value = cap.value;
        if (info.status === 'fulfilled') servers.value = info.value.servers?.length ?? null;
      }
    } catch (err) {
      createMessage.error(t('yu.common.loadFailed', { msg: errMsg(err) }));
    } finally {
      loading.value = false;
    }
  }

  onMounted(load);
</script>

<style lang="less" scoped>
  .dash {
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding: 16px;
  }

  .cards {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 12px;

    &.cards--admin {
      grid-template-columns: repeat(3, minmax(0, 1fr)) minmax(0, 1.4fr);
    }
  }

  .stat-card {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 16px;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    background: var(--bg-card);
  }

  .stat-icon {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    width: 46px;
    height: 46px;
    border-radius: 10px;

    &.ok {
      background: rgba(var(--hue-green-rgb), 0.12);
      color: var(--hue-green-text);
    }

    &.busy {
      background: rgba(var(--hue-orange-rgb), 0.12);
      color: var(--hue-orange-text);
    }

    &.neutral {
      background: rgba(var(--accent-rgb), 0.12);
      color: var(--accent);
    }
  }

  html[data-app-theme='crimson'] .stat-icon.neutral {
    background: rgba(var(--hue-slate-rgb), 0.12);
    color: var(--hue-slate-text);
  }

  .stat-body {
    min-width: 0;
  }

  .stat-label {
    color: var(--text-muted);
    font-size: var(--vben-font-size-sm);
  }

  .stat-value {
    overflow: hidden;
    color: var(--text-primary);
    font-size: 22px;
    font-weight: 700;
    line-height: 1.3;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .stat-sub {
    color: var(--text-secondary);
    font-size: var(--vben-font-size-sm);
  }

  .ring {
    display: flex;
    position: relative;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    width: 52px;
    height: 52px;
    border-radius: 50%;

    &::after {
      content: '';
      position: absolute;
      width: 40px;
      height: 40px;
      border-radius: 50%;
      background: var(--bg-card);
    }
  }

  .ring-num {
    position: relative;
    z-index: 1;
    color: var(--text-primary);
    font-size: var(--vben-font-size-sm);
    font-weight: 700;
  }

  .skeleton-card {
    min-height: 96px;

    :deep(.ant-skeleton) {
      width: 100%;
    }
  }

  .hdr {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .strong {
    font-weight: 500;
  }

  .muted {
    color: var(--text-muted);
  }

  @media (max-width: 1200px) {
    .cards,
    .cards.cards--admin {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
</style>
