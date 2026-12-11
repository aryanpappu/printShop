import { digits, getLocale } from '@/i18n';

// Every shop trades in Nepal time, whatever time zone the browser is in.
export const SHOP_TIME_ZONE = 'Asia/Kathmandu';

const dateTimeOptions: Intl.DateTimeFormatOptions = {
    timeZone: SHOP_TIME_ZONE,
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
    hour12: true,
};
const dateTime = new Intl.DateTimeFormat('en-GB', dateTimeOptions);
// Nepali month names with 0-9; digits() turns them Nepali when that's on.
const nepaliDateTime = new Intl.DateTimeFormat('ne-NP-u-nu-latn', dateTimeOptions);

const isoDay = new Intl.DateTimeFormat('en-CA', {
    timeZone: SHOP_TIME_ZONE,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
});

/** An instant as the shop reads it, such as "10 Dec 2026, 3:45 pm". */
export function shopDateTime(iso: string): string {
    if (getLocale() === 'ne') return digits(nepaliDateTime.format(new Date(iso)));
    return dateTime.format(new Date(iso));
}

/** Today in the shop's time zone as YYYY-MM-DD. */
export function shopToday(): string {
    return isoDay.format(new Date());
}

/** Adds whole days to a YYYY-MM-DD date. */
export function addDays(day: string, days: number): string {
    const [y, m, d] = day.split('-').map(Number);
    const next = new Date(Date.UTC(y, m - 1, d + days));
    return next.toISOString().slice(0, 10);
}

/** A YYYY-MM-DD date for headings, such as "Thu, 10 Dec". */
export function dayLabel(day: string): string {
    const [y, m, d] = day.split('-').map(Number);
    const nepali = getLocale() === 'ne';
    return digits(
        new Date(Date.UTC(y, m - 1, d)).toLocaleDateString(nepali ? 'ne-NP-u-nu-latn' : 'en-GB', {
            timeZone: 'UTC',
            weekday: 'short',
            day: 'numeric',
            month: 'short',
        }),
    );
}
