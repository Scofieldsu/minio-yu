import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:9101',
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: '../pkg/yuconsoleassets/dist',
    // Note: intentionally not setting emptyOutDir to preserve .gitkeep
    // The Makefile cleans the dist folder before building
  },
})
