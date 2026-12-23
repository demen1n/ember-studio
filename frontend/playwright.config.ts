import { defineConfig, devices } from '@playwright/test';

const url = 'http://127.0.0.1:5198';

// The tests run the built bundle with a mock of the Go side: no database,
// no network. `npm run build` goes first, `make e2e` does both.
export default defineConfig({
  testDir: 'e2e',
  testMatch: '*.e2e.ts', // Vitest takes *.test.ts
  outputDir: 'node_modules/.cache/e2e',
  fullyParallel: true,
  forbidOnly: true,
  retries: 0, // a flaky test is a bug
  reporter: 'list',
  use: {
    baseURL: url,
    browserName: 'chromium',
    // Windows is the target: the keys are those of Windows on any machine.
    userAgent: devices['Desktop Edge'].userAgent,
    viewport: { width: 1280, height: 800 },
    locale: 'ru-RU',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  webServer: {
    command: 'npx vite preview --host 127.0.0.1 --port 5198 --strictPort',
    url,
    reuseExistingServer: false,
  },
});
