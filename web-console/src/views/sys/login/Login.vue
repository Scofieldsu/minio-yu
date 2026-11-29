<template>
  <div :class="prefixCls" class="relative w-full h-full px-4">
    <!-- 字符雨背景（最底层），颜色取自当前主题 -->
    <canvas ref="matrixCanvas" class="matrix-canvas" aria-hidden="true"></canvas>
    <!-- 背景细节叠加层：上下渐隐 + 氛围光晕 + 科技网格（位于字符雨之上、内容之下） -->
    <div class="login-bg-overlay"></div>
    <AppLocalePicker class="login-locale" :reload="false" />

    <div class="container relative h-full mx-auto sm:px-10">
      <div class="flex items-center justify-center h-full">
        <div class="hidden h-full xl:flex xl:items-center xl:w-5/12 pl-4">
          <div class="flex flex-col items-center mt-5 w-full">
            <div class="login-hero-main animate-fade-in">MinIO Yu</div>
            <div class="login-hero-sub animate-fade-in" style="animation-delay: 0.2s">
              <span class="hero-lead">{{ t('yu.login.heroLead') }}</span
              ><span class="hero-accent">{{ t('yu.login.heroAccent') }}</span>
            </div>
            <div class="login-hero-tagline animate-fade-in" style="animation-delay: 0.3s"
              >S3 Compatible · Self Hosted · One Binary</div
            >
          </div>
        </div>
        <div class="flex justify-center w-full xl:justify-start xl:w-7/12">
          <div
            :class="`${prefixCls}-form`"
            class="relative my-auto animate-fade-in xl:ml-24"
            style="animation-delay: 0.4s"
          >
            <LoginForm />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
<script lang="ts" setup>
  import { useDesign } from '@/hooks/web/useDesign';
  import { useI18n } from '@/hooks/web/useI18n';
  import { ref, onMounted, onUnmounted } from 'vue';
  import { AppLocalePicker } from '@/components/Application';
  import LoginForm from './LoginForm.vue';

  defineProps({
    sessionTimeout: {
      type: Boolean,
    },
  });

  const { prefixCls } = useDesign('login');
  const { t } = useI18n();

  // ---- 字符雨：十六进制字符，像对象 ETag ----
  const matrixCanvas = ref<HTMLCanvasElement | null>(null);
  const GLYPHS = '0123456789abcdef';
  const FONT_SIZE = 14;
  const FRAME_MS = 33; // 约 30fps
  const FALL_PER_FRAME = 0.7; // 每帧下落的行数
  const TRAIL_FADE = 0.1; // 每帧用页面底色盖一层，形成拖尾
  let stopRain = () => {};

  onMounted(() => {
    const canvas = matrixCanvas.value;
    const ctx = canvas?.getContext('2d');
    if (!canvas || !ctx) return;
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return;
    // 固化非空引用，供闭包使用
    const cv: HTMLCanvasElement = canvas;
    const c: CanvasRenderingContext2D = ctx;

    const root = document.documentElement;
    const css = getComputedStyle(root);
    const token = (name: string, fallback: string) => css.getPropertyValue(name).trim() || fallback;
    const bg = token('--bg-page', '#0c0d10');
    const body = token('--accent', '#7c80f7');
    const glyphAlpha = root.getAttribute('data-theme') === 'dark' ? 0.9 : 0.32;

    let drops: number[] = [];
    function resize() {
      cv.width = window.innerWidth;
      cv.height = window.innerHeight;
      const rows = cv.height / FONT_SIZE;
      const cols = Math.ceil(cv.width / FONT_SIZE);
      drops = Array.from({ length: cols }, (_, i) => drops[i] ?? -Math.random() * rows);
    }
    resize();
    window.addEventListener('resize', resize);

    function draw() {
      c.globalAlpha = TRAIL_FADE;
      c.fillStyle = bg;
      c.fillRect(0, 0, cv.width, cv.height);
      c.globalAlpha = glyphAlpha;
      c.font = `${FONT_SIZE}px monospace`;
      c.fillStyle = body;
      for (let i = 0; i < drops.length; i++) {
        const ch = GLYPHS[Math.floor(Math.random() * GLYPHS.length)];
        c.fillText(ch, i * FONT_SIZE, drops[i] * FONT_SIZE);
        if (drops[i] * FONT_SIZE > cv.height && Math.random() > 0.975) drops[i] = 0;
        drops[i] += FALL_PER_FRAME;
      }
    }

    let animId = 0;
    let last = 0;
    function loop(now: number) {
      animId = requestAnimationFrame(loop);
      if (now - last < FRAME_MS) return;
      last = now;
      draw();
    }
    animId = requestAnimationFrame(loop);

    stopRain = () => {
      window.removeEventListener('resize', resize);
      cancelAnimationFrame(animId);
    };
  });

  onUnmounted(() => stopRain());
