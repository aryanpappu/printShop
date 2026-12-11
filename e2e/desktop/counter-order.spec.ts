import { authFile, expect, test } from '../fixtures';

test.use({ storageState: authFile.staff });

// "Lamination A4" is in every new shop's service catalogue
// (actions.DefaultServices), the demo shop's included.
const service = 'Lamination A4';

test('a counter order with a service, done now, shows up in the order history', async ({ page }) => {
    const customer = `E2E Counter ${Date.now()}`;

    await page.goto('/staff');
    // A link styled as a button.
    await page.getByRole('link', { name: 'New counter order' }).click();
    await expect(page.getByRole('heading', { level: 1, name: 'New counter order' })).toBeVisible();

    const save = page.getByRole('button', { name: /^Save order/ });
    await expect(save).toBeDisabled();
    await expect(page.getByText('Pick a service or add a file')).toBeVisible();

    await page.getByRole('button', { name: `Add ${service}`, exact: true }).click();
    await page.getByRole('button', { name: `One more ${service}` }).click();
    await expect(page.getByRole('textbox', { name: `How many ${service}` })).toHaveValue('2');

    await page.getByRole('textbox', { name: /^Name/ }).fill(customer);
    await page.getByRole('group', { name: 'Start the order as' }).getByRole('button', { name: 'Done now' }).click();
    await expect(page.getByRole('button', { name: 'Done now' })).toHaveAttribute('aria-pressed', 'true');

    await expect(save).toBeEnabled();
    await save.click();

    // Done now opens the finished order with a toast.
    await expect(page.getByRole('alert').filter({ hasText: /Counter order \w+ saved\./ })).toBeVisible();
    await expect(page.getByText(customer).first()).toBeVisible();

    // The order history finds it, collected.
    await page.goto(`/staff/orders?q=${encodeURIComponent(customer)}`);
    await expect(page.getByRole('heading', { level: 1, name: 'Orders' })).toBeVisible();
    const row = page.getByRole('row').filter({ hasText: customer });
    await expect(row).toHaveCount(1);
    await expect(row).toContainText('Counter');
    await expect(row).toContainText('Collected');
});
