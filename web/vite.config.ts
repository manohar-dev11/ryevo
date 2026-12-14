import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';
import { readFile } from 'node:fs/promises';

const chessAssets = {
  'stockfish-19-lite-single.js': 'text/javascript; charset=utf-8',
  'stockfish-19-lite-single.wasm': 'application/wasm',
  'openings.tsv': 'text/plain; charset=utf-8',
} as const;

const backend = process.env.RYEVO_DEV_API_TARGET ?? 'http://127.0.0.1:8080';

export default defineConfig(({ mode }) => ({
  cacheDir: mode === 'e2e' ? 'node_modules/.vite-e2e' : undefined,
  plugins: [
    tailwindcss(),
    svelte(),
    {
      name: 'local-chess-assets',
      apply: 'serve',
      configureServer(server) {
        if (mode !== 'e2e' && mode !== 'chess') return;
        server.middlewares.use('/chess-assets', (req, res, next) => {
          const name = req.url?.slice(1) ?? '';
          if (req.method !== 'GET' || !Object.hasOwn(chessAssets, name)) return next();
          void readFile(new URL('./.chess-assets/' + name, import.meta.url)).then(
            (bytes) => {
              res.setHeader('Content-Type', chessAssets[name as keyof typeof chessAssets]);
              res.setHeader('X-Content-Type-Options', 'nosniff');
              res.setHeader(
                'Content-Security-Policy',
                "default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; connect-src 'self'",
              );
              res.end(bytes);
            },
            () => {
              res.statusCode = 404;
              res.end('Prepare the local Chess assets first.');
            },
          );
        });
      },
    },
  ],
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
