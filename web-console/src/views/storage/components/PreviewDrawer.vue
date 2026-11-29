<template>
  <a-drawer v-model:open="state.open" :width="760" :title="baseName(state.key)" destroy-on-close>
    <template #extra>
      <a-space>
        <a-button @click="copyPath"><CopyOutlined /> {{ t('yu.storage.menu.copyPath') }}</a-button>
        <a-button @click="emit('share', state.key)"
          ><ShareAltOutlined /> {{ t('yu.storage.menu.share') }}</a-button
        >
        <a-button type="primary" @click="download"
          ><DownloadOutlined /> {{ t('yu.storage.menu.download') }}</a-button
        >
      </a-space>
    </template>

    <a-descriptions :column="2" size="small" bordered class="detail-box">
      <a-descriptions-item :label="t('yu.storage.preview.location')" :span="2"
        >{{ state.bucket }}/{{ state.key }}</a-descriptions-item
      >
      <a-descriptions-item :label="t('yu.storage.columns.size')">
        {{
          info
            ? t('yu.storage.preview.sizeBytes', {
                size: formatSize(info.size),
                bytes: formatCount(info.size),
              })
            : '-'
        }}
      </a-descriptions-item>
      <a-descriptions-item :label="t('yu.storage.preview.type')">{{
        info?.contentType || '-'
      }}</a-descriptions-item>
      <a-descriptions-item :label="t('yu.storage.columns.modified')">{{
        formatDate(info?.lastModified)
      }}</a-descriptions-item>
      <a-descriptions-item :label="t('yu.storage.preview.uploader')">{{
        uploaderText
      }}</a-descriptions-item>
      <a-descriptions-item :label="info?.md5 ? 'MD5' : 'ETag'" :span="2">
        <span class="mono">{{ info?.md5 || info?.etag || '-' }}</span>
        <a-tooltip v-if="info && !info.md5" :title="t('yu.storage.preview.etagHint')">
          <InfoCircleOutlined class="hint-icon" />
        </a-tooltip>
      </a-descriptions-item>
    </a-descriptions>

    <div class="preview-box">
      <a-spin :spinning="state.loading">
        <template v-if="state.error">
          <a-result status="warning" :title="state.error" />
        </template>
        <template v-else-if="kind === 'image' && state.url">
          <div class="media-wrap"><img :src="state.url" :alt="baseName(state.key)" /></div>
        </template>
        <template v-else-if="kind === 'video' && state.url">
          <video :src="state.url" controls class="media"></video>
        </template>
        <template v-else-if="kind === 'audio' && state.url">
          <audio :src="state.url" controls style="width: 100%"></audio>
        </template>
        <template v-else-if="kind === 'pdf' && state.url">
          <iframe :src="state.url" class="pdf-frame"></iframe>
        </template>
        <template v-else-if="kind === 'text' && state.text">
          <div v-if="state.text.binary" class="no-preview">{{
            t('yu.storage.preview.binary')
          }}</div>
          <template v-else>
            <div class="text-meta">
              {{ t('yu.storage.preview.encoding', { encoding: state.text.encoding || '-' }) }}
              <template v-if="state.text.truncated">
                · {{ t('yu.storage.preview.truncated') }}</template
              >
            </div>
            <pre class="text-body">{{ state.text.text }}</pre>
          </template>
        </template>
        <div v-else-if="!state.loading && !kind" class="no-preview">{{
          t('yu.storage.preview.unsupported')
        }}</div>
      </a-spin>
    </div>
  </a-drawer>
</template>

<script setup lang="ts">
  import { computed, reactive, ref } from 'vue';
  import {
    CopyOutlined,
    DownloadOutlined,
    InfoCircleOutlined,
    ShareAltOutlined,
  } from '@ant-design/icons-vue';
  import * as storageApi from '@/api/storage';
  import type { ObjectStat, TextPreview } from '@/api/storage';
  import { errMsg } from '@/api/http';
  import { useI18n } from '@/hooks/web/useI18n';
  import { copyText } from '@/utils/copyTextToClipboard';
  import {
    baseName,
    formatCount,
    formatDate,
    formatSize,
    previewKind,
    triggerDownload,
  } from '../utils';

  const emit = defineEmits<{ (e: 'share', key: string): void }>();

  const { t } = useI18n();

  const state = reactive({
    open: false,
    bucket: '',
    key: '',
    url: '',
    text: null as TextPreview | null,
    loading: false,
    error: '',
  });
  const info = ref<ObjectStat | null>(null);
  let seq = 0;

  const kind = computed(() => previewKind(baseName(state.key)));
  const uploaderText = computed(() => {
    if (!info.value?.uploader) return '-';
    const { uploader, uploaderName } = info.value;
    return uploaderName && uploaderName !== uploader ? `${uploaderName} (${uploader})` : uploader;
  });

  async function open(bucket: string, key: string) {
    const my = ++seq;
    Object.assign(state, {
      open: true,
      bucket,
      key,
      url: '',
      text: null,
      loading: true,
      error: '',
    });
    info.value = null;
    const k = previewKind(baseName(key));
    try {
      const [stat, text] = await Promise.all([
        storageApi.statObject(bucket, key),
        k === 'text' ? storageApi.previewText(bucket, key) : Promise.resolve(null),
      ]);
      if (my !== seq) return;
      info.value = stat.data;
      if (text) state.text = text.data;
      else if (k) state.url = storageApi.downloadUrl(bucket, key, true);
    } catch (err) {
      if (my === seq) state.error = t('yu.storage.preview.loadFailed', { msg: errMsg(err) });
    } finally {
      if (my === seq) state.loading = false;
    }
  }

  function download() {
    triggerDownload(storageApi.downloadUrl(state.bucket, state.key));
  }

  function copyPath() {
    copyText(`${state.bucket}/${state.key}`, t('yu.storage.pathCopied'));
  }

  defineExpose({ open });
</script>

<style scoped lang="less">
  .detail-box {
    margin-bottom: 16px;
    word-break: break-all;
  }

  .mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px;
  }

  .hint-icon {
    margin-left: 6px;
    color: var(--text-secondary);
  }

  .preview-box {
    min-height: 200px;
  }

  .media-wrap {
    padding: 12px;
    border-radius: 6px;
    background: var(--bg-card-alt);
    text-align: center;

    img {
      max-width: 100%;
      max-height: 70vh;
    }
  }

  .media {
    width: 100%;
    max-height: 70vh;
    border-radius: 6px;
    background: var(--bg-card-alt);
  }

  .pdf-frame {
    width: 100%;
    height: 72vh;
    border: 1px solid var(--border-color);
    border-radius: 6px;
  }

  .text-meta {
    margin-bottom: 6px;
    color: var(--text-secondary);
    font-size: 12px;
  }

  .text-body {
    max-height: 62vh;
    margin: 0;
    padding: 12px;
    overflow: auto;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    background: var(--bg-card-alt);
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px;
    line-height: 1.5;
    word-break: break-all;
    white-space: pre-wrap;
  }

  .no-preview {
    padding: 60px 0;
    color: var(--text-secondary);
    text-align: center;
  }
</style>
