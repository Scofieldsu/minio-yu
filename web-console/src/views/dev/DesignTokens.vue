<template>
  <div class="page tokens">
    <a-card class="theme-card">
      <template #title>
        <span class="sec-title tint-indigo"><BgColorsOutlined />界面主题</span>
      </template>
      <div class="picker">
        <AppThemePicker variant="cards" />
      </div>
      <p class="hint">四套主题共用同一组令牌名，切换时只换值。下面所有色块都是当前主题的实时取值。</p>
    </a-card>

    <div class="grid-2">
      <a-card v-for="group in TOKEN_GROUPS" :key="group.title" class="theme-card">
        <template #title>
          <span class="sec-title" :class="group.tint"><component :is="group.icon" />{{ group.title }}</span>
        </template>
        <div class="swatches">
          <div v-for="name in group.tokens" :key="name" class="swatch">
            <span class="chip" :style="{ background: `var(${name})` }" />
            <span class="mono name">{{ name }}</span>
            <span class="mono value">{{ values[name] }}</span>
          </div>
        </div>
      </a-card>
    </div>

    <a-card class="theme-card">
      <template #title>
        <span class="sec-title tint-purple"><AppstoreOutlined />色相 --hue-*（模块 / 分类 / 状态）</span>
      </template>
      <div class="hues">
        <div v-for="h in HUES" :key="h" class="hue">
          <span class="hue-solid" :style="{ background: `var(--hue-${h})` }">{{ h }}</span>
          <span class="hue-soft" :style="{ background: `rgba(var(--hue-${h}-rgb), 0.12)`, color: `var(--hue-${h}-text)` }">
            浅底 + -text
          </span>
          <span class="mono value">{{ values[`--hue-${h}`] }}</span>
        </div>
      </div>
      <p class="hint">
        solid（<span class="mono">--hue-x</span>）用于填充、边框、图表；浅底上的文字用
        <span class="mono">--hue-x-text</span>；半透明底用 <span class="mono">rgba(var(--hue-x-rgb), 0.12)</span>。
      </p>
    </a-card>

    <div class="grid-2">
      <a-card class="theme-card">
        <template #title>
          <span class="sec-title tint-blue"><FontSizeOutlined />区块标题 .sec-title</span>
        </template>
        <div class="samples">
          <span v-for="t in TINTS" :key="t" class="sec-title" :class="`tint-${t}`"><TagOutlined />tint-{{ t }}</span>
        </div>
        <p class="hint">平时 tint 只给图标上色；只有「运行中 / 失败」这类需要注意的状态才加 sec-status 变成彩色胶囊：</p>
        <div class="samples">
          <span class="sec-title sec-status tint-green"><SyncOutlined spin />运行中</span>
          <span class="sec-title sec-status tint-red"><CloseCircleOutlined />需要关注的失败</span>
        </div>
      </a-card>

      <a-card class="theme-card">
        <template #title>
          <span class="sec-title tint-orange"><CheckSquareOutlined />状态与标签</span>
        </template>
        <div class="samples">
          <span class="status-badge passed">通过 12</span>
          <span class="status-badge failed">失败 2</span>
          <span class="status-badge error">错误 1</span>
          <span class="status-badge skipped">跳过 3</span>
        </div>
        <div class="samples">
          <a-tag color="success">成功</a-tag>
          <a-tag color="processing">运行中</a-tag>
          <a-tag color="warning">警告</a-tag>
          <a-tag color="error">失败</a-tag>
          <a-tag>默认</a-tag>
        </div>
        <div class="samples">
          <span class="stat"><span class="dot ok" />在线</span>
          <span class="stat"><span class="dot warn" />部分离线</span>
          <span class="stat"><span class="dot bad" />故障</span>
          <span class="stat-tag tag-blue">开发</span>
          <span class="stat-tag tag-cyan">预发</span>
          <span class="stat-tag tag-purple">生产</span>
        </div>
      </a-card>

      <a-card class="theme-card">
        <template #title>
          <span class="sec-title tint-cyan"><SelectOutlined />按钮</span>
        </template>
        <div class="samples">
          <a-button type="primary">主按钮</a-button>
          <a-button>默认</a-button>
          <a-button danger>危险</a-button>
          <a-button type="link">链接</a-button>
        </div>
        <div class="samples">
          <a-button v-for="c in SOFT" :key="c" size="small" :class="`btn-soft-${c}`">btn-soft-{{ c }}</a-button>
        </div>
        <p class="hint">浅色按钮：主文字色 + 前景色描边，无填充，hover 才透出一点色相。一个区域最多一个主按钮。</p>
      </a-card>

      <a-card class="theme-card">
        <template #title>
          <span class="sec-title tint-green"><CodeOutlined />JSON 高亮</span>
        </template>
        <pre class="json-view" v-html="jsonHtml"></pre>
      </a-card>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, reactive, watch } from 'vue';
  import {
    AppstoreOutlined,
    BgColorsOutlined,
    CheckSquareOutlined,
    CloseCircleOutlined,
    CodeOutlined,
    FontColorsOutlined,
    FontSizeOutlined,
    LayoutOutlined,
    SelectOutlined,
    SyncOutlined,
    TagOutlined,
  } from '@ant-design/icons-vue';
  import { AppThemePicker } from '@/components/Application';
  import { useRootSetting } from '@/hooks/setting/useRootSetting';
  import { highlightJson } from '@/utils/jsonHighlight';
  import { cssVar } from '@/utils/themeColor';

  defineOptions({ name: 'DesignTokens' });

  const TOKEN_GROUPS = [
    {
      title: '表面与线',
      tint: 'tint-indigo',
      icon: LayoutOutlined,
      tokens: ['--bg-page', '--bg-card', '--bg-card-alt', '--bg-popup', '--bg-hover', '--bg-active', '--border-color', '--border-light', '--border-input'],
    },
    {
      title: '文字、强调与语义',
      tint: 'tint-blue',
      icon: FontColorsOutlined,
      tokens: ['--text-primary', '--text-secondary', '--text-muted', '--text-disabled', '--accent', '--accent-hover', '--success-color', '--warning-color', '--error-color', '--info-color'],
    },
  ];
  const HUES = ['indigo', 'green', 'blue', 'orange', 'red', 'violet', 'cyan', 'slate'];
  const TINTS = ['indigo', 'green', 'blue', 'orange', 'red', 'purple', 'cyan'];
  const SOFT = ['blue', 'cyan', 'purple', 'orange', 'red', 'green'];

  const jsonHtml = computed(() =>
    highlightJson({ id: 'T1301', name: '夜间构建', passed: true, retry: 2, owner: null, tags: ['main', 'nightly'] }),
  );

  // 令牌的实际值：切主题后重新读
  const values = reactive<Record<string, string>>({});
  function readValues() {
    const names = [...TOKEN_GROUPS.flatMap((g) => g.tokens), ...HUES.map((h) => `--hue-${h}`)];
    for (const n of names) values[n] = cssVar(n);
  }

  const { getAppTheme } = useRootSetting();
  watch(getAppTheme, () => requestAnimationFrame(readValues));
  onMounted(readValues);
