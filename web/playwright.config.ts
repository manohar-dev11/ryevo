import { defineConfig } from '@playwright/test';
import { fileURLToPath } from 'node:url';

const browserOrigin = 'http://127.0.0.1:15173';
const backend = 'http://127.0.0.1:18080';

export default defineConfig({
  testDir: './e2e',
  workers: 1,
  timeout: 45_000,
  use: {
    baseURL: browserOrigin,
    browserName: 'chromium',
    launchOptions: { executablePath: process.env.RYEVO_CHROME_PATH || undefined },
  },
  webServer: [
    {
      command: 'go run -p 2 ./cmd/ryevo',
      cwd: fileURLToPath(new URL('..', import.meta.url)),
      url: `${backend}/ready`,
      reuseExistingServer: false,
      timeout: 180_000,
      env: {
        RYEVO_ENV: 'test',
        RYEVO_SQLITE_PATH: ':memory:',
        RYEVO_DATABASE_URL: '',
        RYEVO_HTTP_ADDR: '127.0.0.1:18080',
        RYEVO_PUBLIC_ORIGIN: browserOrigin,
      },
    },
    {
      command: 'npm run dev -- --port 15173',
      url: browserOrigin,
      reuseExistingServer: false,
      env: { RYEVO_DEV_API_TARGET: backend },
    },
  ],
});
