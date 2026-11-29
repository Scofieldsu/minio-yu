<template>
  <BasicMenuItem v-if="!menuHasChildren(item) && getShowMenu" v-bind="$props" />
  <Menu.SubMenu
    v-if="menuHasChildren(item) && getShowMenu"
    :class="[theme]"
    :key="`submenu-${item.path}`"
    :popupClassName="getPopupClass"
  >
    <template #title>
      <MenuItemContent v-bind="$props" :item="item" />
    </template>

    <template v-for="group in childGroups" :key="group.title || group.items[0].path">
      <Menu.ItemGroup v-if="group.title" :title="t(group.title)">
        <template v-for="childrenItem in group.items" :key="childrenItem.path">
          <BasicSubMenuItem v-bind="$props" :item="childrenItem" />
        </template>
      </Menu.ItemGroup>
      <template v-else>
        <template v-for="childrenItem in group.items" :key="childrenItem.path">
          <BasicSubMenuItem v-bind="$props" :item="childrenItem" />
        </template>
      </template>
    </template>
  </Menu.SubMenu>
</template>
<script lang="ts" setup>
  import type { Menu as MenuType } from '@/router/types';
  import { computed } from 'vue';
  import { Menu } from 'ant-design-vue';
  import { useI18n } from '@/hooks/web/useI18n';
  import { itemProps } from '../props';
  import BasicMenuItem from './BasicMenuItem.vue';
  import MenuItemContent from './MenuItemContent.vue';

  defineOptions({ name: 'BasicSubMenuItem', isSubMenu: true });

  const props = defineProps(itemProps);
  const { t } = useI18n();

  const getShowMenu = computed(() => !props.item.meta?.hideMenu);

  const getPopupClass = computed(() => {
    const color = props.item.meta?.color;
    return color && /^[a-z]+$/.test(color)
      ? `app-top-menu-popup menu-popup--${color}`
      : 'app-top-menu-popup';
  });

  // 相邻且 meta.group 相同的子项归为一组；没有 group 的子项不加分组标题
  const childGroups = computed(() => {
    const groups: { title: string; items: MenuType[] }[] = [];
    for (const child of props.item.children || []) {
      if (child.meta?.hideMenu) continue;
      const title = child.meta?.group || '';
      const last = groups[groups.length - 1];
      if (last && last.title === title) last.items.push(child);
      else groups.push({ title, items: [child] });
    }
    return groups;
  });

  function menuHasChildren(menuTreeItem: MenuType): boolean {
    return (
      !menuTreeItem.meta?.hideChildrenInMenu &&
      Reflect.has(menuTreeItem, 'children') &&
      !!menuTreeItem.children &&
      menuTreeItem.children.length > 0
    );
  }
</script>
