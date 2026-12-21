import { defineConfig } from '@playwright/test';
import { fileURLToPath } from 'node:url';

const browserOrigin = 'http://127.0.0.1:15173';
const backend = 'http://127.0.0.1:18080';

export default defineConfig({
  testDir: './e2e',
  grepInvert: /@release/,
  workers: 1,
  timeout: 45_000,
  use: {
    baseURL: browserOrigin,
    browserName: 'chromium',
    actionTimeout: 8_000,
    launchOptions: { executablePath: process.env.RYEVO_CHROME_PATH || undefined },
  },
  webServer: [
    {
      command:
        'go test -p 2 -tags=ryevo_testgames -run "^TestBrowserGameServer$" -count=1 ./cmd/ryevo',
      cwd: fileURLToPath(new URL('..', import.meta.url)),
      url: `${backend}/ready`,
      reuseExistingServer: false,
      timeout: 180_000,
      env: {
        RYEVO_ENV: 'test',
        RYEVO_SQLITE_PATH: ':memory:',
        RYEVO_DATABASE_URL: '',
        RYEVO_SESSION_KEY: '',
        RYEVO_ALPHA_ACCESS_CODE: '',
        RYEVO_STATIC_DIR: '',
        RYEVO_HTTP_ADDR: '127.0.0.1:18080',
        RYEVO_PUBLIC_ORIGIN: browserOrigin,
      },
    },
    {
      command: 'npm run dev -- --mode e2e --port 15173 --strictPort --bypass-lock',
      url: browserOrigin,
      reuseExistingServer: false,
      env: { RYEVO_DEV_API_TARGET: backend },
    },
  ],
});
