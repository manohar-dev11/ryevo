import { defineConfig } from '@playwright/test';
import { fileURLToPath } from 'node:url';

const origin = 'https://127.0.0.1:18443';

export default defineConfig({
  testDir: './e2e',
  grepInvert: /@development/,
  testMatch: ['library.spec.ts', 'computer.spec.ts', 'backbench.spec.ts', 'alpha2.spec.ts'],
  outputDir: './test-results/alpha',
  workers: 1,
  use: {
    baseURL: origin,
    ignoreHTTPSErrors: true,
    browserName: 'chromium',
    actionTimeout: 8_000,
    launchOptions: {
      executablePath: process.env.RYEVO_CHROME_PATH || undefined,
      args: ['--ignore-certificate-errors'],
    },
  },
  webServer: {
    command:
      'go test -p 2 -tags=ryevo_testgames -run "^TestAlphaBrowserServer$" -count=1 ./cmd/ryevo',
    cwd: fileURLToPath(new URL('..', import.meta.url)),
    url: `${origin}/ready`,
    ignoreHTTPSErrors: true,
    reuseExistingServer: false,
    timeout: 180_000,
    env: { RYEVO_ALPHA_TEST_DIST: fileURLToPath(new URL('./dist/', import.meta.url)) },
  },
});
