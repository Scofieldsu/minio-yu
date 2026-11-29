import type { MaybeRefOrGetter } from 'vue';
import { onBeforeUnmount, onMounted, toValue } from 'vue';
import { onBeforeRouteLeave } from 'vue-router';
import { Modal } from 'ant-design-vue';
import { useI18n } from '@/hooks/web/useI18n';

/** 弹确认框，确定离开返回 true */
export function confirmDiscard(content?: string): Promise<boolean> {
  const { t } = useI18n();
  return new Promise((resolve) => {
    Modal.confirm({
      title: t('yu.common.discardTitle'),
      content: content || t('yu.common.discardContent'),
      okText: t('yu.common.leave'),
      okButtonProps: { danger: true },
      cancelText: t('yu.common.stay'),
      onOk: () => resolve(true),
      onCancel: () => resolve(false),
    });
  });
}

/**
 * 有未保存修改时拦截路由离开（含中心页切标签）和刷新 / 关闭标签页。
 * 中心页切标签是不同路由之间跳转，组件挂在哪条路由下就拦哪条。
 */
export function useUnsavedGuard(dirty: MaybeRefOrGetter<boolean>, content?: string) {
  onBeforeRouteLeave(() => (toValue(dirty) ? confirmDiscard(content) : true));

  function onBeforeUnload(e: BeforeUnloadEvent) {
    if (!toValue(dirty)) return;
    e.preventDefault();
    e.returnValue = '';
  }
  onMounted(() => window.addEventListener('beforeunload', onBeforeUnload));
  onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload));
}
