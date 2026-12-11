import type { Binding, ColorMode, OrderStatus, PaperSize, Sides } from '@/types';

const rupees = new Intl.NumberFormat('en-IN', { minimumFractionDigits: 0, maximumFractionDigits: 2 });

export function npr(paisa: number): string {
    return `Rs ${rupees.format(paisa / 100)}`;
}

export const paperLabels: Record<PaperSize, string> = { A4: 'A4', A3: 'A3', LEGAL: 'Legal' };
export const colorLabels: Record<ColorMode, string> = { BW: 'Black & white', COLOR: 'Full colour' };
export const sidesLabels: Record<Sides, string> = { SINGLE: 'Single sided', DOUBLE: 'Double sided' };
export const bindingLabels: Record<Binding, string> = {
    NONE: 'No binding',
    STAPLE: 'Staple',
    SPIRAL: 'Spiral',
    HARD: 'Hard binding',
};
export const statusLabels: Record<OrderStatus, string> = {
    PENDING: 'Waiting',
    PRINTING: 'Printing',
    READY: 'Ready to collect',
    COLLECTED: 'Collected',
    CANCELLED: 'Cancelled',
};

export function timeAgo(iso: string): string {
    const minutes = Math.max(0, Math.round((Date.now() - new Date(iso).getTime()) / 60000));
    if (minutes < 1) return 'just now';
    if (minutes < 60) return `${minutes} min ago`;
    const hours = Math.round(minutes / 60);
    return hours < 24 ? `${hours} h ago` : new Date(iso).toLocaleDateString();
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
