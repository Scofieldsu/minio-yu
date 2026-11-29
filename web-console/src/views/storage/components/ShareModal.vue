<template>
  <a-modal v-model:open="state.open" :footer="null" :width="560" :mask-closable="!state.result">
    <template #title>
      <div class="share-title"
        ><ShareAltOutlined class="share-title-icon" /> {{ t('yu.storage.share.title') }}</div
      >
    </template>

    <div class="share-target">
      <FolderOutlined
        v-if="state.paths.length === 1 && state.paths[0].endsWith('/')"
        :style="{ color: FOLDER_COLOR }"
      />
      <PaperClipOutlined v-else />
      <span>{{ title }}</span>
    </div>

    <template v-if="!state.result">
      <p class="share-desc">{{ t('yu.storage.share.desc') }}</p>

      <div class="share-label">{{ t('yu.storage.share.ttl') }}</div>
      <a-radio-group v-model:value="state.ttl" button-style="solid">
        <a-radio-button v-for="opt in ttlOptions" :key="opt.value" :value="opt.value">{{
          opt.label
        }}</a-radio-button>
      </a-radio-group>

      <div class="share-label" style="margin-top: 16px">
        <a-checkbox v-model:checked="state.usePassword">{{
          t('yu.storage.share.usePassword')
        }}</a-checkbox>
      </div>
      <div v-if="state.usePassword" class="share-pw">
        <a-input
          v-model:value="state.password"
          :maxlength="8"
          style="width: 160px"
          :placeholder="t('yu.storage.share.passwordPlaceholder')"
        />
        <a-button @click="state.password = randomCode()">{{
          t('yu.storage.share.random')
        }}</a-button>
        <span v-if="pwError" class="pw-error">{{ pwError }}</span>
      </div>

      <div class="share-actions">
        <a-button @click="state.open = false">{{ t('yu.common.cancel') }}</a-button>
        <a-button type="primary" :loading="state.loading" :disabled="!!pwError" @click="create">{{
          t('yu.storage.share.create')
        }}</a-button>
      </div>
    </template>

    <template v-else>
      <a-result status="success" :title="t('yu.storage.share.created')" class="share-result">
        <template #subTitle>{{ expiresText(state.result) }}</template>
      </a-result>
      <div class="share-link-box">
        <span class="share-link-url" :title="state.result.url">{{ state.result.url }}</span>
        <a-button size="small" @click="copyText(state.result.url, t('yu.storage.share.linkCopied'))"
          ><CopyOutlined
        /></a-button>
      </div>
      <div v-if="state.result.password" class="share-code">
        {{ t('yu.storage.share.code') }}<strong>{{ state.result.password }}</strong>
      </div>
      <div class="share-actions">
        <a-button @click="manage">{{ t('yu.storage.share.manage') }}</a-button>
        <a-button type="primary" @click="copyAll"
          ><CopyOutlined />
          {{
            state.result.password
              ? t('yu.storage.share.copyLinkAndCode')
              : t('yu.storage.share.copyLink')
          }}</a-button
        >
      </div>
    </template>
  </a-modal>
</template>

