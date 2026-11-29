<template>
  <div class="page">
    <!-- 左侧 Bucket 面板 -->
    <div class="bucket-panel panel-card">
      <a-button type="primary" block @click="openNameModal('bucket')"
        ><PlusOutlined /> {{ t('yu.storage.name.bucketTitle') }}</a-button
      >

      <a-input-search
        v-model:value="filterText"
        :placeholder="t('yu.storage.filterBucket')"
        allow-clear
        class="bucket-filter"
      />

      <div class="bucket-list-header">
        <span>{{ t('yu.storage.bucketCount', { n: filteredBuckets.length }) }}</span>
        <a-tooltip>
          <template #title>
            <div>{{
              stats.computing ? t('yu.storage.statsComputing') : t('yu.storage.statsRefresh')
            }}</div>
            <div v-if="stats.updated_at">{{
              t('yu.storage.statsUpdatedAt', { time: formatDate(stats.updated_at) })
            }}</div>
          </template>
          <ReloadOutlined class="stats-refresh" :spin="stats.computing" @click="loadStats('all')" />
        </a-tooltip>
      </div>

      <a-menu
        :selected-keys="[bucketName]"
        mode="inline"
        class="bucket-menu"
        @select="onBucketSelect"
      >
        <a-menu-item v-for="bucket in filteredBuckets" :key="bucket.name">
          <template #icon>
            <component
              :is="getBucketIcon(bucket.name)"
              :style="{ color: getBucketColor(bucket.name) }"
            />
          </template>
          <div class="bucket-item">
            <span class="bucket-name">{{ bucket.name }}</span>
            <span class="bucket-size">{{ usageText(bucket.name) }}</span>
          </div>
        </a-menu-item>
      </a-menu>

      <div class="bucket-footer">
        <div>{{
          t('yu.storage.totalUsage', {
            size: formatSize(stats.total.size),
            count: formatCount(stats.total.count),
          })
        }}</div>
        <a @click="trashRef?.open()">
          <RestOutlined /> {{ t('yu.storage.trash.title')
          }}<template v-if="stats.trash.count"> · {{ formatSize(stats.trash.size) }}</template>
        </a>
      </div>
    </div>

    <!-- 文件存储服务连不上 -->
    <div v-if="loadError" class="empty-state">
      <a-result status="warning" :title="t('yu.storage.connectFailed')" :sub-title="loadError">
        <template #extra>
          <a-button type="primary" @click="init">{{ t('yu.storage.retry') }}</a-button>
        </template>
      </a-result>
    </div>

    <!-- 右侧文件管理面板 -->
    <div
      v-else-if="bucketName"
      class="file-panel"
      @dragenter="onDragEnter"
      @dragover="onDragOver"
      @dragleave="onDragLeave"
      @drop="onDrop"
    >
      <div class="bucket-header panel-card">
        <component
          :is="getBucketIcon(bucketName)"
          :style="{ fontSize: '32px', color: getBucketColor(bucketName) }"
        />
        <div class="bh-info">
          <h2>{{ bucketName }}</h2>
          <div class="bucket-meta">
            {{ t('yu.storage.createdAt', { time: formatDate(currentBucket?.created) }) }}
            <template v-if="stats.buckets[bucketName]">
              ·
              {{ t('yu.storage.fileCount', { n: formatCount(stats.buckets[bucketName].count) }) }} ·
              {{ formatSize(stats.buckets[bucketName].size) }}
            </template>
          </div>
        </div>
        <div class="bh-actions">
          <a-button @click="sharesRef?.open()"
            ><ShareAltOutlined /> {{ t('yu.storage.shares.titleMine') }}</a-button
          >
          <a-button @click="trashRef?.open()"
            ><RestOutlined /> {{ t('yu.storage.trash.title') }}</a-button
          >
          <a-button @click="auditRef?.open(bucketName)"
            ><HistoryOutlined /> {{ t('yu.storage.audit.title') }}</a-button
          >
          <a-dropdown :trigger="['click']">
            <a-button><MoreOutlined /> {{ t('yu.storage.more') }}</a-button>
            <template #overlay>
              <a-menu @click="onHeaderMenu">
                <a-menu-item key="stats"
                  ><ReloadOutlined /> {{ t('yu.storage.statsRefresh') }}</a-menu-item
                >
                <a-menu-item key="copyName"
                  ><CopyOutlined /> {{ t('yu.storage.copyBucketName') }}</a-menu-item
                >
                <a-menu-divider />
                <a-menu-item key="delete" danger
                  ><DeleteOutlined /> {{ t('yu.storage.deleteBucket.action') }}</a-menu-item
                >
              </a-menu>
            </template>
          </a-dropdown>
        </div>
      </div>

      <a-card class="theme-card grow">
        <div class="breadcrumb-toolbar">
          <div v-if="search.active" class="search-banner">
            <SearchOutlined />
            <span>
              {{
                search.bucket
                  ? t('yu.storage.search.inBucket', { bucket: search.bucket, q: search.q })
                  : t('yu.storage.search.inAll', { q: search.q })
              }}
              <template v-if="search.loading">{{ t('yu.storage.search.loading') }}</template>
              <template v-else
                >{{ t('yu.storage.search.results', { n: search.results.length })
                }}<template v-if="search.truncated">{{
                  t('yu.storage.search.truncated')
                }}</template></template
              >
            </span>
            <a @click="exitSearch">{{ t('yu.storage.search.back') }}</a>
          </div>
          <a-breadcrumb v-else>
            <a-breadcrumb-item>
              <a @click="go(bucketName, '')">{{ bucketName }}</a>
            </a-breadcrumb-item>
            <a-breadcrumb-item v-for="(part, idx) in pathParts" :key="idx">
              <a @click="go(bucketName, pathParts.slice(0, idx + 1).join('/') + '/')">{{ part }}</a>
            </a-breadcrumb-item>
          </a-breadcrumb>

          <div class="toolbar">
            <template v-if="selectedRows.length">
              <span class="sel-info">{{
                t('yu.storage.selected', { n: selectedRows.length })
              }}</span>
              <a-button type="primary" @click="downloadRows(selectedRows)">
                <DownloadOutlined />
                {{
                  selectedRows.length === 1 && !selectedRows[0].isFolder
                    ? t('yu.storage.menu.download')
                    : t('yu.storage.menu.zipDownload')
                }}
              </a-button>
              <a-button @click="openShare(selectedRows)"
                ><ShareAltOutlined /> {{ t('yu.storage.menu.share') }}</a-button
              >
              <a-button @click="openMove(selectedRows, false)"
                ><DragOutlined /> {{ t('yu.storage.moveBtn') }}</a-button
              >
              <a-button @click="openMove(selectedRows, true)"
                ><CopyOutlined /> {{ t('yu.storage.copyBtn') }}</a-button
              >
              <a-button danger @click="confirmDelete(selectedRows)"
                ><DeleteOutlined /> {{ t('yu.common.delete') }}</a-button
              >
              <a-button type="text" @click="selectedKeys = []">{{
                t('yu.storage.clearSelection')
              }}</a-button>
            </template>
            <template v-else>
              <a-dropdown :trigger="['click']">
                <a-button class="create-btn upload-btn"
                  ><UploadOutlined /> {{ t('yu.storage.upload.button') }} <DownOutlined
                /></a-button>
                <template #overlay>
                  <a-menu @click="onUploadMenu">
                    <a-menu-item key="files"
                      ><FileAddOutlined /> {{ t('yu.storage.upload.files') }}</a-menu-item
                    >
                    <a-menu-item key="folder"
                      ><FolderAddOutlined /> {{ t('yu.storage.upload.folder') }}</a-menu-item
                    >
                  </a-menu>
                </template>
              </a-dropdown>
              <a-button class="create-btn folder-btn" @click="openNameModal('folder')">
                <FolderAddOutlined /> {{ t('yu.storage.name.folderTitle') }}
              </a-button>
              <a-tooltip :title="t('yu.common.refresh')">
                <a-button @click="refresh"><ReloadOutlined /></a-button>
              </a-tooltip>
              <a-input-search
                v-model:value="searchText"
                class="search-box"
                :placeholder="t('yu.storage.search.placeholder')"
                allow-clear
                :loading="search.loading"
                @search="runSearch"
              >
                <template #addonBefore>
                  <a-select v-model:value="search.scope" class="scope-select">
                    <a-select-option value="bucket">{{
                      t('yu.storage.search.scopeBucket')
                    }}</a-select-option>
                    <a-select-option value="all">{{
                      t('yu.storage.search.scopeAll')
                    }}</a-select-option>
                  </a-select>
                </template>
              </a-input-search>
            </template>
          </div>
        </div>

        <a-table
          :data-source="tableRows"
          :columns="columns"
          :row-selection="search.active ? undefined : rowSelection"
          :row-key="rowKey"
          :row-class-name="rowClassName"
          :custom-row="customRow"
          class="theme-table storage-table"
          :pagination="pagination"
          :loading="search.active ? search.loading : loading"
          :locale="{ emptyText: emptyText }"
          @change="onTableChange"
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'name'">
              <div class="file-name" @click="openRow(record)">
                <FolderOutlined v-if="record.isFolder" :style="{ color: FOLDER_COLOR }" />
                <component
                  :is="getFileIcon(record.displayName)"
                  v-else
                  :style="{ color: getFileIconColor(record.displayName) }"
                />
                <span class="file-label">{{ record.displayName }}</span>
              </div>
            </template>
            <template v-else-if="column.key === 'location'">
              <a
                class="location"
                :title="`${record.bucket}/${parentPrefix(record.name)}`"
                @click="locate(record)"
              >
                {{ record.bucket }}/{{ parentPrefix(record.name) }}
              </a>
            </template>
            <template v-else-if="column.key === 'size'">
              {{ record.isFolder ? '-' : formatSize(record.size) }}
            </template>
            <template v-else-if="column.key === 'modified'">
              {{ record.lastModified ? formatDate(record.lastModified) : '-' }}
            </template>
            <template v-else-if="column.key === 'actions'">
              <a-dropdown :trigger="['click']" placement="bottomRight">
                <a-button type="text" size="small" class="row-more" @click.stop
                  ><EllipsisOutlined
                /></a-button>
                <template #overlay>
                  <a-menu
                    :items="menuItems(targetsFor(record))"
                    @click="(e: any) => onMenu(String(e.key), targetsFor(record))"
                  />
                </template>
              </a-dropdown>
            </template>
          </template>
        </a-table>
      </a-card>

      <div v-show="dragging" class="drop-overlay">
        <CloudUploadOutlined class="drop-icon" />
        <div>{{ t('yu.storage.drop.title', { path: `${bucketName}/${currentPrefix}` }) }}</div>
        <div class="drop-sub">{{ t('yu.storage.drop.sub') }}</div>
      </div>
    </div>

    <div v-else class="empty-state">
      <a-empty
        :description="buckets.length ? t('yu.storage.selectBucket') : t('yu.storage.noBuckets')"
      />
    </div>

    <!-- 右键菜单：定位到鼠标位置的空锚点 -->
    <a-dropdown :open="ctx.open" :trigger="['contextmenu']" @open-change="onCtxOpenChange">
      <div class="ctx-anchor" :style="{ left: `${ctx.x}px`, top: `${ctx.y}px` }"></div>
      <template #overlay>
        <a-menu :items="ctx.items" @click="onCtxMenu" />
      </template>
    </a-dropdown>

    <input ref="fileInput" type="file" multiple class="hidden-input" @change="onPickFiles" />
    <input ref="dirInput" type="file" class="hidden-input" @change="onPickFiles" />

    <!-- 新建 Bucket / 新建文件夹 / 重命名 -->
    <a-modal
      v-model:open="nameModal.open"
      :title="nameModalTitle"
      :confirm-loading="nameModal.loading"
      :ok-text="nameModal.kind === 'rename' ? t('yu.common.confirm') : t('yu.common.create')"
      :cancel-text="t('yu.common.cancel')"
      :ok-button-props="{ disabled: !canSubmitName }"
      @ok="submitNameModal"
    >
      <p class="muted">{{ nameHint }}</p>
      <a-input
        ref="nameInputRef"
        v-model:value="nameModal.value"
        :status="nameError ? 'error' : ''"
        @press-enter="submitNameModal"
      />
      <div v-if="nameError" class="name-error">{{ nameError }}</div>
    </a-modal>

    <UploadPanel :queue="uploads" />
    <ConflictModal ref="conflictRef" />
    <MoveModal ref="moveRef" :buckets="sortedBuckets" @done="onMoved" />
    <PreviewDrawer ref="previewRef" @share="(key: string) => openShareKeys(previewBucket, [key])" />
    <ShareModal ref="shareRef" @manage="sharesRef?.open()" />
    <SharesDrawer ref="sharesRef" />
    <TrashDrawer ref="trashRef" @changed="onTrashChanged" />
    <AuditDrawer ref="auditRef" :buckets="sortedBuckets.map((b) => b.name)" />
    <DeleteBucketModal ref="deleteBucketRef" @deleted="onBucketDeleted" />
  </div>
