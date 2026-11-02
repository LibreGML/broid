import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],
  base: '/ugb-admin/',
  // 保留标准 backdrop-filter（勿只剩 -webkit-，否则 CSS 变量亚克力在 Chromium 失效）
  css: {
    transformer: 'lightningcss',
    lightningcss: {
      targets: {
        chrome: 120 << 16,
        firefox: 120 << 16,
        safari: 17 << 16,
      },
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/ugb-api': {
        target: 'https://minip.jsxzygb.com',
        changeOrigin: true,
        secure: true,
      },
    },
  },
})