<script setup lang="ts">
  import { computed, reactive } from 'vue';
  import { message } from 'ant-design-vue';
  import {
    CopyOutlined,
    FolderOutlined,
    PaperClipOutlined,
    ShareAltOutlined,
  } from '@ant-design/icons-vue';
  import * as storageApi from '@/api/storage';
  import type { ShareRecord } from '@/api/storage';
  import { errMsg } from '@/api/http';
  import { useI18n } from '@/hooks/web/useI18n';
  import { copyText } from '@/utils/copyTextToClipboard';
  import { FOLDER_COLOR, baseName, formatDate, shareTitle } from '../utils';

  const emit = defineEmits<{ (e: 'manage'): void }>();

  const { t } = useI18n();

  const TTL_VALUES = [3600, 86400, 604800, 2592000, 0];
  const TTL_LABELS: Record<number, string> = {
    3600: 'yu.storage.ttl.hour1',
    86400: 'yu.storage.ttl.day1',
    604800: 'yu.storage.ttl.day7',
    2592000: 'yu.storage.ttl.day30',
    0: 'yu.storage.ttl.forever',
  };
  const TTL_KEY = 'yu-storage-share-ttl';
  const CODE_CHARS = 'abcdefghjkmnpqrstuvwxyz23456789';

  const ttlOptions = computed(() => TTL_VALUES.map((v) => ({ value: v, label: t(TTL_LABELS[v]) })));

  const state = reactive({
    open: false,
    bucket: '',
    prefix: '',
    paths: [] as string[],
    ttl: 86400,
    usePassword: false,
    password: '',
    loading: false,
    result: null as ShareRecord | null,
  });

  const title = computed(() =>
    state.paths.length === 1
      ? baseName(state.paths[0])
      : t('yu.storage.share.titleMany', {
          name: baseName(state.paths[0] || ''),
          n: state.paths.length,
        }),
  );

  const pwError = computed(() =>
    state.usePassword && !/^[A-Za-z0-9]{4,8}$/.test(state.password)
      ? t('yu.storage.share.passwordRule')
      : '',
  );

  function randomCode() {
    return Array.from(
      { length: 4 },
      () => CODE_CHARS[Math.floor(Math.random() * CODE_CHARS.length)],
    ).join('');
  }

  function expiresText(rec: ShareRecord) {
    return rec.expires_at
      ? t('yu.storage.share.expiresAt', { time: formatDate(rec.expires_at) })
      : t('yu.storage.share.forever');
  }

  function open(opts: { bucket: string; prefix: string; paths: string[] }) {
    const stored = localStorage.getItem(TTL_KEY);
    const ttl = stored === null ? NaN : Number(stored);
    Object.assign(state, {
      ...opts,
      open: true,
      ttl: TTL_VALUES.includes(ttl) ? ttl : 86400,
      usePassword: false,
      password: randomCode(),
      loading: false,
      result: null,
    });
  }

  async function create() {
    localStorage.setItem(TTL_KEY, String(state.ttl));
    state.loading = true;
    try {
      const { data } = await storageApi.createShare(state.bucket, {
        paths: state.paths,
        prefix: state.prefix,
        ttl: state.ttl,
        password: state.usePassword ? state.password : '',
      });
      state.result = data;
    } catch (err) {
      message.error(t('yu.storage.share.createFailed', { msg: errMsg(err) }));
    } finally {
      state.loading = false;
    }
  }

  function copyAll() {
    const r = state.result!;
    const text = r.password
      ? t('yu.storage.share.copyText', { title: shareTitle(r), url: r.url, code: r.password })
      : r.url;
    copyText(text, t('yu.common.copied'));
  }

  function manage() {
    state.open = false;
    emit('manage');
  }

  defineExpose({ open });
</script>

<style scoped lang="less">
  .share-title {
    display: flex;
    align-items: center;
    gap: 8px;

    .share-title-icon {
      color: var(--hue-green-text);
    }
  }

  .share-target {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
    padding: 8px 12px;
    border-radius: 6px;
    background: var(--bg-card-alt);
    word-break: break-all;
  }

  .share-desc {
    margin-bottom: 16px;
    color: var(--text-secondary);
    font-size: 13px;
  }

  .share-label {
    margin-bottom: 8px;
    color: var(--text-primary);
    font-weight: 600;
  }

  .share-pw {
    display: flex;
    align-items: center;
    gap: 8px;

    // 登录页的全局 input 最小宽度会把输入框撑宽
    :deep(input.ant-input) {
      min-width: 0;
    }

    .pw-error {
      color: var(--error-color);
      font-size: 12px;
    }
  }

  .share-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 24px;
  }

  .share-result {
    padding: 8px 0 16px;
  }

  .share-link-box {
    display: flex;
    align-items: center;
    gap: 8px;

    .share-link-url {
      flex: 1;
      padding: 4px 8px;
      overflow: hidden;
      border: 1px solid var(--border-input);
      border-radius: 4px;
      background: var(--bg-input);
      font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
      font-size: 13px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .share-code {
    margin-top: 10px;

    strong {
      color: var(--text-primary);
      font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
      font-size: 16px;
      letter-spacing: 2px;
    }
  }
</style>
