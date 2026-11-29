<template>
  <div class="share-page">
    <header class="share-header">
      <div class="brand"><CloudServerOutlined class="brand-icon" />MinIO Yu</div>
      <AppLocalePicker class="share-locale" :reload="false" />
    </header>

    <main class="share-main">
      <div class="share-card" :class="{ wide: isFolderView }">
        <div v-if="state.loading && !view && !state.error" class="share-loading">
          <a-spin size="large" />
        </div>

        <a-result
          v-else-if="state.error"
          :status="
            state.error === 'notFound' ? '404' : state.error === 'gone' ? 'warning' : 'error'
          "
          :title="errorTitle"
          :sub-title="errorDesc"
        >
          <template v-if="state.error === 'other'" #extra>
            <a-button type="primary" @click="load(currentPrefix)">{{
              t('yu.share.retry')
            }}</a-button>
          </template>
        </a-result>

        <!-- 提取码 -->
        <div v-else-if="view && needsPassword" class="pw-box">
          <LockOutlined class="pw-icon" />
          <div class="share-title">{{ shareTitle(view) }}</div>
          <div class="share-sub">{{ t('yu.share.passwordDesc') }}</div>
          <div class="pw-form">
            <a-input
              v-model:value="pw.value"
              :maxlength="8"
              size="large"
              class="pw-input"
              :status="pw.error ? 'error' : ''"
              :placeholder="t('yu.share.passwordPlaceholder')"
              @press-enter="submitPassword"
            />
            <a-button
              type="primary"
              size="large"
              :loading="pw.loading"
              :disabled="!pwValid"
              @click="submitPassword"
              >{{ t('yu.share.submit') }}</a-button
            >
          </div>
          <div v-if="pw.error" class="pw-error">{{ pw.error }}</div>
          <div class="share-sub expires">{{ expiresText }}</div>
        </div>

        <!-- 单个文件 -->
        <div v-else-if="view && view.single_file" class="file-box">
          <component
            :is="getFileIcon(singleName)"
            class="file-icon"
            :style="{ color: getFileIconColor(singleName) }"
          />
          <div class="share-title">{{ singleName }}</div>
          <div class="share-sub">
            <template v-if="singleRow?.size !== undefined"
              >{{ formatSize(singleRow.size) }} · </template
            >{{ expiresText }}
          </div>
          <a-button
            type="primary"
            size="large"
            :disabled="!singleRow"
            class="file-download"
            @click="singleRow && download(singleRow)"
          >
            <DownloadOutlined /> {{ t('yu.share.download') }}
          </a-button>
        </div>

        <!-- 文件夹 / 多个文件 -->
        <div v-else-if="view" class="folder-box">
          <div class="folder-head">
            <div class="folder-info">
              <div class="share-title">
                <FolderOpenOutlined :style="{ color: FOLDER_COLOR }" /> {{ shareTitle(view) }}
              </div>
              <div class="share-sub">{{ expiresText }}</div>
            </div>
            <a-button type="primary" :disabled="!rows.length" @click="downloadZip">
              <FileZipOutlined />
              {{ currentPrefix ? t('yu.share.downloadFolder') : t('yu.share.downloadAll') }}
            </a-button>
          </div>

          <a-breadcrumb v-if="crumbs.length > 1" class="crumbs">
            <a-breadcrumb-item v-for="(c, i) in crumbs" :key="c.prefix + i">
              <span v-if="i === crumbs.length - 1" class="crumb-current">{{
                c.name || t('yu.share.allFiles')
              }}</span>
              <a v-else @click="load(c.prefix)">{{ c.name || t('yu.share.allFiles') }}</a>
            </a-breadcrumb-item>
          </a-breadcrumb>

          <a-table
            :data-source="rows"
            :columns="columns"
            :loading="state.loading"
            row-key="key"
            size="small"
            :pagination="rows.length > 50 ? { pageSize: 50, showSizeChanger: false } : false"
            :locale="{ emptyText: t('yu.share.empty') }"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'name'">
                <div class="row-name" @click="openRow(record)">
                  <FolderOutlined v-if="record.folder" :style="{ color: FOLDER_COLOR }" />
                  <component
                    :is="getFileIcon(record.name)"
                    v-else
                    :style="{ color: getFileIconColor(record.name) }"
                  />
                  <span class="row-label">{{ record.name }}</span>
                </div>
              </template>
              <template v-else-if="column.key === 'size'">
                {{ record.folder ? '-' : formatSize(record.size) }}
              </template>
              <template v-else-if="column.key === 'modified'">
                {{ record.lastModified ? formatDate(record.lastModified) : '-' }}
              </template>
              <template v-else-if="column.key === 'actions'">
                <a-button v-if="!record.folder" type="link" size="small" @click="download(record)">
                  <DownloadOutlined /> {{ t('yu.share.download') }}
                </a-button>
              </template>
            </template>
          </a-table>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
  import { computed, reactive, ref, watch } from 'vue';
  import { useRoute } from 'vue-router';
  import { message } from 'ant-design-vue';
  import {
    CloudServerOutlined,
    DownloadOutlined,
    FileZipOutlined,
    FolderOpenOutlined,
    FolderOutlined,
    LockOutlined,
  } from '@ant-design/icons-vue';
  import { AppLocalePicker } from '@/components/Application';
  import { errMsg, httpStatus } from '@/api/http';
  import { getShare, shareDownloadUrl, shareZipUrl, verifyShare } from '@/api/share';
  import type { ShareRow, ShareView } from '@/api/share';
  import { useI18n } from '@/hooks/web/useI18n';
  import {
    FOLDER_COLOR,
    formatDate,
    formatSize,
    getFileIcon,
    getFileIconColor,
    shareTitle,
    triggerDownload,
  } from '@/views/storage/utils';

  defineOptions({ name: 'PublicShare' });

  type ErrorKind = '' | 'notFound' | 'gone' | 'other';

  const { t } = useI18n();
  const route = useRoute();

  const view = ref<ShareView | null>(null);
  const state = reactive({ loading: false, error: '' as ErrorKind, errorText: '' });
  const pw = reactive({ value: '', loading: false, error: '' });
  let seq = 0;

  const code = computed(() => String(route.params.code || ''));
  const needsPassword = computed(() => !!view.value?.needs_password && !view.value.rows);
  const rows = computed(() => view.value?.rows || []);
  const crumbs = computed(() => view.value?.crumbs || []);
  const currentPrefix = computed(() => view.value?.prefix || '');
  const isFolderView = computed(
    () => !!view.value && !needsPassword.value && !view.value.single_file && !state.error,
  );
  const singleRow = computed<ShareRow | undefined>(() => rows.value.find((r) => !r.folder));
  const singleName = computed(() => singleRow.value?.name || view.value?.title || '');
  const pwValid = computed(() => /^[A-Za-z0-9]{4,8}$/.test(pw.value));

  const expiresText = computed(() =>
    view.value?.expires_at
      ? t('yu.share.expiresAt', { time: formatDate(view.value.expires_at) })
      : t('yu.share.forever'),
  );

  const errorTitle = computed(() => {
    if (state.error === 'notFound') return t('yu.share.notFound');
    if (state.error === 'gone') return t('yu.share.gone');
    return t('yu.share.loadFailed');
  });

  const errorDesc = computed(() => {
    if (state.error === 'notFound') return t('yu.share.notFoundDesc');
    if (state.error === 'gone') return t('yu.share.goneDesc');
    return state.errorText;
  });

  const columns = computed(() => [
    { title: t('yu.share.name'), key: 'name', ellipsis: true },
    { title: t('yu.share.size'), key: 'size', width: 120 },
    { title: t('yu.share.modified'), key: 'modified', width: 180 },
    { title: '', key: 'actions', width: 100, align: 'right' },
  ]);

  async function load(prefix = '') {
    const my = ++seq;
    const c = code.value;
    if (!c) {
      state.error = 'notFound';
      return;
    }
    state.loading = true;
    try {
      const data = await getShare(c, prefix);
      if (my !== seq) return;
      view.value = data;
      state.error = '';
    } catch (err) {
      if (my !== seq) return;
      const status = httpStatus(err);
      if (status === 404) state.error = 'notFound';
      else if (status === 410) state.error = 'gone';
      else if (view.value && !needsPassword.value) {
        // 浏览子目录失败时保留当前列表
        message.error(errMsg(err));
      } else {
        state.error = 'other';
        state.errorText = errMsg(err);
      }
    } finally {
      if (my === seq) state.loading = false;
    }
  }

  async function submitPassword() {
    if (!pwValid.value || pw.loading) return;
    pw.loading = true;
    pw.error = '';
    try {
      await verifyShare(code.value, pw.value);
      await load('');
    } catch (err) {
      const status = httpStatus(err);
      if (status === 403) pw.error = t('yu.share.wrongPassword');
      else if (status === 429) pw.error = t('yu.share.tooMany');
      else if (status === 404) state.error = 'notFound';
      else if (status === 410) state.error = 'gone';
      else pw.error = errMsg(err);
    } finally {
      pw.loading = false;
    }
  }

  function openRow(row: ShareRow) {
    if (row.folder) load(row.key);
    else download(row);
  }

  function download(row: ShareRow) {
    triggerDownload(shareDownloadUrl(code.value, row.key));
  }

  function downloadZip() {
    triggerDownload(shareZipUrl(code.value, currentPrefix.value));
  }

  watch(
    code,
    () => {
      view.value = null;
      Object.assign(state, { error: '', errorText: '' });
      Object.assign(pw, { value: '', loading: false, error: '' });
      load('');
    },
    { immediate: true },
  );
