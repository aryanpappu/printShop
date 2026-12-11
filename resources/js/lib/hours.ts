import { digits, getLocale, t } from '@/i18n';
import type { TKey } from '@/i18n';
import type { ShopClosure, ShopHoursStatus, ShopOpening } from '@/types';

/** clock12 writes "19:00" as "7 pm", "09:30" as "9:30 am" and "24:00" as "midnight". */
export function clock12(value: string): string {
    const [h, m] = value.split(':').map((part) => Number.parseInt(part, 10));
    if (Number.isNaN(h) || Number.isNaN(m)) return value;
    if (h === 24 || (h === 0 && m === 0)) return t('clock.midnight');
    if (h === 12 && m === 0) return t('clock.noon');
    const hour = h % 12 === 0 ? 12 : h % 12;
    const time = m === 0 ? String(hour) : `${hour}:${String(m).padStart(2, '0')}`;
    return t(h < 12 ? 'clock.am' : 'clock.pm', { time: digits(time) });
}

/** shortDate writes "2026-10-12" as "12 Oct" (or "12 Oct 2027" in another year). */
export function shortDate(value: string, today = new Date()): string {
    const date = new Date(`${value}T00:00:00Z`);
    if (Number.isNaN(date.getTime())) return value;
    const sameYear = date.getUTCFullYear() === today.getFullYear();
    return digits(
        date.toLocaleDateString(getLocale() === 'ne' ? 'ne-NP-u-nu-latn' : 'en-GB', {
            day: 'numeric',
            month: 'short',
            year: sameYear ? undefined : 'numeric',
            timeZone: 'UTC',
        }),
    );
}

/** opensText says when the shop next opens: "today at 9 am", "tomorrow at 9 am", "on Sunday at 9 am". */
export function opensText(next: ShopOpening): string {
    const time = clock12(next.time);
    if (next.in_days === 0) return t('hours.opens_today', { time });
    if (next.in_days === 1) return t('hours.opens_tomorrow', { time });
    const weekday = weekdayName(next.weekday);
    if (next.in_days < 7) return t('hours.opens_weekday', { weekday, time });
    return t('hours.opens_date', { weekday, date: shortDate(next.date), time });
}

/** A weekday the server names in English ("Sunday"), in the current language. */
export function weekdayName(weekday: string): string {
    const key = `weekday.${weekday.toLowerCase()}`;
    const name = t(key as TKey);
    return name === key ? weekday : name;
}

/** closureText names a closure: "Dashain, 12 Oct to 16 Oct". */
export function closureText(closure: ShopClosure): string {
    const when =
        closure.from === closure.to
            ? shortDate(closure.from)
            : t('hours.range', { from: shortDate(closure.from), to: shortDate(closure.to) });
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
            title: status.closes_at ? t('hours.open_closes', { time: clock12(status.closes_at) }) : t('hours.open'),
        };
    }

    const reason = status.closure
        ? status.closure.note
            ? t('hours.closed_for_until', { note: status.closure.note, date: shortDate(status.closure.to) })
            : t('hours.closed_until', { date: shortDate(status.closure.to) })
        : t('hours.closed');
    if (!status.next_open) return { open: false, title: reason };
    if (!ordering)
        return { open: false, title: t('hours.reason_opens', { reason, when: opensText(status.next_open) }) };

    return {
        open: false,
        title: t('hours.reason_printed', { reason, when: opensText(status.next_open) }),
        detail: t('hours.still_send'),
    };
}
