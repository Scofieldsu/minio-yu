<script lang="tsx">
  import { defineComponent, ref, unref } from 'vue';
  import { Tooltip } from 'ant-design-vue';
  import { SearchOutlined } from '@ant-design/icons-vue';
  import { useEventListener } from '@vueuse/core';
  import AppSearchModal from './AppSearchModal.vue';
  import { useI18n } from '@/hooks/web/useI18n';

  const isMac = /Mac|iPhone|iPad/.test(navigator.platform);

  export default defineComponent({
    name: 'AppSearch',
    setup() {
      const showModal = ref(false);
      const { t } = useI18n();

      function changeModal(show: boolean) {
        showModal.value = show;
      }

      useEventListener(window, 'keydown', (e: KeyboardEvent) => {
        if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
          e.preventDefault();
          changeModal(true);
        }
      });

      return () => {
        return (
          <div class="p-1 app-search-trigger" onClick={changeModal.bind(null, true)}>
            <Tooltip>
              {{
                title: () => t('common.searchText'),
                default: () => (
                  <span class="app-search-trigger__inner">
                    <SearchOutlined />
                    <kbd class="app-search-trigger__kbd">{isMac ? '⌘K' : 'Ctrl K'}</kbd>
                  </span>
                ),
              }}
            </Tooltip>
            <AppSearchModal onClose={changeModal.bind(null, false)} visible={unref(showModal)} />
          </div>
        );
      };
    },
  });
</script>

<style lang="less">
  .app-search-trigger__inner {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .app-search-trigger__kbd {
    padding: 1px 5px;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    background: var(--bg-card-alt);
    color: var(--text-muted);
    font-family: inherit;
    font-size: 11px;
    line-height: 16px;
  }
</style>
