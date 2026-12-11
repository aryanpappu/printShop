import { expect, test } from '../fixtures';
import { addPdf, mobileField, nameField, openOrderPage, sendButton } from '../support/customer';

// The demo shop's starting prices (pricing.Defaults in support/pricing):
// A4 black & white single-sided is Rs 2 a page, and nothing is discounted.
// The owner test changes a different price, so these stay put.
const a4BlackAndWhite = 2;

test.describe('A customer on a phone', () => {
    test('sends a PDF and lands on the status page with the order code and the queue', async ({ page }) => {
        await openOrderPage(page);
        await expect(page.getByTestId('order-total')).toHaveText('Rs 0');

        await addPdf(page, 'e2e-assignment.pdf', 3);

        // Settings: A4, black & white, single sided, two copies.
        await page.getByRole('button', { name: /^A4/ }).click();
        await page.getByRole('button', { name: 'Black & white' }).click();
        await page.getByRole('button', { name: 'Single sided' }).click();
        await expect(page.getByRole('button', { name: 'Black & white' })).toHaveAttribute('aria-pressed', 'true');
        await expect(page.getByTestId('order-total')).toHaveText(`Rs ${3 * a4BlackAndWhite}`);

        await page.getByRole('button', { name: 'One copy more' }).click();
        await expect(page.getByRole('textbox', { name: 'Copies' })).toHaveValue('2');
        await expect(page.getByTestId('order-total')).toHaveText(`Rs ${3 * 2 * a4BlackAndWhite}`);

        // Name and mobile; the bottom bar then shows the estimate, not a reason.
        await expect(sendButton(page)).toBeDisabled();
        await expect(sendButton(page)).toHaveAccessibleDescription('Enter your name');
        await nameField(page).fill('E2E Phone Customer');
        await mobileField(page).fill('9841234567');
        await expect(sendButton(page)).toBeEnabled();
        await expect(sendButton(page)).toHaveAccessibleDescription(/Estimated total/);

        await sendButton(page).click();

        await page.waitForURL(/\/orders\/[0-9a-f-]{36}$/);
        await expect(page.getByTestId('order-code')).toHaveText(/^[A-Z0-9]{4,10}$/);
        await expect(page.getByText('The shop has your order and will start printing soon.')).toBeVisible();
        // The demo queue always has orders waiting, but a fresh one may be next.
        await expect(page.getByText(/next in line|orders? before yours/)).toBeVisible();
        await expect(page.getByText('e2e-assignment.pdf')).toBeVisible();
        await expect(page.getByText(`Rs ${3 * 2 * a4BlackAndWhite}`).first()).toBeVisible();
    });
});

test.describe('The order page refuses what it can’t send', () => {
    test('without a file, Send stays off and the bottom bar says why', async ({ page }) => {
        await openOrderPage(page);

        await nameField(page).fill('E2E No File');
        await expect(sendButton(page)).toBeDisabled();
        await expect(sendButton(page)).toHaveAccessibleDescription('Add a file to continue');

        // Pressing the disabled button sends nothing: still on the order page.
        await sendButton(page).click({ force: true });
        await expect(page).toHaveURL(/\/s\/demo$/);
    });

    test('a mobile number that isn’t Nepali shows the field error', async ({ page }) => {
        await openOrderPage(page);
        await addPdf(page, 'e2e-check.pdf', 1);
        await nameField(page).fill('E2E Wrong Mobile');

        await mobileField(page).fill('12345');
        await mobileField(page).blur();

        await expect(mobileField(page)).toHaveAttribute('aria-invalid', 'true');
        await expect(page.getByText('Enter a 10-digit mobile number that starts with 98 or 97.')).toBeVisible();
        await expect(sendButton(page)).toBeDisabled();
        await expect(sendButton(page)).toHaveAccessibleDescription('Check your mobile number');

        // Fixing it clears the error and lets the order go.
        await mobileField(page).fill('9812345678');
        await expect(mobileField(page)).not.toHaveAttribute('aria-invalid', 'true');
        await expect(sendButton(page)).toBeEnabled();
    });
});
