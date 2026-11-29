import type { MaybeRefOrGetter } from 'vue';
import { onBeforeUnmount, onMounted, toValue } from 'vue';
import { onBeforeRouteLeave } from 'vue-router';
import { Modal } from 'ant-design-vue';

const DEFAULT_TEXT = '有未保存的修改，离开后会丢失。确定离开吗？';

/** 弹确认框，确定离开返回 true */
export function confirmDiscard(content = DEFAULT_TEXT): Promise<boolean> {
  return new Promise((resolve) => {
    Modal.confirm({
      title: '放弃未保存的修改？',
      content,
      okText: '离开',
      okButtonProps: { danger: true },
      cancelText: '留下',
      onOk: () => resolve(true),
      onCancel: () => resolve(false),
    });
  });
}

/**
 * 有未保存修改时拦截路由离开（含中心页切标签）和刷新 / 关闭标签页。
 * 中心页切标签是不同路由之间跳转，组件挂在哪条路由下就拦哪条。
 */
export function useUnsavedGuard(dirty: MaybeRefOrGetter<boolean>, content = DEFAULT_TEXT) {
  onBeforeRouteLeave(() => (toValue(dirty) ? confirmDiscard(content) : true));

  function onBeforeUnload(e: BeforeUnloadEvent) {
    if (!toValue(dirty)) return;
    e.preventDefault();
    e.returnValue = '';
  }
  onMounted(() => window.addEventListener('beforeunload', onBeforeUnload));
  onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload));
}
