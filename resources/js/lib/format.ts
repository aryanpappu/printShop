import { digits, formatNumber, getLocale, t } from '@/i18n';
import type { TKey } from '@/i18n';
import type { Binding, ColorMode, OrderStatus, PaperSize, Sides } from '@/types';

/** An amount in paisa as the shop writes it: "Rs 1,250", or "रु. १,२५०" in Nepali. */
export function npr(paisa: number): string {
    const amount = formatNumber(paisa / 100);
    return getLocale() === 'ne' ? `रु. ${amount}` : `Rs ${amount}`;
}

/**
 * A record of labels that reads each label in the current language when it
 * is used, so `statusLabels[status]` follows the language switch.
 */
export function translatedLabels<K extends string>(keys: Record<K, TKey>): Record<K, string> {
    const labels = {} as Record<K, string>;
    for (const name of Object.keys(keys) as K[]) {
        Object.defineProperty(labels, name, { enumerable: true, get: () => t(keys[name]) });
    }
    return labels;
}

export const paperLabels = translatedLabels<PaperSize>({ A4: 'paper.A4', A3: 'paper.A3', LEGAL: 'paper.LEGAL' });
export const colorLabels = translatedLabels<ColorMode>({ BW: 'color.BW', COLOR: 'color.COLOR' });
export const sidesLabels = translatedLabels<Sides>({ SINGLE: 'sides.SINGLE', DOUBLE: 'sides.DOUBLE' });
export const bindingLabels = translatedLabels<Binding>({
    NONE: 'binding.NONE',
    STAPLE: 'binding.STAPLE',
    SPIRAL: 'binding.SPIRAL',
    HARD: 'binding.HARD',
});
export const statusLabels = translatedLabels<OrderStatus>({
    PENDING: 'status.PENDING',
    PRINTING: 'status.PRINTING',
    READY: 'status.READY',
    COLLECTED: 'status.COLLECTED',
    CANCELLED: 'status.CANCELLED',
});

export function timeAgo(iso: string): string {
    const minutes = Math.max(0, Math.round((Date.now() - new Date(iso).getTime()) / 60000));
    if (minutes < 1) return t('time.just_now');
    if (minutes < 60) return t('time.minutes_ago', { n: minutes });
    const hours = Math.round(minutes / 60);
    if (hours < 24) return t('time.hours_ago', { n: hours });
    return digits(new Date(iso).toLocaleDateString(getLocale() === 'ne' ? 'ne-NP-u-nu-latn' : undefined));
}

// The same pattern as orders.MobilePattern on the server: a Nepali mobile
// number (98XXXXXXXX or 97XXXXXXXX), optionally after +977, with spaces or
// dashes between digits. Only these numbers can get the ready SMS.
const mobilePattern = /^(\+?977[ -]?)?9[78]([ -]?[0-9]){8}$/;

export function isNepaliMobile(value: string): boolean {
    return mobilePattern.test(value.trim());
}

// telHref turns a typed phone number into a tap-to-call link.
export function telHref(phone: string): string {
    return `tel:${phone.replace(/[^0-9+]/g, '')}`;
}
