import { getLocale, isLocale, latinDigits, t, translate } from '@/i18n';
import type { Locale } from '@/i18n';
import { npr, translatedLabels } from '@/lib/format';
import type { Order, ServiceUnit } from '@/types';

/** The Orders page focuses its search box once when it finds this flag. */
export const FOCUS_SEARCH_KEY = 'chhapo.orders.focusSearch';

export const unitLabels = translatedLabels<ServiceUnit>({
    page: 'unit.page',
    piece: 'unit.piece',
    set: 'unit.set',
    photo: 'unit.photo',
    hour: 'unit.hour',
    form: 'unit.form',
});

/** "Rs 30 per piece" */
export function perUnit(paisa: number, unit: ServiceUnit): string {
    return t('unit.per', { price: npr(paisa), unit: unitLabels[unit] });
}

/** "2 pieces" */
export function quantityLabel(quantity: number, unit: ServiceUnit): string {
    return t(`unit.count.${unit}`, { count: quantity });
}

/**
 * Reads a price typed in rupees ("30", "12.5", "12.50") as paisa. Anything
 * else, such as "1,50" or "-3", is null, so a typo never becomes Rs 0.
 */
export function parseRupees(text: string): number | null {
    // Nepali digits (३०) are typed on Nepali keyboards; read them as 0-9.
    const match = /^\s*(\d{1,6})(?:\.(\d{1,2}))?\s*$/.exec(latinDigits(text));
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

const rupees = new Intl.NumberFormat('en-IN', { maximumFractionDigits: 2 });

/**
 * The prefilled message staff send from their own phone, in the language
 * the customer placed the order in (or the staff's own for a counter order
 * with none).
 */
export function customerMessage(order: Order, shopName: string): string {
    const locale: Locale = isLocale(order.locale) ? order.locale : getLocale();
    const m = (key: Parameters<typeof translate>[1], vars?: Record<string, string>) => translate(locale, key, vars);
    const amount = rupees.format(order.total_paisa / 100);
    const named = order.customer_name && order.customer_name !== 'Walk-in';
    const greeting = named ? m('message.greeting_named', { name: order.customer_name }) : m('message.greeting');
    const total = m(order.payment_status === 'PAID' ? 'message.total_paid' : 'message.total', {
        amount: locale === 'ne' ? `रु. ${amount}` : `Rs ${amount}`,
    });
    const vars = { code: order.code, shop: shopName };

    switch (order.status) {
        case 'READY':
            return `${greeting} ${m('message.ready', vars)} ${total}`;
        case 'PRINTING':
            return `${greeting} ${m('message.printing', vars)} ${total}`;
        case 'PENDING':
            return `${greeting} ${m('message.pending', vars)} ${total}`;
        default:
            return `${greeting} ${m('message.other', vars)}`;
    }
}

export function whatsAppLink(number: string, text: string): string {
    return `https://wa.me/${number}?text=${encodeURIComponent(text)}`;
}

export function viberLink(number: string, text: string): string {
    return `viber://chat?number=${encodeURIComponent('+' + number)}&draft=${encodeURIComponent(text)}`;
}
