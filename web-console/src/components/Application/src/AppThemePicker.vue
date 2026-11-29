<template>
  <div v-if="variant === 'cards'" :class="`${prefixCls}-cards`">
    <button
      v-for="item in APP_THEME_LIST"
      :key="item.key"
      type="button"
      :class="[`${prefixCls}-card`, { 'is-active': item.key === getAppTheme }]"
      @click="select(item.key, $event)"
    >
      <span :class="`${prefixCls}-thumb ${prefixCls}-thumb--lg`" :style="thumbStyle(item)">
        <span class="thumb-header" :style="{ background: item.preview.header }">
          <i :style="{ background: item.preview.accent }"></i>
        </span>
        <span class="thumb-card" :style="{ background: item.preview.card }">
          <i :style="{ background: item.preview.text }"></i>
          <i class="short" :style="{ background: item.preview.text }"></i>
        </span>
      </span>
      <span class="card-name">
        {{ themeName(item) }}
        <CheckCircleFilled v-if="item.key === getAppTheme" class="card-check" />
      </span>
      <span v-if="!isEn" class="card-en">{{ item.en }}</span>
    </button>
    <div :class="`${prefixCls}-cards-desc`">{{ themeDesc(current) }}</div>
  </div>

  <Dropdown
    v-else-if="getShowDarkModeToggle"
    v-model:open="open"
    :trigger="['click']"
    placement="bottomRight"
  >
    <span v-bind="$attrs" :class="prefixCls" :title="`${t('yu.theme.title')}: ${themeName(current)}`">
      <span :class="`${prefixCls}-swatch`" :style="swatchStyle(current)"></span>
      <span :class="`${prefixCls}-label`">{{ themeName(current) }}</span>
      <DownOutlined :class="`${prefixCls}-caret`" />
    </span>
    <template #overlay>
      <div :class="`${prefixCls}-panel`">
        <div class="panel-title">{{ t('yu.theme.title') }}</div>
        <div
          v-for="item in APP_THEME_LIST"
          :key="item.key"
          :class="['panel-option', { 'is-active': item.key === getAppTheme }]"
          @click="select(item.key, $event)"
        >
          <span :class="`${prefixCls}-thumb`" :style="thumbStyle(item)">
            <span class="thumb-header" :style="{ background: item.preview.header }">
              <i :style="{ background: item.preview.accent }"></i>
            </span>
            <span class="thumb-card" :style="{ background: item.preview.card }">
              <i :style="{ background: item.preview.text }"></i>
              <i class="short" :style="{ background: item.preview.text }"></i>
            </span>
          </span>
          <span class="option-meta">
            <span class="option-name">
              {{ themeName(item) }}<em v-if="!isEn">{{ item.en }}</em>
            </span>
            <span class="option-desc">{{ themeDesc(item) }}</span>
          </span>
          <CheckOutlined v-if="item.key === getAppTheme" class="option-check" />
        </div>
      </div>
    </template>
  </Dropdown>
</template>

<script lang="ts" setup>
  import { computed, nextTick, ref } from 'vue';
  import { Dropdown } from 'ant-design-vue';
  import { CheckCircleFilled, CheckOutlined, DownOutlined } from '@ant-design/icons-vue';
  import { AppThemeEnum } from '@/enums/appEnum';
  import { useRootSetting } from '@/hooks/setting/useRootSetting';
  import { useDesign } from '@/hooks/web/useDesign';
  import { useI18n } from '@/hooks/web/useI18n';
  import { useLocale } from '@/locales/useLocale';
  import { applyAppTheme } from '@/logics/theme/appTheme';
  import { APP_THEME_LIST, type AppThemeMeta, getAppThemeMeta } from '@/settings/themeSetting';

  defineOptions({ name: 'AppThemePicker', inheritAttrs: false });

  withDefaults(defineProps<{ variant?: 'dropdown' | 'cards' }>(), { variant: 'dropdown' });

  const { prefixCls } = useDesign('app-theme-picker');
  const { getAppTheme, setAppTheme, getShowDarkModeToggle } = useRootSetting();

  const { t } = useI18n();
  const { getLocale } = useLocale();
  const isEn = computed(() => getLocale.value === 'en');
  const themeName = (item: AppThemeMeta) => (isEn.value ? item.en : item.name);
  const themeDesc = (item: AppThemeMeta) => (isEn.value ? item.descEn : item.desc);

  const open = ref(false);
  const current = computed(() => getAppThemeMeta(getAppTheme.value));

  // 预览色是各主题自身的固定颜色，不随当前主题变化
  function thumbStyle(item: AppThemeMeta) {
    return { background: item.preview.page };
  }

  function swatchStyle(item: AppThemeMeta) {
    return {
      background: `linear-gradient(135deg, ${item.preview.card} 0 50%, ${item.preview.accent} 50% 100%)`,
    };
  }

  type ViewTransitionDocument = Document & {
    startViewTransition?: (update: () => Promise<void>) => { ready: Promise<void> };
  };

  // 新主题从点击处圆形展开（View Transitions），水墨放慢一些，像墨晕开；
  // 浏览器不支持或系统要求减少动态效果时直接切换
  function select(theme: AppThemeEnum, e?: MouseEvent) {
    open.value = false;
    if (theme === getAppTheme.value) return;
    const apply = () => {
      setAppTheme(theme);
      applyAppTheme(theme);
    };
    const doc = document as ViewTransitionDocument;
    if (!doc.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) {
      apply();
      return;
    }
    const x = e?.clientX ?? innerWidth / 2;
    const y = e?.clientY ?? 0;
    const radius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
    const transition = doc.startViewTransition(async () => {
      apply();
      await nextTick();
    });
    transition.ready
      .then(() => {
        document.documentElement.animate(
          { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] },
          {
            duration: theme === AppThemeEnum.INK ? 600 : 400,
            easing: 'cubic-bezier(0.2, 0.7, 0.2, 1)',
            pseudoElement: '::view-transition-new(root)',
          },
        );
      })
      .catch(() => undefined);
  }
