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
