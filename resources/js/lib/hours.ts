import type { ShopClosure, ShopHoursStatus, ShopOpening } from '@/types';

/** clock12 writes "19:00" as "7 pm", "09:30" as "9:30 am" and "24:00" as "midnight". */
export function clock12(value: string): string {
    const [h, m] = value.split(':').map((part) => Number.parseInt(part, 10));
    if (Number.isNaN(h) || Number.isNaN(m)) return value;
    if (h === 24 || (h === 0 && m === 0)) return 'midnight';
    if (h === 12 && m === 0) return 'noon';
    const suffix = h < 12 ? 'am' : 'pm';
    const hour = h % 12 === 0 ? 12 : h % 12;
    return m === 0 ? `${hour} ${suffix}` : `${hour}:${String(m).padStart(2, '0')} ${suffix}`;
}

/** shortDate writes "2026-10-12" as "12 Oct" (or "12 Oct 2027" in another year). */
export function shortDate(value: string, today = new Date()): string {
    const date = new Date(`${value}T00:00:00Z`);
    if (Number.isNaN(date.getTime())) return value;
    const sameYear = date.getUTCFullYear() === today.getFullYear();
    return date.toLocaleDateString('en-GB', {
        day: 'numeric',
        month: 'short',
        year: sameYear ? undefined : 'numeric',
        timeZone: 'UTC',
    });
}

/** opensText says when the shop next opens: "today at 9 am", "tomorrow at 9 am", "on Sunday at 9 am". */
export function opensText(next: ShopOpening): string {
    const time = clock12(next.time);
    if (next.in_days === 0) return `today at ${time}`;
    if (next.in_days === 1) return `tomorrow at ${time}`;
    if (next.in_days < 7) return `on ${next.weekday} at ${time}`;
    return `on ${next.weekday}, ${shortDate(next.date)} at ${time}`;
}

/** closureText names a closure: "Dashain, 12 Oct to 16 Oct". */
export function closureText(closure: ShopClosure): string {
    const when =
        closure.from === closure.to
            ? shortDate(closure.from)
            : `${shortDate(closure.from)} to ${shortDate(closure.to)}`;
    return closure.note ? `${closure.note}, ${when}` : when;
}

export interface HoursSummary {
    open: boolean;
    title: string;
    detail?: string;
}

/**
 * hoursSummary is the one line the order page shows about the shop right
 * now, or null when the owner hasn't set opening hours.
 */
export function hoursSummary(status: ShopHoursStatus | undefined, ordering: boolean): HoursSummary | null {
    if (!status?.configured) return null;
    if (status.open_now) {
        return {
            open: true,
            title: status.closes_at ? `Open now, closes at ${clock12(status.closes_at)}` : 'Open now',
        };
    }

    const reason = status.closure
        ? `Closed${status.closure.note ? ` for ${status.closure.note}` : ''} until ${shortDate(status.closure.to)}`
        : 'Closed now';
    if (!status.next_open) return { open: false, title: reason };
    if (!ordering) return { open: false, title: `${reason} — opens ${opensText(status.next_open)}` };

    return {
        open: false,
        title: `${reason} — your order will be printed when the shop opens ${opensText(status.next_open)}`,
        detail: 'You can still send your order now.',
    };
}
