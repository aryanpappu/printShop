import { authFile, expect, logins, test as setup } from './fixtures';

// Signs in once per demo login and saves the browser state, so the other
// tests start signed in. Two sign-ins per run keep well under nginx's and
// the app's login limits (docker/nginx.conf, handlers/sessions).
for (const role of ['staff', 'owner'] as const) {
    setup(`sign in as the demo ${role}`, async ({ page }) => {
        await page.goto('/login');
        await expect(page.getByRole('heading', { name: 'Shop staff login' })).toBeVisible();

        await page.getByRole('textbox', { name: /^Email/ }).fill(logins[role].email);
        await page.getByLabel(/^Password/).fill(logins.password);
        await page.getByRole('button', { name: 'Log in', exact: true }).click();

        await page.waitForURL(/\/staff\/?$/);
        await expect(page.getByRole('heading', { level: 1, name: 'Print queue' })).toBeVisible();

        await page.context().storageState({ path: authFile[role] });
    });
}
