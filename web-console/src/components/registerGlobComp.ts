import type { App } from 'vue';
import Antd from 'ant-design-vue';
import { Button } from './Button';
import VXETable from 'vxe-table';
import VXEUI from 'vxe-pc-ui';

export function registerGlobComp(app: App) {
  // 全局注册整个 Ant Design Vue，页面里可直接写 <a-table>/<a-card>/<a-form> 等标签。
  // Vben 的 Button 需在 Antd 之后注册以覆盖同名 AButton（开发环境会提示一次「已注册」，属预期）。
  app.use(Antd).use(Button).use(VXETable).use(VXEUI);
}