</script>

<style lang="less" scoped>
  @prefix-cls: ~'@{namespace}-app-theme-picker';

  .@{prefix-cls} {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 28px;
    padding: 0 10px;
    border-radius: 14px;
    font-size: 12px;
    cursor: pointer;
    user-select: none;

    &-swatch {
      width: 12px;
      height: 12px;
      border-radius: 50%;
      box-shadow: 0 0 0 1px rgba(var(--fg-rgb), 0.18);
    }

    &-label {
      font-size: 13px;
      line-height: 1;
    }

    &-caret {
      opacity: 0.6;
      font-size: 9px;
    }
  }

  // 缩略窗口：顶栏条 + 页面底 + 一张卡片
  .@{prefix-cls}-thumb {
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    width: 52px;
    height: 36px;
    overflow: hidden;
    border-radius: 4px;
    box-shadow: 0 0 0 1px rgba(var(--fg-rgb), 0.12);

    .thumb-header {
      display: flex;
      align-items: center;
      height: 8px;
      padding: 0 4px;
      box-shadow: 0 1px 0 rgb(128 128 128 / 18%);

      i {
        width: 10px;
        height: 2px;
        border-radius: 1px;
      }
    }

    .thumb-card {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: 3px;
      margin: 4px;
      padding: 4px;
      border-radius: 2px;
      box-shadow: 0 0 0 1px rgb(128 128 128 / 14%);

      i {
        height: 2px;
        border-radius: 1px;
        opacity: 0.55;
      }

      .short {
        width: 60%;
        opacity: 0.3;
      }
    }

    &--lg {
      width: 100%;
      height: 54px;

      .thumb-header {
        height: 11px;
      }
    }
  }

  .@{prefix-cls}-panel {
    width: 340px;
    padding: 6px;
    border-radius: 10px;
    background: var(--bg-popup);
    box-shadow: var(--shadow-popup);

    .panel-title {
      padding: 6px 10px 8px;
      color: var(--text-muted);
      font-size: 12px;
    }

    .panel-option {
      display: flex;
      align-items: center;
      padding: 8px 10px;
      transition: background-color 0.15s;
      border-radius: 8px;
      cursor: pointer;
      gap: 12px;

      &:hover {
        background: var(--bg-hover);
      }

      &.is-active {
        background: var(--bg-active);
      }
    }

    .option-meta {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: 2px;
      min-width: 0;
    }

    .option-name {
      color: var(--text-primary);
      font-size: 13px;
      font-weight: 600;

      em {
        margin-left: 6px;
        color: var(--text-muted);
        font-size: 11px;
        font-style: normal;
        font-weight: 400;
      }
    }

    .option-desc {
      color: var(--text-secondary);
      font-size: 12px;
    }

    .option-check {
      color: var(--accent);
    }
  }

  html[data-app-theme='ink'] .@{prefix-cls}-panel .option-check {
    color: var(--seal);
  }

  .@{prefix-cls}-cards {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .@{prefix-cls}-card {
    display: flex;
    flex-direction: column;
    padding: 6px;
    transition:
      border-color 0.15s,
      box-shadow 0.15s;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    background: var(--bg-card);
    text-align: left;
    cursor: pointer;
    gap: 4px;

    &:hover {
      border-color: var(--border-input);
    }

    &.is-active {
      border-color: var(--accent);
      box-shadow: 0 0 0 2px var(--focus-ring);
    }

    .card-name {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-top: 2px;
      color: var(--text-primary);
      font-size: 13px;
      font-weight: 600;
    }

    .card-check {
      color: var(--accent);
    }

    .card-en {
      color: var(--text-muted);
      font-size: 11px;
    }
  }

  html[data-app-theme='ink'] .@{prefix-cls}-card {
    &.is-active {
      border-color: var(--seal);
    }

    .card-check {
      color: var(--seal);
    }
  }

  .@{prefix-cls}-cards-desc {
    grid-column: 1 / -1;
    color: var(--text-secondary);
    font-size: 12px;
  }
</style>
