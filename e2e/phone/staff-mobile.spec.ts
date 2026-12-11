import { authFile, expect, test } from '../fixtures';

test.use({ storageState: authFile.staff });

test('on a phone, staff get the bottom navigation instead of the top bar', async ({ page }) => {
    await page.goto('/staff');
    await expect(page.getByRole('heading', { level: 1, name: 'Print queue' })).toBeVisible();

    // Both bars are named "Staff pages"; on a phone only the bottom one shows.
    const nav = page.getByRole('navigation', { name: 'Staff pages' });
    await expect(nav).toHaveCount(1);
    await expect(nav).toBeVisible();
    await expect(page.getByRole('button', { name: 'Log out' })).toBeHidden();

    // It sits on the bottom edge of the screen.
    const box = await nav.boundingBox();
    const height = page.viewportSize()?.height ?? 0;
    expect(box, 'the bottom bar has a size').not.toBeNull();
    expect(Math.abs(box!.y + box!.height - height)).toBeLessThanOrEqual(1);

    for (const label of ['Queue', 'Orders', 'New order', 'More']) {
        await expect(nav.getByText(label, { exact: true })).toBeVisible();
    }

    // The everyday pages are one tap away.
    await nav.getByText('Orders', { exact: true }).click();
    await expect(page).toHaveURL(/\/staff\/orders$/);
    await expect(page.getByRole('heading', { level: 1, name: 'Orders' })).toBeVisible();

    // More opens the rest of the pages and the way out.
    await nav.getByRole('button', { name: 'More' }).click();
    const more = page.getByRole('list', { name: 'More pages' });
    await expect(more).toBeVisible();
    await expect(more.getByText('Account', { exact: true })).toBeVisible();
    await expect(more.getByText('Log out', { exact: true })).toBeVisible();
});
