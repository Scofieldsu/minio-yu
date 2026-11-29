<template>
  <Layout.Header :class="getHeaderClass">
    <!-- left start -->
    <div :class="`${prefixCls}-left`">
      <!-- logo -->
      <AppLogo
        v-if="getShowHeaderLogo || getIsMobile"
        :class="`${prefixCls}-logo`"
        :theme="getHeaderTheme"
        :style="getLogoWidth"
      />
      <LayoutTrigger
        v-if="
          (getShowContent && getShowHeaderTrigger && !getSplit && !getIsMixSidebar) || getIsMobile
        "
        :theme="getHeaderTheme"
        :sider="false"
      />
      <LayoutBreadcrumb v-if="getShowContent && getShowBread" :theme="getHeaderTheme" />
    </div>
    <!-- left end -->

    <!-- menu start -->
    <div v-if="getShowTopMenu && !getIsMobile" :class="`${prefixCls}-menu`">
      <LayoutMenu
        :isHorizontal="true"
        :theme="getHeaderTheme"
        :splitType="getSplitType"
        :menuMode="getMenuMode"
      />
    </div>
    <!-- menu-end -->

    <!-- action  -->
    <div :class="`${prefixCls}-action`">
      <AppSearch v-if="getShowSearch" :class="`${prefixCls}-action__item `" />

      <ErrorAction v-if="getUseErrorHandle" :class="`${prefixCls}-action__item error-action`" />

      <span :class="`${prefixCls}-action__item header-locale`">
        <AppLocalePicker :showText="false" :reload="false" />
      </span>

      <AppThemePicker :class="`${prefixCls}-action__item`" />

      <SettingDrawer v-if="getShowSetting" :class="`${prefixCls}-action__item`" />

      <!-- 未登录时不显示用户菜单，给登录入口 -->
      <span v-if="!isLoggedIn" class="header-user-chip" @click="goLogin">
        <LoginOutlined />
        <span>{{ t('sys.login.loginButton') }}</span>
      </span>
      <!-- 用户标签兼作用户菜单：全屏、锁屏、退出都收在这里 -->
      <Dropdown v-else :trigger="['click']" placement="bottomRight">
        <span class="header-user-chip">
          <img v-if="userAvatar" class="header-user-chip-avatar" :src="userAvatar" alt="user" />
          <UserOutlined v-else />
          <span v-if="displayName">{{ displayName }}</span>
          <DownOutlined class="header-user-chip-caret" />
        </span>
        <template #overlay>
          <Menu class="header-user-menu" @click="handleUserMenu">
            <Menu.Item v-if="getShowFullScreen" key="fullscreen">
              <template #icon>
                <FullscreenExitOutlined v-if="isFullscreen" />
                <FullscreenOutlined v-else />
              </template>
              <span>
                {{
                  t(
                    isFullscreen
                      ? 'layout.header.tooltipExitFull'
                      : 'layout.header.tooltipEntryFull',
                  )
                }}
              </span>
            </Menu.Item>
            <Menu.Item key="lock">
              <template #icon><LockOutlined /></template>
              <span>{{ t('layout.header.tooltipLock') }}</span>
            </Menu.Item>
            <Menu.Divider />
            <Menu.Item key="logout">
              <template #icon><LogoutOutlined /></template>
              <span>{{ t('layout.header.dropdownItemLoginOut') }}</span>
            </Menu.Item>
          </Menu>
        </template>
      </Dropdown>
    </div>
  </Layout.Header>
  <LockAction @register="register" />
