import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

const TARGET = 'http://127.0.0.1:4310';

export default defineConfig({
  plugins: [react(), tailwindcss()],
  base: './',
  /* a dashboard on its usual port answers the dev server */
  server: {
    proxy: {
      '/api': {
        target: TARGET, changeOrigin: true,
        /* only this page's own calls pass as the dashboard's: it refuses the rest */
        configure: proxy => proxy.on('proxyReq', (out, req) => {
          if (req.headers.origin === `http://${req.headers.host}`) out.setHeader('origin', TARGET);
        }),
      },
    },
  },
});