</script>

<style lang="less" scoped>
  @import '@/design/patterns/settings-layout.less';

  .tokens {
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding: 16px;
  }

  .picker {
    max-width: 640px;
  }

  .grid-2 {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px;
  }

  .hint {
    margin: 10px 0 0;
  }

  .swatches {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px 16px;
  }

  .swatch {
    display: grid;
    grid-template-columns: 28px minmax(0, 1fr) auto;
    align-items: center;
    gap: 8px;
  }

  .chip {
    width: 28px;
    height: 20px;
    border: 1px solid var(--border-color);
    border-radius: 4px;
  }

  .name {
    overflow: hidden;
    color: var(--text-primary);
    font-size: 12px;
    text-overflow: ellipsis;
  }

  .value {
    color: var(--text-muted);
    font-size: 12px;
  }

  .hues {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 12px;
  }

  .hue {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px;
    border: 1px solid var(--border-color);
    border-radius: 8px;
  }

  // 彩色实底上的白字：允许写死颜色的例外之一
  .hue-solid {
    padding: 6px 10px;
    border-radius: 6px;
    color: #fff;
    font-weight: 600;
  }

  .hue-soft {
    padding: 4px 10px;
    border-radius: 6px;
    font-size: 12px;
  }

  .samples {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px 12px;
    margin-bottom: 12px;
  }

  .stat {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--text-secondary);
  }

  // JSON 高亮色板：键蓝、字符串绿、数字橙、布尔强调色、null 弱化斜体
  .json-view {
    margin: 0;
    padding: 12px;
    border: 1px solid var(--border-light);
    border-radius: 6px;
    background: var(--bg-card-alt);
    color: var(--text-primary);
    font-size: 12px;
    line-height: 1.6;

    :deep(.jv-key) {
      color: var(--hue-blue-text);
    }

    :deep(.jv-string) {
      color: var(--hue-green-text);
    }

    :deep(.jv-number) {
      color: var(--hue-orange-text);
    }

    :deep(.jv-bool) {
      color: var(--accent);
    }

    :deep(.jv-null) {
      color: var(--text-muted);
      font-style: italic;
    }
  }

  @media (max-width: 1200px) {
    .grid-2,
    .swatches {
      grid-template-columns: minmax(0, 1fr);
    }

    .hues {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
</style>
