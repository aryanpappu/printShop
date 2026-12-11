import type { Page } from '@playwright/test';

import { demoShop, expect } from '../fixtures';
import { makePdf } from './pdf';

/** The send button's accessible description is the bottom bar's reason. */
export function sendButton(page: Page) {
    return page.getByRole('button', { name: /^(Send to shop|Sending…)$/ });
}

export function nameField(page: Page) {
    return page.getByRole('textbox', { name: /^Name\b/ });
}

export function mobileField(page: Page) {
    return page.getByRole('textbox', { name: /^Mobile number/ });
}

/** Opens the demo shop's order page and waits for it to be ready. */
export async function openOrderPage(page: Page): Promise<void> {
    await page.goto(`/s/${demoShop}`);
    await expect(page.getByRole('heading', { level: 2, name: 'Add your files' })).toBeVisible();
}

/** Picks a PDF with the page's own "Add files" button, as a customer would. */
export async function addPdf(page: Page, name: string, pages: number): Promise<void> {
    const chooser = page.waitForEvent('filechooser');
    await page.getByRole('button', { name: /^Add (more )?files$/ }).click();
    await (await chooser).setFiles({ name, mimeType: 'application/pdf', buffer: makePdf(pages) });

    // The file card shows its page count once the server has it.
    const card = page.getByRole('listitem').filter({ hasText: name });
    await expect(card.getByText(new RegExp(`^${pages} pages?`))).toBeVisible();
}

export interface PlacedOrder {
    code: string;
    /** The customer's status page, /orders/{uuid}. */
    url: string;
}

/**
 * Places an order on the demo shop's page from start to finish: one PDF,
 * black & white, the given copies, the customer's name (and mobile), then
 * Send. Returns the order code from the status page.
 */
export async function placeOrder(
    page: Page,
    {
        name,
        mobile,
        copies = 1,
        file = 'e2e-notes.pdf',
    }: { name: string; mobile?: string; copies?: number; file?: string },
): Promise<PlacedOrder> {
    await openOrderPage(page);
    await addPdf(page, file, 2);

    await page.getByRole('button', { name: 'Black & white' }).click();
    for (let i = 1; i < copies; i++) {
        await page.getByRole('button', { name: 'One copy more' }).click();
    }

    await nameField(page).fill(name);
    if (mobile) await mobileField(page).fill(mobile);

    await expect(sendButton(page)).toBeEnabled();
    await sendButton(page).click();

    await page.waitForURL(/\/orders\/[0-9a-f-]{36}$/);
    const code = page.getByTestId('order-code');
    await expect(code).toHaveText(/^[A-Z0-9]{4,10}$/);

    return { code: (await code.innerText()).trim(), url: page.url() };
}
