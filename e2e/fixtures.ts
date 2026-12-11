import { fileURLToPath } from 'node:url';

import { test as base, devices, expect } from '@playwright/test';
import type { BrowserContext, Page } from '@playwright/test';

export { expect };

/** The demo shop seeded by DEMO_MODE / demo:reset (database/seeders/demo.go). */
export const demoShop = 'demo';

/** Where the setup project keeps each demo login's signed-in browser state. */
export const authFile = {
    staff: fileURLToPath(new URL('.auth/staff.json', import.meta.url)),
    owner: fileURLToPath(new URL('.auth/owner.json', import.meta.url)),
};

/**
 * The demo logins (database/seeders/demo.go). The demo password is public on
 * purpose; E2E_* lets a run against another demo use its own.
 */
export const logins = {
    staff: { email: process.env.E2E_STAFF_EMAIL ?? 'staff@chhapo.test' },
    owner: { email: process.env.E2E_OWNER_EMAIL ?? 'owner@chhapo.test' },
    password: process.env.E2E_PASSWORD ?? 'password',
};

/**
 * English for every page the tests open. Customer pages default to Nepali:
 * the `lang` cookie picks the language and `?lang=en` sets it. The plain
 * cookie comes first; asking for `/?lang=en` then lets the server set the
 * cookie its own way (it may sign or encrypt it), so the tests don't depend
 * on how it is stored. Both use the context's cookie jar.
 */
export async function useEnglish(context: BrowserContext, baseURL: string): Promise<void> {
    await context.addCookies([{ name: 'lang', value: 'en', url: baseURL }]);
    const response = await context.request.get('/?lang=en', { maxRedirects: 5 });
    expect(response.status(), 'the home page answers').toBeLessThan(500);
}

interface Fixtures {
    /**
     * A customer's phone (Pixel 7) in its own browser context, beside the
     * test's own page: a staff test can place an order as a customer and
     * watch the customer's status page.
     */
    customerPage: Page;
}

export const test = base.extend<Fixtures>({
    context: async ({ context, baseURL }, use) => {
        await useEnglish(context, baseURL!);
        await use(context);
    },

    customerPage: async ({ browser, baseURL }, use) => {
        const context = await browser.newContext({
            ...devices['Pixel 7'],
            baseURL,
            locale: 'en-US',
            timezoneId: 'Asia/Kathmandu',
        });
        await useEnglish(context, baseURL!);
        const page = await context.newPage();
        await use(page);
        await context.close();
    },
});
