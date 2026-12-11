import { describe, expect, test } from 'vite-plus/test';

import { adToBs, bsIso, bsLabel, bsMonthRange, bsToAd } from './nepaliDate';

// Published reference dates: BS new years as announced in Nepal, and two
// festival days fixed in the calendar. The Go tests check the same dates.
const references: [string, string][] = [
    ['2068-01-01', '2011-04-14'],
    ['2070-01-01', '2013-04-14'],
    ['2073-01-01', '2016-04-13'],
    ['2075-01-01', '2018-04-14'],
    ['2077-01-01', '2020-04-13'],
    ['2078-01-01', '2021-04-14'],
    ['2079-01-01', '2022-04-14'],
    ['2080-01-01', '2023-04-14'],
    ['2081-01-01', '2024-04-13'],
    ['2082-01-01', '2025-04-14'],
    ['2083-01-01', '2026-04-14'],
    ['2085-01-01', '2028-04-14'],
    ['2080-07-26', '2023-11-12'],
    ['2081-06-26', '2024-10-12'],
];

describe('nepaliDate', () => {
    test.each(references)('BS %s is AD %s', (bs, ad) => {
        const converted = adToBs(ad);
        expect(converted && bsIso(converted)).toBe(bs);
        const [year, month, day] = bs.split('-').map(Number);
        expect(bsToAd({ year, month, day })).toBe(ad);
    });

    test('every day in the table round-trips', () => {
        let day = '2011-04-14';
        let last = '';
        for (;;) {
            const bs = adToBs(day);
            if (!bs) break;
            expect(bsToAd(bs)).toBe(day);
            last = bsIso(bs);
            day = new Date(Date.parse(day) + 86_400_000).toISOString().slice(0, 10);
        }
        expect(last).toBe('2100-12-31');
    });

    test('impossible and out-of-range dates', () => {
        expect(adToBs('2011-04-13')).toBeNull();
        expect(bsToAd({ year: 2083, month: 1, day: 32 })).toBeNull();
        expect(bsToAd({ year: 2101, month: 1, day: 1 })).toBeNull();
    });

    test('month ranges and labels', () => {
        expect(bsMonthRange(2083, 8)).toEqual({ from: '2026-11-17', to: '2026-12-15' });
        expect(bsLabel('2026-12-11')).toBe('25 Mangsir 2083');
    });
});
