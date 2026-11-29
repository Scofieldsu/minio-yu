import { defineApplicationConfig } from '@vben/vite-config';
import type { ProxyOptions } from 'vite';

// 开发时把接口转发到本机运行的 minio-yu（启动器的 Web 地址），可用 VITE_PROXY_TARGET 覆盖
const proxyTarget = process.env.VITE_PROXY_TARGET || 'http://127.0.0.1:9001';

// 启动器只接受同源的写请求，转发时把 Origin 改成目标地址
const rewriteOrigin: Pick<ProxyOptions, 'configure'> = {
  configure: (proxy) => {
    proxy.on('proxyReq', (req) => {
      if (req.getHeader('origin')) req.setHeader('origin', proxyTarget);
    });
  },
};

export default defineApplicationConfig({
  overrides: {
    optimizeDeps: {
      include: [
        'echarts/core',
        'echarts/charts',
        'echarts/components',
        'echarts/renderers',
        'qrcode',
        '@iconify/iconify',
        'ant-design-vue/es/locale/zh_CN',
        'ant-design-vue/es/locale/en_US',
      ],
    },
    server: {
      proxy: {
        '/api': { target: proxyTarget, changeOrigin: true, ws: true, ...rewriteOrigin },
        '/ws': { target: proxyTarget, changeOrigin: true, ws: true, ...rewriteOrigin },
      },
      open: true, // 项目启动后，自动打开
      warmup: {
        clientFiles: ['./index.html', './src/{views,components}/*'],
      },
    },
  },
});