</script>
<style lang="less">
  @prefix-cls: ~'@{namespace}-login';

  .login-locale {
    position: absolute;
    z-index: 2;
    top: 20px;
    right: 24px;
    padding: 4px 10px;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    background: var(--bg-card);
    color: var(--text-primary);
  }
  @logo-prefix-cls: ~'@{namespace}-app-logo';

  .@{prefix-cls} {
    min-height: 100%;
    overflow: hidden;
    background-color: var(--bg-page) !important;

    .container {
      position: relative;
      z-index: 1;
    }

    // 字符雨铺满、置于最底层
    .matrix-canvas {
      position: absolute;
      z-index: 0;
      top: 0;
      left: 0;
      width: 100%;
      height: 100%;
      background: var(--bg-page);
    }

    .login-bg-overlay {
      position: absolute;
      z-index: 0;
      top: 0;
      left: 0;
      width: 100%;
      height: 100%;
      background:
        linear-gradient(0deg, color-mix(in srgb, var(--bg-page) 60%, transparent), transparent 60%),
        linear-gradient(
          180deg,
          color-mix(in srgb, var(--bg-page) 65%, transparent),
          transparent 30%
        ),
        radial-gradient(ellipse at 70% 45%, rgba(var(--accent-rgb), 0.1), transparent 55%),
        repeating-linear-gradient(0deg, rgba(var(--accent-rgb), 0.045) 0 1px, transparent 1px 40px),
        repeating-linear-gradient(90deg, rgba(var(--accent-rgb), 0.045) 0 1px, transparent 1px 40px);
      pointer-events: none;
    }

    // 入场淡入动画
    .animate-fade-in {
      opacity: 0;
      animation: atFadeIn 0.6s ease-out forwards;
    }

    // ── 左侧大字：Starter / 统一风格控制台 / 标语。字号随视口缩放且不换行 ──
    .login-hero-main {
      font-family: Orbitron, 'Arial Black', sans-serif;
      font-size: clamp(56px, 5.2vw, 76px);
      font-weight: 700;
      line-height: 1.1;
      letter-spacing: 6px;
      background: linear-gradient(
        135deg,
        rgba(var(--accent-rgb), 0.7) 0%,
        var(--accent) 55%,
        var(--hue-blue) 100%
      );
      background-clip: text;
      -webkit-text-fill-color: transparent;
      filter: drop-shadow(0 0 18px rgba(var(--accent-rgb), 0.35));
    }

    .login-hero-sub {
      margin-top: 32px;
      font-size: clamp(40px, 3.4vw, 60px);
      font-weight: 600;
      letter-spacing: 2px;
      white-space: nowrap;
      text-align: center;
      filter: drop-shadow(0 0 16px rgba(var(--accent-rgb), 0.25));
    }

    .hero-lead {
      color: var(--hue-blue);
    }

    // 控制台 / 标语：红 → 橙 → 蓝 → 绿 四色渐变
    .hero-accent,
    .login-hero-tagline {
      background: linear-gradient(
        90deg,
        var(--hue-red) 0%,
        var(--hue-orange) 33%,
        var(--hue-blue) 66%,
        var(--hue-green) 100%
      );
      background-clip: text;
      -webkit-text-fill-color: transparent;
    }

    .login-hero-tagline {
      margin-top: 22px;
      font-family: Orbitron, 'Arial Black', sans-serif;
      font-size: clamp(13px, 1vw, 18px);
      font-weight: 600;
      letter-spacing: 2px;
      white-space: nowrap;
      text-align: center;
      filter: drop-shadow(0 0 10px rgba(var(--hue-blue-rgb), 0.3));
    }

    // ── 表单玻璃面板 ──
    &-form {
      position: relative;
      width: 420px;
      max-width: 100%;
      padding: 40px 48px 36px;
      border: 1px solid rgba(var(--accent-rgb), 0.22);
      border-radius: 16px;
      background: var(--bg-card);
      background: color-mix(in srgb, var(--bg-card) 62%, transparent);
      box-shadow: 0 12px 40px rgba(var(--accent-rgb), 0.12);
      backdrop-filter: blur(16px) saturate(1.4);

      /* stylelint-disable-next-line media-query-no-invalid */
      @media (max-width: @screen-xl) {
        background: color-mix(in srgb, var(--bg-card) 88%, transparent);
      }

      /* stylelint-disable-next-line media-query-no-invalid */
      @media (max-width: @screen-sm) {
        padding: 32px 24px 28px;
      }

      &::before {
        content: '';
        position: absolute;
        top: 0;
        right: 0;
        left: 0;
        height: 1px;
        border-radius: 16px 16px 0 0;
        background: rgba(var(--accent-rgb), 0.18);
        pointer-events: none;
      }

      &::after {
        content: '';
        position: absolute;
        z-index: -1;
        top: 20%;
        left: 50%;
        width: 70%;
        height: 60%;
        transform: translateX(-50%);
        background: radial-gradient(ellipse, rgba(var(--accent-rgb), 0.12), transparent 70%);
        filter: blur(24px);
        pointer-events: none;
      }
    }

    .login-form {
      padding: 0;
    }

    .login-head {
      margin-bottom: 28px;
      text-align: center;
    }

    .login-title {
      color: var(--text-primary);
      font-family: var(--font-heading);
      font-size: 22px;
      font-weight: 600;
      letter-spacing: 2px;
    }

    .login-subtitle {
      margin-top: 6px;
      color: var(--text-secondary);
      font-size: 13px;

      // 宽屏左侧已有大标题
      /* stylelint-disable-next-line media-query-no-invalid */
      @media (min-width: @screen-xl) {
        display: none;
      }
    }

    .form-item-space {
      margin-bottom: 24px !important;
    }

    .form-item-space:last-of-type {
      margin-bottom: 12px !important;
    }

    // 登录失败 / 大写锁定提示，位于密码框与登录按钮之间
    .login-notes {
      display: flex;
      flex-direction: column;
      gap: 6px;
      margin: -8px 0 16px;
    }

    .login-note {
      display: flex;
      align-items: flex-start;
      gap: 8px;
      padding: 8px 12px;
      border-radius: 8px;
      font-size: 13px;
      line-height: 1.5;

      .anticon {
        margin-top: 3px;
      }

      &.is-error {
        background: rgba(var(--hue-red-rgb), var(--soft-alpha));
        color: var(--hue-red-text);
      }

      &.is-warn {
        background: rgba(var(--hue-orange-rgb), var(--soft-alpha));
        color: var(--hue-orange-text);
      }
    }

    // ── 输入框：外框是玻璃底，内层 input 完全透明、不描边、不模糊 ──
    .ant-input-affix-wrapper {
      height: 48px !important;
      padding: 0 16px 0 20px !important;
      transition:
        border-color 0.3s ease,
        box-shadow 0.3s ease;
      border: 1px solid var(--border-input) !important;
      border-radius: 10px !important;
      background: var(--bg-input) !important;
      background: color-mix(in srgb, var(--bg-input) 70%, transparent) !important;
      color: var(--text-primary);
      font-size: 16px !important;
      backdrop-filter: blur(8px);

      &:hover {
        border-color: rgba(var(--accent-rgb), 0.55) !important;
      }
    }

    .ant-input-affix-wrapper-focused {
      border-color: var(--accent) !important;
      box-shadow: 0 0 0 3px rgba(var(--accent-rgb), 0.18) !important;
    }

    // min-width 置 0：文件末尾的全局 input 最小宽度会把显示密码图标挤出框外
    .ant-input-affix-wrapper .ant-input {
      min-width: 0;
      height: 100% !important;
      padding: 0 4px 0 10px !important;
      border: 0 !important;
      border-radius: 0 !important;
      background: transparent !important;
      box-shadow: none !important;
      color: var(--text-primary);
      font-size: 16px !important;
      caret-color: var(--accent);
    }

    // 浏览器自动填充会给内层 input 刷一块底色，延迟到看不见
    .ant-input-affix-wrapper .ant-input:-webkit-autofill {
      transition: background-color 600000s 0s;
      -webkit-text-fill-color: var(--text-primary);
    }

    .ant-input::placeholder {
      color: var(--text-muted) !important;
      font-size: 15px !important;
      letter-spacing: 0;
    }

    // 密码圆点放大一些
    .pass-dots input[type='password'] {
      font-size: 20px !important;
      letter-spacing: 3px;
    }

    .login-input-icon,
    .ant-input-password-icon {
      transition: color 0.3s ease;
      color: var(--text-muted) !important;
    }

    .ant-input-affix-wrapper-focused .login-input-icon,
    .ant-input-affix-wrapper-focused .ant-input-password-icon {
      color: var(--accent) !important;
    }

    // ── 登录按钮 ──
    .login-btn-glow {
      height: 48px !important;
      transition:
        box-shadow 0.3s ease,
        transform 0.3s ease,
        background 0.3s ease;
      border: 0 !important;
      border-radius: 10px !important;
      background: linear-gradient(135deg, rgba(var(--accent-rgb), 0.82), var(--accent)) !important;
      box-shadow: 0 6px 20px rgba(var(--accent-rgb), 0.3) !important;
      color: var(--accent-contrast) !important;
      font-size: 16px !important;
      font-weight: 600 !important;
      letter-spacing: 2px;

      &:hover {
        transform: translateY(-1px);
        background: var(--accent-hover) !important;
        box-shadow: 0 8px 28px rgba(var(--accent-rgb), 0.45) !important;
      }

      &:active {
        transform: translateY(0);
      }
    }
  }

  // 水墨：宣纸纹理、小圆角
  html[data-app-theme='ink'] .@{prefix-cls} {
    .login-bg-overlay {
      background:
        var(--paper-grain), var(--ink-wash),
        linear-gradient(0deg, color-mix(in srgb, var(--bg-page) 60%, transparent), transparent 60%),
        linear-gradient(
          180deg,
          color-mix(in srgb, var(--bg-page) 65%, transparent),
          transparent 30%
        );
    }

    .@{prefix-cls}-form,
    .@{prefix-cls}-form::before {
      border-radius: 4px;
    }

    .ant-input-affix-wrapper,
    .login-btn-glow,
    .login-note {
      border-radius: 3px !important;
    }

    .login-hero-sub {
      font-family: var(--font-heading);
    }
  }

  @keyframes atFadeIn {
    from {
      transform: translateY(20px);
      opacity: 0;
    }

    to {
      transform: translateY(0);
      opacity: 1;
    }
  }

  // 删除旧 logo、sign-in-way 样式
  .@{logo-prefix-cls},
  .@{prefix-cls}-sign-in-way {
    display: none !important;
  }

  // 输入框响应式宽度
  input:not([type='checkbox']) {
    min-width: 240px;
    @media (max-width: @screen-xl) {
      min-width: 220px;
    }
    @media (max-width: @screen-lg) {
      min-width: 200px;
    }
    @media (max-width: @screen-sm) {
      min-width: 100%;
    }
  }
</style>