</template>

<script setup lang="ts">
  import {
    computed,
    h,
    nextTick,
    onActivated,
    onBeforeUnmount,
    onMounted,
    reactive,
    ref,
    watch,
  } from 'vue';
  import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router';
  import { message, Modal } from 'ant-design-vue';
  import type { MenuProps } from 'ant-design-vue';
  import {
    AimOutlined,
    CloudUploadOutlined,
    CopyOutlined,
    DeleteOutlined,
    DownloadOutlined,
    DownOutlined,
    DragOutlined,
    EditOutlined,
    EllipsisOutlined,
    EyeOutlined,
    FileAddOutlined,
    FolderAddOutlined,
    FolderOpenOutlined,
    FolderOutlined,
    HistoryOutlined,
    LinkOutlined,
    MoreOutlined,
    PlusOutlined,
    ReloadOutlined,
    RestOutlined,
    SearchOutlined,
    ShareAltOutlined,
    UploadOutlined,
  } from '@ant-design/icons-vue';
  import * as storageApi from '@/api/storage';
  import type { BucketInfo, StatsResult } from '@/api/storage';
  import { errMsg } from '@/api/http';
  import { useI18n } from '@/hooks/web/useI18n';
  import { copyText } from '@/utils/copyTextToClipboard';
  import AuditDrawer from './components/AuditDrawer.vue';
  import ConflictModal from './components/ConflictModal.vue';
  import DeleteBucketModal from './components/DeleteBucketModal.vue';
  import MoveModal from './components/MoveModal.vue';
  import PreviewDrawer from './components/PreviewDrawer.vue';
  import ShareModal from './components/ShareModal.vue';
  import SharesDrawer from './components/SharesDrawer.vue';
  import TrashDrawer from './components/TrashDrawer.vue';
  import UploadPanel from './components/UploadPanel.vue';
  import { collectDropped, useUploadQueue } from './useUploadQueue';
  import {
    BUCKET_NAME_RE,
    FOLDER_COLOR,
    INVALID_NAME_RE,
    TRASH_BUCKET,
    baseName,
    formatCount,
    formatDate,
    formatSize,
    getBucketColor,
    getBucketIcon,
    getFileIcon,
    getFileIconColor,
    intlLocale,
    parentPrefix,
    runJob,
    triggerDownload,
  } from './utils';

  defineOptions({ name: 'StorageIndex' });

  interface Row {
    name: string; // 完整对象 key（文件夹以 / 结尾）
    displayName: string;
    isFolder: boolean;
    size?: number;
    lastModified?: string | null;
    bucket?: string; // 只有搜索结果带，可能来自其他 bucket
  }

  type MenuItems = NonNullable<MenuProps['items']>;

  const { t } = useI18n();
  const route = useRoute();
  const router = useRouter();

  const auditRef = ref<InstanceType<typeof AuditDrawer>>();
  const conflictRef = ref<InstanceType<typeof ConflictModal>>();
  const deleteBucketRef = ref<InstanceType<typeof DeleteBucketModal>>();
  const moveRef = ref<InstanceType<typeof MoveModal>>();
  const previewRef = ref<InstanceType<typeof PreviewDrawer>>();
  const shareRef = ref<InstanceType<typeof ShareModal>>();
  const sharesRef = ref<InstanceType<typeof SharesDrawer>>();
  const trashRef = ref<InstanceType<typeof TrashDrawer>>();
  const fileInput = ref<HTMLInputElement>();
  const dirInput = ref<HTMLInputElement>();
  const nameInputRef = ref<any>();

  // ==================== 状态 ====================
  const buckets = ref<BucketInfo[]>([]);
  const bucketName = ref('');
  const currentPrefix = ref('');
  const filterText = ref('');
  const objects = ref<Row[]>([]);
  const selectedKeys = ref<string[]>([]);
  const searchText = ref('');
  const loading = ref(false);
  const loadError = ref('');
  const page = ref(1);
  const highlightKey = ref('');
  const previewBucket = ref('');

  const stats = reactive<StatsResult>({
    buckets: {},
    trash: { size: 0, count: 0 },
    total: { size: 0, count: 0 },
    computing: false,
    retention_days: 7,
  });

  const currentBucket = computed(() => buckets.value.find((b) => b.name === bucketName.value));
  const pathParts = computed(() => currentPrefix.value.split('/').filter(Boolean));

  const nameCollator = computed(
    () => new Intl.Collator(intlLocale(), { numeric: true, sensitivity: 'base' }),
  );

  // ==================== Bucket 列表 ====================
  const sortedBuckets = computed(() =>
    buckets.value.slice().sort((a, b) => nameCollator.value.compare(a.name, b.name)),
  );

  const filteredBuckets = computed(() => {
    const kw = filterText.value.trim().toLowerCase();
    return kw
      ? sortedBuckets.value.filter((b) => b.name.toLowerCase().includes(kw))
      : sortedBuckets.value;
  });

  function usageText(name: string) {
    const u = stats.buckets[name];
    if (u) return formatSize(u.size);
    return stats.computing ? '…' : '';
  }

  // ==================== 排序 ====================
  // 受控排序：表格只负责显示箭头，实际排序在 sortRows 里做，让文件夹始终排在文件前面
  type SortKey = 'name' | 'size' | 'modified';
  type SortOrder = 'ascend' | 'descend';
  const sortState = reactive<{ key: SortKey; order: SortOrder }>({
    key: 'modified',
    order: 'descend',
  });

  function compareRows(a: Row, b: Row, key: SortKey): number {
    if (key === 'size') return (a.size ?? 0) - (b.size ?? 0);
    if (key === 'modified') {
      const ta = a.lastModified ? new Date(a.lastModified).getTime() : 0;
      const tb = b.lastModified ? new Date(b.lastModified).getTime() : 0;
      return ta - tb;
    }
    return nameCollator.value.compare(a.displayName, b.displayName);
  }

  function sortRows(list: Row[]): Row[] {
    const { key, order } = sortState;
    const dir = order === 'ascend' ? 1 : -1;
    const collator = nameCollator.value;
    const byName = (a: Row, b: Row) => collator.compare(a.displayName, b.displayName);
    // 文件夹没有大小/时间：按名称排序时跟随方向，否则固定按名称升序
    const folders = list
      .filter((o) => o.isFolder)
      .sort((a, b) => byName(a, b) * (key === 'name' ? dir : 1));
    const files = list
      .filter((o) => !o.isFolder)
      .sort((a, b) => compareRows(a, b, key) * dir || byName(a, b));
    return [...folders, ...files];
  }

  function onTableChange(pag: { current?: number }, _filters: unknown, sorter: any) {
    if (pag?.current) page.value = pag.current;
    const s = Array.isArray(sorter) ? sorter[0] : sorter;
    if (!s?.columnKey || (s.columnKey === sortState.key && s.order === sortState.order)) return;
    // 没有"取消排序"状态：同一列再点只在升序/降序间切换
    sortState.key = s.columnKey;
    sortState.order = s.order || (sortState.order === 'ascend' ? 'descend' : 'ascend');
  }

  const displayObjects = computed(() => {
    const kw = searchText.value.trim().toLowerCase();
    const list = kw
      ? objects.value.filter((o) => o.displayName.toLowerCase().includes(kw))
      : objects.value;
    return sortRows(list);
  });

  // ==================== 全局搜索 ====================
  const search = reactive({
    active: false,
    loading: false,
    scope: 'bucket' as 'bucket' | 'all',
    q: '',
    bucket: '',
    results: [] as Row[],
    truncated: false,
  });
  let searchSeq = 0;

  async function runSearch(value: string) {
    const q = (value || '').trim();
    if (!q) return exitSearch();
    const seq = ++searchSeq;
    Object.assign(search, {
      active: true,
      loading: true,
      q,
      bucket: search.scope === 'all' ? '' : bucketName.value,
      results: [],
      truncated: false,
    });
    selectedKeys.value = [];
    page.value = 1;
    try {
      const { data } = await storageApi.searchObjects(q, search.bucket);
      if (seq !== searchSeq) return;
      search.results = data.results.map((r) => ({
        name: r.name,
        displayName: baseName(r.name),
        isFolder: r.isFolder,
        size: r.size,
        lastModified: r.lastModified,
        bucket: r.bucket,
      }));
      search.truncated = data.truncated;
    } catch (err) {
      if (seq === searchSeq) message.error(t('yu.storage.search.failed', { msg: errMsg(err) }));
    } finally {
      if (seq === searchSeq) search.loading = false;
    }
  }

  function exitSearch() {
    searchSeq++;
    Object.assign(search, { active: false, loading: false, results: [], truncated: false });
    searchText.value = '';
    page.value = 1;
  }

  // ==================== 表格 ====================
  const tableRows = computed(() =>
    search.active ? sortRows(search.results) : displayObjects.value,
  );

  const selectedRows = computed(() =>
    search.active ? [] : objects.value.filter((o) => selectedKeys.value.includes(o.name)),
  );

  const sortOrderOf = (key: SortKey) => (sortState.key === key ? sortState.order : null);
  const columns = computed(() => [
    {
      title: t('yu.storage.columns.name'),
      key: 'name',
      dataIndex: 'displayName',
      ellipsis: true,
      sorter: true,
      sortDirections: ['ascend', 'descend'],
      sortOrder: sortOrderOf('name'),
    },
    ...(search.active
      ? [{ title: t('yu.storage.columns.location'), key: 'location', ellipsis: true, width: '30%' }]
      : []),
    {
      title: t('yu.storage.columns.size'),
      key: 'size',
      width: 120,
      sorter: true,
      sortDirections: ['descend', 'ascend'],
      sortOrder: sortOrderOf('size'),
    },
    {
      title: t('yu.storage.columns.modified'),
      key: 'modified',
      width: 180,
      sorter: true,
      sortDirections: ['descend', 'ascend'],
      sortOrder: sortOrderOf('modified'),
    },
    { title: '', key: 'actions', width: 56, align: 'center' },
  ]);

  const rowSelection = computed(() => ({
    selectedRowKeys: selectedKeys.value,
    onChange: (keys: string[]) => (selectedKeys.value = keys),
  }));

  const pagination = computed(() => ({
    current: page.value,
    pageSize: 50,
    showSizeChanger: false,
    showTotal: (total: number) => t('yu.storage.totalItems', { n: total }),
  }));

  const emptyText = computed(() => {
    if (search.active) {
      return search.loading ? t('yu.storage.search.loading') : t('yu.storage.search.empty');
    }
    if (searchText.value.trim()) return t('yu.storage.emptyFiltered');
    return t('yu.storage.emptyFolder');
  });

  const rowKey = (r: Row) => (r.bucket ? `${r.bucket}/${r.name}` : r.name);
  const rowClassName = (r: Row) =>
    !r.bucket && r.name === highlightKey.value ? 'row-highlight' : '';

  const customRow = (record: Row) => ({
    onContextmenu: (e: MouseEvent) => openContextMenu(e, record),
    onDblclick: () => openRow(record),
  });

  // ==================== 导航 / URL 状态 ====================
  let listSeq = 0;

  async function loadObjects() {
    const bucket = bucketName.value;
    const prefix = currentPrefix.value;
    if (!bucket) return;
    const seq = ++listSeq;
    loading.value = true;
    try {
      const { data } = await storageApi.listObjects(bucket, { prefix });
      if (seq !== listSeq) return;
      objects.value = [
        ...data.folders.map((f) => ({ name: f, displayName: baseName(f), isFolder: true })),
        ...data.files.map((f) => ({
          name: f.name,
          displayName: f.name.slice(prefix.length),
          isFolder: false,
          size: f.size,
          lastModified: f.lastModified,
        })),
      ];
      const names = new Set(objects.value.map((o) => o.name));
      selectedKeys.value = selectedKeys.value.filter((k) => names.has(k));
    } catch (err) {
      if (seq !== listSeq) return;
      objects.value = [];
      message.error(t('yu.storage.readDirFailed', { msg: errMsg(err) }));
    } finally {
      if (seq === listSeq) loading.value = false;
    }
  }

  function syncUrl() {
    const bucket = bucketName.value || undefined;
    const prefix = currentPrefix.value || undefined;
    if (route.query.bucket === bucket && route.query.prefix === prefix) return;
    router.replace({ query: { ...route.query, bucket, prefix } });
  }

  /** 进入某个目录；highlight 为要定位并闪烁的对象 key */
  async function go(bucket: string, prefix: string, highlight = '') {
    if (search.active) exitSearch();
    const changed = bucket !== bucketName.value || prefix !== currentPrefix.value;
    bucketName.value = bucket;
    currentPrefix.value = prefix;
    if (changed) {
      selectedKeys.value = [];
      searchText.value = '';
      objects.value = [];
    }
    page.value = 1;
    syncUrl();
    await loadObjects();
    if (highlight) focusRow(highlight);
  }

  function focusRow(key: string) {
    const index = displayObjects.value.findIndex((r) => r.name === key);
    if (index < 0) return message.warning(t('yu.storage.notFound', { name: baseName(key) }));
    page.value = Math.floor(index / 50) + 1;
    highlightKey.value = key;
    nextTick(() => {
      const row = document.querySelector(`.storage-table tr[data-row-key="${CSS.escape(key)}"]`);
      row?.scrollIntoView({ block: 'center', behavior: 'smooth' });
    });
    setTimeout(() => {
      if (highlightKey.value === key) highlightKey.value = '';
    }, 3000);
  }

  // URL 被外部改动（粘贴链接、从别处跳过来）时跟着切换
  watch(
    () => [route.query.bucket, route.query.prefix],
    ([b, p]) => {
      if (route.name !== 'StorageIndex' || !buckets.value.length) return;
      const bucket = typeof b === 'string' ? b : '';
      const prefix = typeof p === 'string' ? p : '';
      if (!bucket || (bucket === bucketName.value && prefix === currentPrefix.value)) return;
      if (buckets.value.some((x) => x.name === bucket)) go(bucket, prefix);
    },
  );

  function onBucketSelect({ key }: { key: string | number }) {
    go(String(key), '');
  }

  function openRow(row: Row) {
    if (row.isFolder) go(row.bucket || bucketName.value, row.name);
    else openPreview(row);
  }

  function locate(row: Row) {
    const bucket = row.bucket || bucketName.value;
    if (row.isFolder) go(bucket, row.name);
    else go(bucket, parentPrefix(row.name), row.name);
  }

  const bucketOf = (row: Row) => row.bucket || bucketName.value;

  // ==================== Bucket / 容量 ====================
  async function loadBuckets(): Promise<boolean> {
    try {
      const { data } = await storageApi.listBuckets();
      buckets.value = data || [];
      loadError.value = '';
      return true;
    } catch (err) {
      loadError.value = errMsg(err);
      return false;
    }
  }

  /** 首次进入或当前 bucket 没了：优先用 URL 里的位置，否则选第一个 */
  async function init() {
    if (!(await loadBuckets())) return;
    const qb = typeof route.query.bucket === 'string' ? route.query.bucket : '';
    const qp = typeof route.query.prefix === 'string' ? route.query.prefix : '';
    if (qb && buckets.value.some((b) => b.name === qb)) await go(qb, qp);
    else await go(sortedBuckets.value[0]?.name || '', '');
    loadStats();
  }

  async function reloadBuckets() {
    if (!(await loadBuckets())) return;
    if (!buckets.value.some((b) => b.name === bucketName.value)) {
      await go(sortedBuckets.value[0]?.name || '', '');
    }
  }

  let statsTimer: ReturnType<typeof setTimeout> | undefined;

  async function loadStats(refresh = '') {
    clearTimeout(statsTimer);
    try {
      const { data } = await storageApi.getStats(refresh);
      Object.assign(stats, data);
      if (data.computing) statsTimer = setTimeout(() => loadStats(), 3000);
    } catch {
      // 容量统计只是辅助信息，失败时不打扰
    }
  }

  /** 改动过某个 bucket 后重算它（和回收站）的容量 */
  async function refreshUsage(bucket: string, trash = false) {
    await loadStats(bucket);
    if (trash) await loadStats(TRASH_BUCKET);
  }

  function refresh() {
    loadObjects();
    refreshUsage(bucketName.value);
  }

  function onHeaderMenu({ key }: { key: string | number }) {
    if (key === 'stats') loadStats('all');
    else if (key === 'copyName') copyText(bucketName.value, t('yu.common.copied'));
    else if (key === 'delete' && currentBucket.value) {
      deleteBucketRef.value?.open(
        currentBucket.value,
        stats.retention_days,
        stats.buckets[bucketName.value],
      );
    }
  }

  async function onBucketDeleted() {
    await reloadBuckets();
    loadStats('all');
  }

  // ==================== 新建 Bucket / 新建文件夹 / 重命名 ====================
  type NameKind = 'bucket' | 'folder' | 'rename';
  const nameModal = reactive({
    open: false,
    kind: 'bucket' as NameKind,
    value: '',
    loading: false,
    target: null as Row | null,
  });

  const nameModalTitle = computed(() => t(`yu.storage.name.${nameModal.kind}Title`));

  const nameHint = computed(() => {
    if (nameModal.kind === 'bucket') return t('yu.storage.name.bucketHint');
    if (nameModal.kind === 'folder') {
      return t('yu.storage.name.folderHint', {
        path: `${bucketName.value}/${currentPrefix.value}`,
      });
    }
    return t('yu.storage.name.renameHint', { name: nameModal.target?.displayName || '' });
  });

  const nameError = computed(() => {
    const v = nameModal.value.trim();
    if (!v) return '';
    if (nameModal.kind === 'bucket') {
      if (v === TRASH_BUCKET) return t('yu.storage.name.trashReserved');
      if (!BUCKET_NAME_RE.test(v)) return t('yu.storage.name.bucketInvalid');
      if (buckets.value.some((b) => b.name === v)) {
        return t('yu.storage.name.bucketExists', { name: v });
      }
      return '';
    }
    if (INVALID_NAME_RE.test(v)) return t('yu.storage.name.invalidChars');
    const isFolder = nameModal.kind === 'folder' || !!nameModal.target?.isFolder;
    if (nameModal.kind === 'rename' && v === nameModal.target?.displayName) return '';
    if (objects.value.some((o) => o.isFolder === isFolder && o.displayName === v)) {
      return t(isFolder ? 'yu.storage.name.folderExists' : 'yu.storage.name.fileExists', {
        name: v,
      });
    }
    return '';
  });

  const canSubmitName = computed(() => {
    const v = nameModal.value.trim();
    if (!v || nameError.value) return false;
    return nameModal.kind !== 'rename' || v !== nameModal.target?.displayName;
  });

  function openNameModal(kind: NameKind, target: Row | null = null) {
    Object.assign(nameModal, {
      open: true,
      kind,
      value: target?.displayName || '',
      loading: false,
      target,
    });
    // 等弹窗渲染完再聚焦；重命名时只选中扩展名前的部分
    setTimeout(() => {
      const input = nameInputRef.value;
      input?.focus?.();
      if (kind === 'rename' && target) {
        const dot = target.isFolder ? -1 : target.displayName.lastIndexOf('.');
        input?.setSelectionRange?.(0, dot > 0 ? dot : target.displayName.length);
      }
    }, 120);
  }

  async function submitNameModal() {
    if (!canSubmitName.value || nameModal.loading) return;
    const value = nameModal.value.trim();
    const bucket = bucketName.value;
    const kind = nameModal.kind;
    nameModal.loading = true;
    try {
      if (kind === 'bucket') {
        await storageApi.createBucket(value);
        message.success(t('yu.storage.name.bucketCreated', { name: value }));
        nameModal.open = false;
        await loadBuckets();
        await go(value, '');
        refreshUsage(value);
      } else if (kind === 'folder') {
        await storageApi.createFolder(bucket, value, currentPrefix.value);
        message.success(t('yu.storage.name.folderCreated'));
        nameModal.open = false;
        await loadObjects();
      } else {
        const row = nameModal.target!;
        await runJob(
          storageApi.renameObject(bucket, row.name, value),
          t('yu.storage.name.renaming'),
        );
        message.success(t('yu.storage.name.renamed'));
        nameModal.open = false;
        await loadObjects();
      }
    } catch (err) {
      message.error(t(`yu.storage.name.${kind}Failed`, { msg: errMsg(err) }));
    } finally {
      nameModal.loading = false;
    }
  }

  // ==================== 上传 ====================
  const uploads = useUploadQueue((bucket) => {
    if (bucket === bucketName.value && !search.active) loadObjects();
    refreshUsage(bucket);
  });

  function onUploadMenu({ key }: { key: string | number }) {
    (key === 'folder' ? dirInput : fileInput).value?.click();
  }

  function onPickFiles(e: Event) {
    const input = e.target as HTMLInputElement;
    const files = Array.from(input.files || []).map((file) => ({
      file,
      path: file.webkitRelativePath || file.name,
    }));
    input.value = '';
    startUpload(files);
  }

  async function startUpload(entries: Array<{ file: File; path: string }>) {
    const bucket = bucketName.value;
    const prefix = currentPrefix.value;
    if (!bucket || !entries.length) return;
    let list = entries.map((e) => ({ file: e.file, key: prefix + e.path }));
    try {
      const { data } = await storageApi.checkExists(
        bucket,
        list.map((i) => i.key),
      );
      if (data.existing.length) {
        const decisions = await conflictRef.value!.ask({
          title: t('yu.storage.upload.existsTitle'),
          location: `${bucket}/`,
          items: data.existing.map((key) => ({ key, suggestion: data.suggestions[key] })),
        });
        if (!decisions) return;
        list = list.flatMap((i) => {
          const d = decisions[i.key];
          if (!d || d === 'overwrite') return [i];
          if (d === 'skip') return [];
          return [{ ...i, key: data.suggestions[i.key] || i.key }];
        });
      }
      if (!list.length) return message.info(t('yu.storage.allSkipped'));
      uploads.enqueue(bucket, list);
    } catch (err) {
      message.error(t('yu.storage.upload.prepareFailed', { msg: errMsg(err) }));
    }
  }

  // 拖拽上传：dragenter/leave 在子元素间会成对触发，用计数判断是否真的离开
  const dragDepth = ref(0);
  const dragging = computed(() => dragDepth.value > 0);
  const hasFiles = (e: DragEvent) => Array.from(e.dataTransfer?.types || []).includes('Files');

  function onDragEnter(e: DragEvent) {
    if (!hasFiles(e)) return;
    e.preventDefault();
    dragDepth.value++;
  }

  function onDragOver(e: DragEvent) {
    if (!hasFiles(e)) return;
    e.preventDefault();
    if (e.dataTransfer) e.dataTransfer.dropEffect = 'copy';
  }

  function onDragLeave(e: DragEvent) {
    if (!hasFiles(e)) return;
    dragDepth.value = Math.max(0, dragDepth.value - 1);
  }

  function onDrop(e: DragEvent) {
    if (!hasFiles(e) || !e.dataTransfer) return;
    e.preventDefault();
    dragDepth.value = 0;
    collectDropped(e.dataTransfer)
      .then(startUpload)
      .catch((err) => message.error(t('yu.storage.upload.dropFailed', { msg: errMsg(err) })));
  }

  function onBeforeUnload(e: BeforeUnloadEvent) {
    if (!uploads.active.value) return;
    e.preventDefault();
    e.returnValue = '';
  }

  onBeforeRouteLeave(() => {
    if (!uploads.active.value) return true;
    return new Promise<boolean>((resolve) => {
      Modal.confirm({
        title: t('yu.storage.upload.leaveTitle'),
        content: t('yu.storage.upload.leaveContent'),
        okText: t('yu.common.leave'),
        okButtonProps: { danger: true },
        cancelText: t('yu.common.stay'),
        onOk: () => resolve(true),
        onCancel: () => resolve(false),
      });
    });
  });

  // ==================== 行操作 ====================
  const icon = (c: any) => () => h(c);

  /** 右键 / ⋯ 菜单作用的对象：点在已勾选的行上时作用于全部勾选项 */
  function targetsFor(record: Row): Row[] {
    if (
      !record.bucket &&
      selectedKeys.value.includes(record.name) &&
      selectedRows.value.length > 1
    ) {
      return selectedRows.value;
    }
    return [record];
  }

  function menuItems(targets: Row[]): MenuItems {
    const single = targets.length === 1 ? targets[0] : null;
    if (single?.bucket) {
      // 搜索结果：只提供不依赖当前目录的操作
      return [
        single.isFolder
          ? { key: 'open', label: t('yu.storage.menu.open'), icon: icon(FolderOpenOutlined) }
          : { key: 'preview', label: t('yu.storage.menu.preview'), icon: icon(EyeOutlined) },
        { key: 'locate', label: t('yu.storage.menu.locate'), icon: icon(AimOutlined) },
        ...(single.isFolder
          ? []
          : [
              {
                key: 'download',
                label: t('yu.storage.menu.download'),
                icon: icon(DownloadOutlined),
              },
            ]),
        { key: 'copyPath', label: t('yu.storage.menu.copyPath'), icon: icon(LinkOutlined) },
      ];
    }
    const items: MenuItems = [];
    if (single?.isFolder) {
      items.push({ key: 'open', label: t('yu.storage.menu.open'), icon: icon(FolderOpenOutlined) });
    } else if (single) {
      items.push({ key: 'preview', label: t('yu.storage.menu.preview'), icon: icon(EyeOutlined) });
    }
    items.push(
      {
        key: 'download',
        label:
          single && !single.isFolder
            ? t('yu.storage.menu.download')
            : single
              ? t('yu.storage.menu.zipDownload')
              : t('yu.storage.menu.zipDownloadN', { n: targets.length }),
        icon: icon(DownloadOutlined),
      },
      { key: 'share', label: t('yu.storage.menu.share'), icon: icon(ShareAltOutlined) },
      { type: 'divider' },
    );
    if (single) {
      items.push({ key: 'rename', label: t('yu.storage.menu.rename'), icon: icon(EditOutlined) });
    }
    items.push(
      { key: 'move', label: t('yu.storage.menu.move'), icon: icon(DragOutlined) },
      { key: 'copy', label: t('yu.storage.menu.copy'), icon: icon(CopyOutlined) },
      { key: 'copyPath', label: t('yu.storage.menu.copyPath'), icon: icon(LinkOutlined) },
      { type: 'divider' },
      {
        key: 'delete',
        label: single ? t('yu.common.delete') : t('yu.storage.menu.deleteN', { n: targets.length }),
        icon: icon(DeleteOutlined),
        danger: true,
      },
    );
    return items;
  }

  function onMenu(key: string, targets: Row[]) {
    const first = targets[0];
    switch (key) {
      case 'open':
        return openRow(first);
      case 'preview':
        return openPreview(first);
      case 'locate':
        return locate(first);
      case 'download':
        return downloadRows(targets);
      case 'share':
        return openShare(targets);
      case 'rename':
        return openNameModal('rename', first);
      case 'move':
        return openMove(targets, false);
      case 'copy':
        return openMove(targets, true);
      case 'copyPath':
        return copyText(
          targets.map((r) => `${bucketOf(r)}/${r.name}`).join('\n'),
          t('yu.storage.pathCopied'),
        );
      case 'delete':
        return confirmDelete(targets);
    }
  }

  // 右键菜单
  const ctx = reactive({ open: false, x: 0, y: 0, items: [] as MenuItems, targets: [] as Row[] });

  function openContextMenu(e: MouseEvent, record: Row) {
    e.preventDefault();
    ctx.open = false;
    nextTick(() => {
      const targets = targetsFor(record);
      Object.assign(ctx, {
        x: e.clientX,
        y: e.clientY,
        targets,
        items: menuItems(targets),
        open: true,
      });
    });
  }

  function onCtxOpenChange(open: boolean) {
    if (!open) ctx.open = false;
  }

  function onCtxMenu({ key }: { key: string | number }) {
    ctx.open = false;
    onMenu(String(key), ctx.targets);
  }

  function closeCtx() {
    if (ctx.open) ctx.open = false;
  }

  // ==================== 预览 / 下载 / 分享 / 移动 / 删除 ====================
  function openPreview(row: Row) {
    previewBucket.value = bucketOf(row);
    previewRef.value?.open(previewBucket.value, row.name);
  }

  async function downloadRows(rows: Row[]) {
    if (!rows.length) return;
    const bucket = bucketOf(rows[0]);
    if (rows.length === 1 && !rows[0].isFolder) {
      return triggerDownload(storageApi.downloadUrl(bucket, rows[0].name));
    }
    try {
      const { data } = await storageApi.createZip(
        bucket,
        rows.map((r) => r.name),
        currentPrefix.value,
      );
      triggerDownload(data.url);
      message.success(
        t('yu.storage.downloadStarted', {
          name: data.filename,
          n: formatCount(data.count),
          size: formatSize(data.size),
        }),
      );
    } catch (err) {
      message.error(t('yu.storage.downloadFailed', { msg: errMsg(err) }));
    }
  }

  function openShareKeys(bucket: string, keys: string[]) {
    shareRef.value?.open({ bucket, prefix: parentPrefix(keys[0]), paths: keys });
  }

  function openShare(rows: Row[]) {
    if (rows.length)
      openShareKeys(
        bucketOf(rows[0]),
        rows.map((r) => r.name),
      );
  }

  function openMove(rows: Row[], copy: boolean) {
    moveRef.value?.open({
      bucket: bucketName.value,
      prefix: currentPrefix.value,
      rows: rows.map((r) => ({ name: r.name, isFolder: r.isFolder })),
      copy,
    });
  }

  function onMoved({ srcBucket, dstBucket }: { srcBucket: string; dstBucket: string }) {
    selectedKeys.value = [];
    loadObjects();
    refreshUsage(srcBucket);
    if (dstBucket !== srcBucket) refreshUsage(dstBucket);
  }

  function confirmDelete(rows: Row[]) {
    const folderCount = rows.filter((r) => r.isFolder).length;
    const bucket = bucketName.value;
    const content = t('yu.storage.del.content', { days: stats.retention_days });
    Modal.confirm({
      title:
        rows.length === 1
          ? t('yu.storage.del.titleOne', { name: rows[0].displayName })
          : t('yu.storage.del.titleMany', { n: rows.length }),
      content: folderCount ? `${t('yu.storage.del.folderNote')}${content}` : content,
      okText: t('yu.common.delete'),
      okType: 'danger',
      cancelText: t('yu.common.cancel'),
      onOk: async () => {
        try {
          const result = await runJob(
            storageApi.deleteObjects(
              bucket,
              rows.map((r) => r.name),
            ),
            t('yu.storage.del.deleting'),
          );
          message.success(t('yu.storage.del.done', { n: result?.objects ?? 0 }));
          selectedKeys.value = selectedKeys.value.filter((k) => !rows.some((r) => r.name === k));
          if (bucket === bucketName.value) await loadObjects();
          refreshUsage(bucket, true);
        } catch (err) {
          message.error(t('yu.storage.deleteFailed', { msg: errMsg(err) }));
        }
      },
    });
  }

  async function onTrashChanged(entry: { bucket: string; kind: string }) {
    if (entry.kind === 'bucket') await reloadBuckets();
    if (entry.bucket === bucketName.value) await loadObjects();
    refreshUsage(entry.bucket, true);
  }

  // ==================== 生命周期 ====================
  // 页面被缓存后从菜单再进来时 URL 不带位置，补回去
  onActivated(() => {
    if (bucketName.value) syncUrl();
  });

  onMounted(() => {
    if (dirInput.value) dirInput.value.webkitdirectory = true;
    window.addEventListener('beforeunload', onBeforeUnload);
    window.addEventListener('scroll', closeCtx, true);
    window.addEventListener('resize', closeCtx);
    init();
  });

  onBeforeUnmount(() => {
    uploads.cancelAll();
    clearTimeout(statsTimer);
    window.removeEventListener('beforeunload', onBeforeUnload);
    window.removeEventListener('scroll', closeCtx, true);
    window.removeEventListener('resize', closeCtx);
  });
