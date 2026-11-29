import { ref } from 'vue';
import { useI18n } from '@/hooks/web/useI18n';
import { useMessage } from '@/hooks/web/useMessage';
import { errMsg } from '@/api/http';

// 用户标签的状态点：用户页加载后更新，中心页首次打开时也拉一次
export const disabledUserCount = ref(0);

export function useIamActions() {
  const { t } = useI18n();
  const { createConfirm, createMessage } = useMessage();

  function confirmDelete(content: string, action: () => Promise<unknown>, done?: () => void) {
    createConfirm({
      iconType: 'warning',
      title: t('yu.common.deleteTitle'),
      content,
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await action();
          createMessage.success(t('yu.common.deleted'));
          done?.();
        } catch (err) {
          createMessage.error(errMsg(err));
        }
      },
    });
  }

  async function run(action: () => Promise<unknown>, okText?: string): Promise<boolean> {
    try {
      await action();
      if (okText) createMessage.success(okText);
      return true;
    } catch (err) {
      createMessage.error(errMsg(err));
      return false;
    }
  }

  return { t, createMessage, confirmDelete, run };
}