</template>
<script lang="ts" setup>
  import { Dropdown, Layout, Menu } from 'ant-design-vue';
  import type { MenuProps } from 'ant-design-vue';
  import {
    DownOutlined,
    FullscreenExitOutlined,
    FullscreenOutlined,
    LockOutlined,
    LoginOutlined,
    LogoutOutlined,
    UserOutlined,
  } from '@ant-design/icons-vue';
  import { useFullscreen } from '@vueuse/core';
  import { computed, unref } from 'vue';
  import { useRouter } from 'vue-router';
  import { PageEnum } from '@/enums/pageEnum';

  import { AppLocalePicker, AppLogo, AppSearch, AppThemePicker } from '@/components/Application';
  import { SettingButtonPositionEnum } from '@/enums/appEnum';
  import { MenuModeEnum, MenuSplitTyeEnum } from '@/enums/menuEnum';
  import { useHeaderSetting } from '@/hooks/setting/useHeaderSetting';
  import { useMenuSetting } from '@/hooks/setting/useMenuSetting';
  import { useRootSetting } from '@/hooks/setting/useRootSetting';
  import { useAppInject } from '@/hooks/web/useAppInject';
  import { useDesign } from '@/hooks/web/useDesign';
  import { useI18n } from '@/hooks/web/useI18n';
  import { createAsyncComponent } from '@/utils/factory/createAsyncComponent';
  import { propTypes } from '@/utils/propTypes';
  import { useUserStore } from '@/store/modules/user';
  import { useModal } from '@/components/Modal';
  import { createAvatarUrl } from '@/utils/avatar';

  import LayoutMenu from '../menu/index.vue';
  import LayoutTrigger from '../trigger/index.vue';
  import { ErrorAction, LayoutBreadcrumb } from './components';

  const SettingDrawer = createAsyncComponent(() => import('@/layouts/default/setting/index.vue'), {
    loading: true,
  });
  const LockAction = createAsyncComponent(() => import('./components/lock/LockModal.vue'));
  defineOptions({ name: 'LayoutHeader' });

  const props = defineProps({
    fixed: propTypes.bool,
  });
  const { prefixCls } = useDesign('layout-header');
  const {
    getShowTopMenu,
    getShowHeaderTrigger,
    getSplit,
    getIsMixMode,
    getMenuWidth,
    getIsMixSidebar,
  } = useMenuSetting();
  const { getUseErrorHandle, getShowSettingButton, getSettingButtonPosition } = useRootSetting();

  const {
    getHeaderTheme,
    getShowFullScreen,
    getShowContent,
    getShowBread,
    getShowHeaderLogo,
    getShowHeader,
    getShowSearch,
  } = useHeaderSetting();

  const { getIsMobile } = useAppInject();
  const { t } = useI18n();
  const userStore = useUserStore();
  const [register, { openModal }] = useModal();

  const { toggle: toggleFullscreen, isFullscreen } = useFullscreen();

  const router = useRouter();
  const isLoggedIn = computed(() => !!userStore.getToken);

  function goLogin() {
    router.push({
      path: PageEnum.BASE_LOGIN,
      query: { redirect: router.currentRoute.value.fullPath },
    });
  }

  const handleUserMenu: MenuProps['onClick'] = ({ key }) => {
    if (key === 'fullscreen') toggleFullscreen();
    else if (key === 'lock') openModal(true);
    else if (key === 'logout') userStore.confirmLoginOut();
  };

  const getHeaderClass = computed(() => {
    const theme = unref(getHeaderTheme);
    return [
      prefixCls,
      {
        [`${prefixCls}--fixed`]: props.fixed,
        [`${prefixCls}--mobile`]: unref(getIsMobile),
        [`${prefixCls}--${theme}`]: theme,
      },
    ];
  });

  // 当前登录用户名（锁屏等场景显示同步用：realName 缺省回退 username）
  const displayName = computed(
    () => userStore.getUserInfo?.realName || userStore.getUserInfo?.username || '',
  );

  // DiceBear 头像（utils/avatar 统一生成：与锁屏弹窗、解锁页同一用户头像一致）
  const userAvatar = computed(() => createAvatarUrl(displayName.value));

  const getShowSetting = computed(() => {
    if (!unref(getShowSettingButton)) {
      return false;
    }
    const settingButtonPosition = unref(getSettingButtonPosition);

    if (settingButtonPosition === SettingButtonPositionEnum.AUTO) {
      // 在顶部菜单模式下始终显示设置按钮；否则依赖 getShowHeader
      return unref(getShowTopMenu) || unref(getShowHeader);
    }
    return settingButtonPosition === SettingButtonPositionEnum.HEADER;
  });

  const getLogoWidth = computed(() => {
    if (!unref(getIsMixMode) || unref(getIsMobile)) {
      return {};
    }
    const width = unref(getMenuWidth) < 180 ? 180 : unref(getMenuWidth);
    return { width: `${width}px` };
  });

  const getSplitType = computed(() => {
    return unref(getSplit) ? MenuSplitTyeEnum.TOP : MenuSplitTyeEnum.NONE;
  });

  const getMenuMode = computed(() => {
    return unref(getSplit) ? MenuModeEnum.HORIZONTAL : null;
  });
</script>
<style lang="less" scoped>
  /* 当前登录用户名：强调色浅底 chip，点开是用户菜单 */
  .header-user-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin: 0 8px 0 4px;
    padding: 4px 10px 4px 12px;
    transition: background-color 150ms ease-out;
    border-radius: 6px;
    background: rgba(var(--accent-rgb), 0.12);
    color: var(--accent);
    font-size: var(--vben-font-size-base);
    line-height: 28px;
    white-space: nowrap;
    cursor: pointer;

    &:hover,
    &.ant-dropdown-open {
      background: rgba(var(--accent-rgb), 0.18);
    }
  }

  /* 绯红：顶栏里的红色只留给选中的菜单，用户标签退成中性灰 */
  html[data-app-theme='crimson'] .header-user-chip {
    background: rgba(var(--fg-rgb), 0.04);
    color: var(--text-primary);

    &:hover,
    &.ant-dropdown-open {
      background: rgba(var(--fg-rgb), 0.07);
    }
  }

  .header-user-chip-caret {
    opacity: 0.6;
    font-size: 10px;
  }
  /* 极客风头像：DiceBear bottts，本地生成（按用户名 seed），方形小圆角，不超出标签 */
  .header-user-chip-avatar {
    display: inline-block;
    width: 28px;
    height: 28px;
    border-radius: 6px;
    object-fit: cover;
    flex-shrink: 0;
    vertical-align: middle;
    border: 1px solid rgba(255, 255, 255, 0.45);
  }
</style>
<style lang="less">
  @import url('./index.less');
</style>
