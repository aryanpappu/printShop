import { npr } from '@/lib/format';
import type { Order, ServiceUnit } from '@/types';

/** The Orders page focuses its search box once when it finds this flag. */
export const FOCUS_SEARCH_KEY = 'chhapo.orders.focusSearch';

export const unitLabels: Record<ServiceUnit, string> = {
    page: 'page',
    piece: 'piece',
    set: 'set',
    photo: 'photo',
    hour: 'hour',
    form: 'form',
};

/** "Rs 30 per piece" */
export function perUnit(paisa: number, unit: ServiceUnit): string {
    return `${npr(paisa)} per ${unitLabels[unit]}`;
}

/** "2 pieces" */
export function quantityLabel(quantity: number, unit: ServiceUnit): string {
    return `${quantity} ${unitLabels[unit]}${quantity === 1 ? '' : 's'}`;
}

/**
 * Reads a price typed in rupees ("30", "12.5", "12.50") as paisa. Anything
 * else, such as "1,50" or "-3", is null, so a typo never becomes Rs 0.
 */
export function parseRupees(text: string): number | null {
    const match = /^\s*(\d{1,6})(?:\.(\d{1,2}))?\s*$/.exec(text);
    if (!match) return null;
    return Number(match[1]) * 100 + Number((match[2] ?? '').padEnd(2, '0'));
}

/** Paisa as a rupee amount for an input field: 3000 → "30", 1250 → "12.50". */
export function rupeesInput(paisa: number): string {
    return paisa % 100 === 0 ? String(paisa / 100) : (paisa / 100).toFixed(2);
}

/**
 * The customer's number in international form without the plus (for wa.me),
 * or null when it isn't a Nepali mobile number that WhatsApp or Viber could
 * reach.
 */
export function mobileNumber(phone: string): string | null {
    const digits = phone.replace(/[^\d]/g, '');
    if (/^9[78]\d{8}$/.test(digits)) return `977${digits}`;
    if (/^9779[78]\d{8}$/.test(digits)) return digits;
    return null;
}

/** The prefilled message staff send from their own phone. */
export function customerMessage(order: Order, shopName: string): string {
    const greeting =
        order.customer_name && order.customer_name !== 'Walk-in' ? `Namaste ${order.customer_name}, ` : 'Namaste, ';
    const total = `Total ${npr(order.total_paisa)}${order.payment_status === 'PAID' ? ' (paid)' : ''}.`;

    switch (order.status) {
        case 'READY':
            return `${greeting}your order ${order.code} at ${shopName} is ready to collect. ${total}`;
        case 'PRINTING':
            return `${greeting}we're printing your order ${order.code} at ${shopName} now. ${total}`;
        case 'PENDING':
            return `${greeting}we've got your order ${order.code} at ${shopName}. ${total}`;
        default:
            return `${greeting}this is ${shopName} about your order ${order.code}.`;
    }
}

export function whatsAppLink(number: string, text: string): string {
    return `https://wa.me/${number}?text=${encodeURIComponent(text)}`;
}

export function viberLink(number: string, text: string): string {
    return `viber://chat?number=${encodeURIComponent('+' + number)}&draft=${encodeURIComponent(text)}`;
}
