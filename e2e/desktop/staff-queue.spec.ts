import { authFile, expect, test } from '../fixtures';
import { placeOrder } from '../support/customer';

test.use({ storageState: authFile.staff });

test('staff move a customer’s order through the queue while the customer watches', async ({ page, customerPage }) => {
    // A customer orders from their phone.
    const customer = `E2E Queue ${Date.now()}`;
    const order = await placeOrder(customerPage, { name: customer, mobile: '9801234567' });
    await expect(customerPage.getByText('Received', { exact: true })).toBeVisible();

    // The staff queue shows it in New.
    await page.goto('/staff');
    await expect(page.getByRole('heading', { level: 1, name: 'Print queue' })).toBeVisible();
    const card = page.getByRole('article').filter({ hasText: order.code });
    await expect(
        page.getByRole('region', { name: 'New', exact: true }).getByRole('article').filter({ hasText: order.code }),
    ).toBeVisible();
    await expect(card).toContainText(customer);
    await expect(card).toContainText('e2e-notes.pdf');

    await card.getByRole('button', { name: 'Start printing' }).click();
    await expect(
        page
            .getByRole('region', { name: 'Printing', exact: true })
            .getByRole('article')
            .filter({ hasText: order.code }),
    ).toBeVisible();

    await card.getByRole('button', { name: 'Mark ready' }).click();
    await expect(
        page
            .getByRole('region', { name: 'Ready to collect', exact: true })
            .getByRole('article')
            .filter({ hasText: order.code }),
    ).toBeVisible();

    // The customer's page says it's ready (it polls; a reload is quicker).
    await customerPage.reload();
    await expect(
        customerPage.getByText('Your prints are ready. Show this code at the counter and pay there.'),
    ).toBeVisible();
    await expect(customerPage.getByTestId('order-code')).toHaveText(order.code);

    await card.getByRole('button', { name: 'Collected', exact: true }).click();
    await expect(card).toHaveCount(0);
    const finished = page.getByRole('row').filter({ hasText: order.code });
    await expect(finished).toContainText('Collected');

    await customerPage.reload();
    await expect(customerPage.getByText('Collected. Thanks for printing with us!')).toBeVisible();
    // Nothing more to follow, so the queue line is gone.
    await expect(customerPage.getByText(/next in line|orders? before yours/)).toHaveCount(0);
});
