<template>
  <Dropdown v-model:open="open" :trigger="['click']" placement="bottomRight">
    <span v-bind="$attrs" :class="prefixCls" title="外链直达">
      <AppstoreOutlined />
    </span>
    <template #overlay>
      <div :class="`${prefixCls}-panel`">
        <div class="panel-title">外链直达</div>
        <div v-if="links.length" class="panel-grid">
          <a
            v-for="link in links"
            :key="link.id"
            class="panel-link"
            :href="link.url"
            :title="link.url"
            target="_blank"
            rel="noopener noreferrer"
            @click="open = false"
          >
            <span class="link-icon">
              <Icon :icon="link.icon || 'ion:open-outline'" :size="20" />
            </span>
            <span class="link-title">{{ link.title }}</span>
          </a>
        </div>
        <div v-else class="panel-empty">还没有可用的外链</div>
        <div class="panel-footer" @click="manage">
          <SettingOutlined />
          <span>管理外链</span>
        </div>
      </div>
    </template>
  </Dropdown>
</template>

<script lang="ts" setup>
  import { computed, onMounted, ref } from 'vue';
  import { useRouter } from 'vue-router';
  import { Dropdown } from 'ant-design-vue';
  import { AppstoreOutlined, SettingOutlined } from '@ant-design/icons-vue';
  import Icon from '@/components/Icon/Icon.vue';
  import { useDesign } from '@/hooks/web/useDesign';
  import { useExternalStore } from '@/store/modules/external';

  defineOptions({ name: 'AppLauncher', inheritAttrs: false });

  const { prefixCls } = useDesign('app-launcher');
  const router = useRouter();
  const externalStore = useExternalStore();

  const open = ref(false);
  const links = computed(() => externalStore.getLinks);

  onMounted(() => externalStore.loadLinks());

  function manage() {
    open.value = false;
    router.push('/system/links');
  }
</script>

<style lang="less" scoped>
  @prefix-cls: ~'@{namespace}-app-launcher';

  .@{prefix-cls} {
    font-size: 16px;
    cursor: pointer;
  }

  .@{prefix-cls}-panel {
    width: 316px;
    padding: 6px;
    border-radius: 10px;
    background: var(--bg-popup);
    box-shadow: var(--shadow-popup);

    .panel-title {
      padding: 6px 10px 8px;
      color: var(--text-muted);
      font-size: 12px;
    }

    .panel-grid {
      display: grid;
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 2px;
    }

    .panel-link {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 6px;
      padding: 10px 4px 8px;
      transition: background-color 150ms ease-out;
      border-radius: 8px;
      color: var(--text-primary);

      &:hover {
        background: var(--bg-hover);

        .link-icon {
          border-color: rgba(var(--accent-rgb), 0.4);
          color: var(--accent);
        }
      }
    }

    .link-icon {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 40px;
      height: 40px;
      transition:
        color 150ms ease-out,
        border-color 150ms ease-out;
      border: 1px solid var(--border-color);
      border-radius: 10px;
      background: var(--bg-card-alt);
      color: var(--text-secondary);
    }

    .link-title {
      max-width: 100%;
      overflow: hidden;
      font-size: 12px;
      line-height: 16px;
      text-align: center;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .panel-empty {
      padding: 20px 10px;
      color: var(--text-muted);
      font-size: 12px;
      text-align: center;
    }

    .panel-footer {
      display: flex;
      align-items: center;
      justify-content: center;
      gap: 6px;
      margin-top: 6px;
      padding: 8px 10px;
      transition: background-color 150ms ease-out;
      border-top: 1px solid var(--border-light);
      color: var(--text-secondary);
      font-size: 12px;
      cursor: pointer;

      &:hover {
        background: var(--bg-hover);
        color: var(--text-primary);
      }
    }
  }

  html[data-app-theme='ink'] .@{prefix-cls}-panel .panel-link:hover .link-icon {
    border-color: rgba(var(--fg-rgb), 0.35);
    color: var(--text-primary);
  }
</style>
