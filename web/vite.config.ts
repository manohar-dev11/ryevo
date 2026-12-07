import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

const backend = process.env.RYEVO_DEV_API_TARGET ?? 'http://127.0.0.1:8080';

export default defineConfig(({ mode }) => ({
  cacheDir: mode === 'e2e' ? 'node_modules/.vite-e2e' : undefined,
  plugins: [tailwindcss(), svelte()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': backend,
      '/health': backend,
      '/ready': backend,
      '/ws': { target: backend, ws: true },
    },
  },
  build: { assetsInlineLimit: 0 },
}));
