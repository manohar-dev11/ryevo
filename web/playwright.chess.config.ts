import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  testMatch: 'chess-studio.spec.ts',
  outputDir: './test-results/chess',
  workers: 1,
  timeout: 45_000,
  use: {
    baseURL: 'http://127.0.0.1:15179',
    browserName: 'chromium',
    launchOptions: { executablePath: process.env.RYEVO_CHROME_PATH || undefined },
  },
  webServer: {
    command: 'npm run dev -- --mode chess --port 15179 --strictPort --bypass-lock',
    url: 'http://127.0.0.1:15179',
    reuseExistingServer: false,
  },
});