</script>

<style lang="less" scoped>
  .share-page {
    display: flex;
    flex-direction: column;
    height: 100%;
    overflow-y: auto;
    background: var(--bg-page);
    color: var(--text-primary);
  }

  .share-header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    height: 56px;
    padding: 0 24px;
    border-bottom: 1px solid var(--header-border);
    background: var(--bg-card);
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--text-primary);
    font-family: var(--font-heading);
    font-size: 18px;
    font-weight: 700;
    letter-spacing: 1px;

    .brand-icon {
      color: var(--hue-green);
      font-size: 22px;
    }
  }

  .share-locale {
    padding: 4px 10px;
    border: 1px solid var(--border-color);
    border-radius: var(--vben-radius);
    color: var(--text-primary);
  }

  .share-main {
    display: flex;
    flex: 1;
    align-items: flex-start;
    justify-content: center;
    padding: 48px 16px;
  }

  .share-card {
    width: 480px;
    max-width: 100%;
    padding: 32px;
    border: 1px solid var(--border-color);
    border-radius: var(--vben-radius-lg);
    background: var(--bg-card);

    &.wide {
      width: 960px;
      padding: 24px;
    }
  }

  .share-loading {
    display: flex;
    justify-content: center;
    padding: 48px 0;
  }

  .share-title {
    color: var(--text-primary);
    font-size: 18px;
    font-weight: 600;
    word-break: break-all;
  }

  .share-sub {
    margin-top: 6px;
    color: var(--text-secondary);
    font-size: 13px;
  }

  .pw-box,
  .file-box {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
  }

  .pw-icon,
  .file-icon {
    margin-bottom: 16px;
    font-size: 48px;
  }

  .pw-icon {
    color: var(--text-secondary);
  }

  .pw-form {
    display: flex;
    gap: 8px;
    width: 100%;
    margin-top: 24px;

    .pw-input {
      flex: 1;
      min-width: 0;
      letter-spacing: 2px;
    }
  }

  .pw-error {
    align-self: flex-start;
    margin-top: 8px;
    color: var(--error-color);
    font-size: 13px;
  }

  .expires {
    margin-top: 20px;
  }

  .file-download {
    min-width: 200px;
    margin-top: 28px;
  }

  .folder-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 16px;

    .folder-info {
      min-width: 0;
    }
  }

  .crumbs {
    margin-bottom: 12px;

    .crumb-current {
      color: var(--text-primary);
    }
  }

  .row-name {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    cursor: pointer;

    .row-label {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    &:hover {
      color: var(--accent);
    }
  }
</style>
