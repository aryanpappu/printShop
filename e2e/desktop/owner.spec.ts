import type { Page } from '@playwright/test';

import { authFile, expect, test } from '../fixtures';

test.use({ storageState: authFile.owner });

// A price the customer tests don't use, so changing it can't move their totals.
const priceLabel = 'A3 Full colour Double sided';

async function savePrice(page: Page, value: string) {
    const price = page.getByRole('textbox', { name: priceLabel, exact: true });
    await price.fill(value);
    await page.getByRole('button', { name: 'Save changes' }).click();
    await expect(page.getByRole('alert').filter({ hasText: 'Settings saved.' })).toBeVisible();
}

test('the owner changes a price on the settings page and it is saved', async ({ page }) => {
    await page.goto('/staff/settings');
    await expect(page.getByRole('heading', { level: 1, name: 'Prices & QR code' })).toBeVisible();

    const price = page.getByRole('textbox', { name: priceLabel, exact: true });
    await expect(price).toBeVisible();
    const before = await price.inputValue();
    const changed = before.startsWith('21') ? '22' : '21';

    try {
        await savePrice(page, changed);

        await page.reload();
        await expect(page.getByRole('textbox', { name: priceLabel, exact: true })).toHaveValue(
            new RegExp(`^${changed}(\\.0+)?$`),
        );
    } finally {
        // Put the demo price back for whoever uses the demo next.
        if (before !== '') await savePrice(page, before);
    }
});

test('the owner’s reports page shows the totals', async ({ page }) => {
    await page.goto('/staff/reports');
    await expect(page.getByRole('heading', { level: 1, name: 'Reports' })).toBeVisible();

    // The demo has three weeks of history.
    await page.getByRole('button', { name: 'Last 30 days' }).click();
    await expect(page).toHaveURL(/[?&]from=\d{4}-\d{2}-\d{2}/);

    for (const tile of ['Orders', 'Collected', 'Revenue collected', 'Unpaid outstanding']) {
        await expect(page.getByText(tile, { exact: true }).first()).toBeVisible();
    }

    const total = page.getByRole('row').filter({ has: page.getByRole('cell', { name: 'Total', exact: true }) });
    await expect(total).toHaveCount(1);
    await expect
        .poll(async () => Number((await total.getByRole('cell').nth(1).innerText()).replace(/\D/g, '')), {
            message: 'orders in the last 30 days',
        })
        .toBeGreaterThan(0);
    await expect(total.getByRole('cell').nth(4)).toHaveText(/^Rs [\d,.]+$/);
});
