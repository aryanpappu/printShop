// Bikram Sambat (BS) dates, the calendar Nepali shops and offices use. The
// month lengths are the same table as support/nepalidate on the server (BS
// 2068 to 2100); keep the two in step.
import { digits, t } from '@/i18n';
import type { TKey } from '@/i18n';

export const BS_MIN_YEAR = 2068;
export const BS_MAX_YEAR = 2100;

// AD 2011-04-14 is BS 2068-01-01.
const EPOCH = Date.UTC(2011, 3, 14);
const DAY = 86_400_000;

// prettier-ignore
const MONTH_DAYS: number[][] = [
    [31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30], // 2068
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31], // 2069
    [31, 31, 31, 32, 31, 31, 29, 30, 30, 29, 30, 30], // 2070
    [31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30], // 2071
    [31, 32, 31, 32, 31, 30, 30, 29, 30, 29, 30, 30], // 2072
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31], // 2073
    [31, 31, 31, 32, 31, 31, 30, 29, 30, 29, 30, 30], // 2074
    [31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30], // 2075
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 30], // 2076
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 30, 29, 31], // 2077
    [31, 31, 31, 32, 31, 31, 30, 29, 30, 29, 30, 30], // 2078
    [31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30], // 2079
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 30], // 2080
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 30, 29, 31], // 2081
    [31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30], // 2082
    [31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30], // 2083
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31], // 2084
    [30, 32, 31, 32, 31, 30, 30, 30, 29, 30, 29, 31], // 2085
    [31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30], // 2086
    [31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30], // 2087
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31], // 2088
    [30, 32, 31, 32, 31, 30, 30, 30, 29, 30, 29, 31], // 2089
    [31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30], // 2090
    [31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30], // 2091
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31], // 2092
    [31, 31, 31, 32, 31, 31, 29, 30, 30, 29, 29, 31], // 2093
    [31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30], // 2094
    [31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30], // 2095
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31], // 2096
    [31, 31, 31, 32, 31, 31, 29, 30, 30, 29, 30, 30], // 2097
    [31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30], // 2098
    [31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30], // 2099
    [31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31], // 2100
];

export const BS_MONTHS = [
    'Baisakh',
    'Jestha',
    'Asar',
    'Shrawan',
    'Bhadra',
    'Ashwin',
    'Kartik',
    'Mangsir',
    'Poush',
    'Magh',
    'Falgun',
    'Chaitra',
];

/** A BS month's name in the current language: "Mangsir", or "मङ्सिर" in Nepali. */
export function bsMonthName(month: number): string {
    return t(`bs.month.${month}` as TKey);
}

export interface BsDate {
    year: number;
    month: number; // 1 (Baisakh) to 12 (Chaitra)
    day: number;
}

export function bsDaysInMonth(year: number, month: number): number | null {
    if (year < BS_MIN_YEAR || year > BS_MAX_YEAR || month < 1 || month > 12) return null;
    return MONTH_DAYS[year - BS_MIN_YEAR][month - 1];
}

/** Converts an AD day written as YYYY-MM-DD to BS, or null outside the table. */
export function adToBs(adDay: string): BsDate | null {
    const [y, m, d] = adDay.split('-').map(Number);
    if (!y || !m || !d) return null;
    let offset = Math.round((Date.UTC(y, m - 1, d) - EPOCH) / DAY);
    if (offset < 0) return null;
    for (let year = BS_MIN_YEAR; year <= BS_MAX_YEAR; year++) {
        const months = MONTH_DAYS[year - BS_MIN_YEAR];
        for (let month = 0; month < 12; month++) {
            if (offset < months[month]) return { year, month: month + 1, day: offset + 1 };
            offset -= months[month];
        }
    }
    return null;
}

/** Converts a BS date to its AD day as YYYY-MM-DD, or null when it doesn't exist. */
export function bsToAd(bs: BsDate): string | null {
    const days = bsDaysInMonth(bs.year, bs.month);
    if (days === null || bs.day < 1 || bs.day > days) return null;
    let offset = bs.day - 1;
    for (let year = BS_MIN_YEAR; year < bs.year; year++) {
        offset += MONTH_DAYS[year - BS_MIN_YEAR].reduce((sum, n) => sum + n, 0);
    }
    for (let month = 1; month < bs.month; month++) {
        offset += MONTH_DAYS[bs.year - BS_MIN_YEAR][month - 1];
    }
    return new Date(EPOCH + offset * DAY).toISOString().slice(0, 10);
}

/** The first and last AD days (YYYY-MM-DD) of a BS month. */
export function bsMonthRange(year: number, month: number): { from: string; to: string } | null {
    const days = bsDaysInMonth(year, month);
    if (days === null) return null;
    const from = bsToAd({ year, month, day: 1 });
    const to = bsToAd({ year, month, day: days });
    return from && to ? { from, to } : null;
}

const pad = (n: number) => String(n).padStart(2, '0');

/** A BS date as 2083-08-25. */
export function bsIso(bs: BsDate): string {
    return `${bs.year}-${pad(bs.month)}-${pad(bs.day)}`;
}

/** A BS date as "25 Mangsir 2083" (in Nepali, "२५ मङ्सिर २०८३"). */
export function bsLong(bs: BsDate): string {
    return digits(`${bs.day} ${bsMonthName(bs.month)} ${bs.year}`);
}

/** The BS date of an AD day (YYYY-MM-DD) as "25 Mangsir 2083", or "" outside the table. */
export function bsLabel(adDay: string): string {
    const bs = adToBs(adDay);
    return bs ? bsLong(bs) : '';
}

const shopDay = new Intl.DateTimeFormat('en-CA', {
    timeZone: 'Asia/Kathmandu',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
});

/** The BS date, in Nepal time, of an instant such as an order's created_at. */
export function bsOfInstant(iso: string): string {
    return bsLabel(shopDay.format(new Date(iso)));
}

/** The long BS date of a server NepaliDay ("25 Mangsir 2083"), in the page's language. */
export function nepaliDayLong(day: { bs: string; bs_long: string }): string {
    const [year, month, date] = day.bs.split('-').map(Number);
    if (!year || !month || !date) return day.bs_long;
    return bsLong({ year, month, day: date });
}
