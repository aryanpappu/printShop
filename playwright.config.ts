import { defineConfig, devices } from '@playwright/test';

/**
 * Browser end-to-end tests (e2e/). They drive a running stack with the demo
 * shop seeded (DEMO_MODE=true): see "Browser tests" in README.md.
 *
 *   E2E_BASE_URL   where the stack answers (default http://127.0.0.1:8080;
 *                  in production mode it must match the stack's APP_URL host)
 */
const baseURL = process.env.E2E_BASE_URL ?? 'http://127.0.0.1:8080';
const ci = Boolean(process.env.CI);

export default defineConfig({
    testDir: './e2e',
    outputDir: './test-results',
    // The tests share one demo shop and its queue, and two sign-ins: one at a
    // time keeps them independent and under the login rate limits.
    fullyParallel: false,
    workers: 1,
    retries: ci ? 1 : 0,
    forbidOnly: ci,
    timeout: 60_000,
    expect: { timeout: 10_000 },
    reporter: ci
        ? [['list'], ['html', { open: 'never', outputFolder: 'playwright-report' }], ['github']]
        : [['list'], ['html', { open: 'never', outputFolder: 'playwright-report' }]],
    use: {
        baseURL,
        locale: 'en-US',
        // Reports count days in Nepal time; so does the browser.
        timezoneId: 'Asia/Kathmandu',
        trace: 'retain-on-failure',
        screenshot: 'only-on-failure',
        video: 'retain-on-failure',
        actionTimeout: 15_000,
        navigationTimeout: 30_000,
    },
    projects: [
        {
            // Signs in once as the demo staff and owner and saves the state.
            name: 'setup',
            testMatch: /auth\.setup\.ts$/,
            use: { ...devices['Desktop Chrome'] },
        },
        {
            name: 'phone',
            testDir: './e2e/phone',
            use: { ...devices['Pixel 7'] },
            dependencies: ['setup'],
        },
        {
            name: 'desktop',
            testDir: './e2e/desktop',
            use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } },
            dependencies: ['setup'],
        },
    ],
});