</script>

<style scoped lang="less">
  @keyframes row-flash {
    0%,
    100% {
      background: transparent;
    }

    50% {
      background: var(--accent-bg);
    }
  }

  // 铺满内容区（顶栏以下），左右两栏各自滚动，内容区本身不出滚动条；窗口太矮时才整体滚动
  .page {
    display: flex;
    flex: 1;
    gap: 16px;
    min-height: 520px;
    padding: 16px;
    overflow: hidden;
  }

  .panel-card {
    border: 1px solid var(--border-color);
    border-radius: var(--vben-radius);
    background: var(--bg-card);
    color: var(--text-primary);
  }

  .bucket-panel {
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    width: 280px;
    min-height: 0;
    padding: 16px;

    .bucket-filter {
      margin-top: 12px;

      :deep(.ant-input-affix-wrapper),
      :deep(input.ant-input) {
        min-width: 0;
      }
    }

    .bucket-list-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin: 16px 0 8px;
      color: var(--text-primary);
      font-weight: 600;

      .stats-refresh {
        color: var(--text-secondary);
        font-size: 12px;
        cursor: pointer;

        &:hover {
          color: var(--accent);
        }
      }
    }

    .bucket-menu {
      flex: 1;
      min-height: 0;
      overflow-y: auto;
      border: none;
      background: transparent;

      :deep(.ant-menu-item) {
        margin-bottom: 4px;
        border-radius: 6px;

        &:hover {
          background: var(--bg-hover);
        }

        // 选中态用浅色底 + 主色文字，四套主题下都可读
        &.ant-menu-item-selected {
          background: var(--accent-bg);
          color: var(--accent);
          font-weight: 600;
        }

        .bucket-item {
          display: flex;
          align-items: center;
          justify-content: space-between;
          gap: 8px;

          .bucket-name {
            overflow: hidden;
            text-overflow: ellipsis;
          }

          .bucket-size {
            flex-shrink: 0;
            color: var(--text-secondary);
            font-size: 12px;
            font-weight: 400;
          }
        }
      }
    }

    .bucket-footer {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      margin-top: 8px;
      padding-top: 10px;
      border-top: 1px solid var(--border-color);
      color: var(--text-secondary);
      font-size: 12px;

      a {
        flex-shrink: 0;
      }
    }
  }

  .file-panel {
    display: flex;
    position: relative;
    flex: 1;
    flex-direction: column;
    gap: 16px;
    min-width: 0;
    min-height: 0;
  }

  .bucket-header {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 20px;

    .bh-info {
      flex: 1;
      min-width: 0;
    }

    h2 {
      margin: 0;
      overflow: hidden;
      color: var(--text-primary);
      font-size: 24px;
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .bucket-meta {
      margin-top: 4px;
      color: var(--text-secondary);
      font-size: 14px;
    }

    .bh-actions {
      display: flex;
      flex-wrap: wrap;
      justify-content: flex-end;
      gap: 8px;
    }
  }

  .breadcrumb-toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    min-height: 32px;
    margin-bottom: 16px;

    .toolbar {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 8px;
    }

    .sel-info {
      margin-right: 4px;
      color: var(--text-secondary);
    }

    .search-box {
      width: 380px;

      // 登录页的全局 input 最小宽度会把搜索按钮挤出去
      :deep(.ant-input-affix-wrapper),
      :deep(input.ant-input) {
        min-width: 0;
      }

      .scope-select {
        width: 116px;
      }
    }
  }

  .search-banner {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--text-primary);

    a {
      margin-left: 8px;
    }
  }

  .file-name {
    display: flex;
    align-items: center;
    min-width: 0;
    cursor: pointer;

    .file-label {
      margin-left: 8px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    &:hover {
      color: var(--accent);
    }
  }

  .location {
    font-size: 12px;
  }

  .empty-state {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
  }

  .grow {
    flex: 1;
    min-height: 0;
    overflow: hidden auto;
  }

  .muted {
    margin-bottom: 8px;
    color: var(--text-secondary);
    font-size: 12px;
    word-break: break-all;
  }

  .name-error {
    margin-top: 6px;
    color: var(--error-color);
    font-size: 12px;
  }

  .hidden-input {
    display: none;
  }

  .ctx-anchor {
    position: fixed;
    width: 1px;
    height: 1px;
    pointer-events: none;
  }

  .drop-overlay {
    display: flex;
    position: absolute;
    z-index: 20;
    inset: 0;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    border: 2px dashed var(--accent);
    border-radius: 8px;
    background: rgba(var(--accent-rgb), 0.08);
    color: var(--accent);
    font-size: 16px;
    pointer-events: none;

    .drop-icon {
      font-size: 48px;
    }

    .drop-sub {
      color: var(--text-secondary);
      font-size: 12px;
    }
  }

  /* 工具栏按钮颜色 */
  .create-btn {
    &.upload-btn {
      border-color: var(--accent);
      background: var(--accent-bg);
      color: var(--accent);

      &:hover:not(:disabled) {
        border-color: var(--accent);
        background: var(--accent);
        color: var(--accent-contrast);
      }
    }

    &.folder-btn {
      border-color: var(--success-color);
      background: rgba(var(--hue-green-rgb), 0.08);
      color: var(--hue-green-text);

      &:hover:not(:disabled) {
        border-color: var(--success-color);
        background: var(--success-color);
        color: #fff;
      }
    }
  }

  /* 排序列的列体背景（antd 默认蓝调半透明）清掉，保持纯色 */
  .theme-table :deep(.ant-table-column-sort) {
    background: transparent !important;
  }

  /* 行尾 ⋯：悬停或菜单打开时才显示，避免每行一排按钮 */
  .theme-table :deep(.row-more) {
    transition: opacity 0.15s;
    opacity: 0;
  }

  .theme-table :deep(.ant-table-row:hover .row-more),
  .theme-table :deep(.row-more.ant-dropdown-open) {
    opacity: 1;
  }

  .theme-table :deep(.row-highlight > td) {
    animation: row-flash 1.5s ease-in-out 2;
  }
</style>
