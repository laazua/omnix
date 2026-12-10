const { defineConfig } = require('@playwright/test');

const port = Number(process.env.OMNIX_E2E_PORT || 8791);
const baseURL = `http://127.0.0.1:${port}`;

module.exports = defineConfig({
  testDir: '.',
  timeout: 30000,
  expect: { timeout: 5000 },
  workers: 1,
  fullyParallel: false,
  reporter: [['list'], ['html', { outputFolder: 'report', open: 'never' }]],
  use: {
    baseURL,
    headless: true,
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
  webServer: {
    command: 'bash start-server.sh',
    url: `${baseURL}/login`,
    reuseExistingServer: false,
    timeout: 60000,
  },
});
