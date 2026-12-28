/* The factory UI as a bundle a sandboxed host can serve: index.html and its
   assets, nothing inline, no request beyond its own folder. */
import { defineConfig, type Plugin } from 'vite';
import react from '@vitejs/plugin-react';

/* A sandboxed page has an opaque origin, so a module or crossorigin script
   would be refused: ship one classic, deferred script. */
function classicScript(): Plugin {
  return {
    name: 'classic-script',
    apply: 'build',
    transformIndexHtml: {
      order: 'post',
      handler: html => html.replace(/\s+crossorigin(?=[\s>])/g, '').replace(/<script type="module" src=/g, '<script defer src='),
    },
  };
}

export default defineConfig({
  root: 'src/factory/frame',
  plugins: [react(), classicScript()],
  base: './',
  publicDir: false,
  build: {
    outDir: '../../../dist-frame',
    emptyOutDir: true,
    modulePreload: false,
    assetsInlineLimit: 0,          // the pictures stay files beside the page, never data:
    /* one stylesheet file: an iife build would otherwise inject a <style> the CSP refuses */
    cssCodeSplit: false,
    rollupOptions: {
      output: {
        format: 'iife',
        inlineDynamicImports: true,
        entryFileNames: 'assets/[name]-[hash].js',
        assetFileNames: 'assets/[name]-[hash][extname]',
      },
    },
  },
});
