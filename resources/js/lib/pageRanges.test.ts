import { describe, expect, test } from 'vite-plus/test';

import { parsePageRange } from './pageRanges';

// The same cases as support/pageranges/pageranges_test.go, so the order
// page's estimate and the server agree.
describe('parsePageRange', () => {
    const ok: [string, number, string, number][] = [
        ['', 10, '', 10],
        ['all', 10, '', 10],
        ['ALL ', 10, '', 10],
        ['1-5, 8', 10, '1-5, 8', 6],
        ['8,1-5', 10, '1-5, 8', 6],
        ['1-3,2-6', 10, '1-6', 6],
        ['1-3,4-5', 10, '1-5', 5],
        ['7-', 10, '7-10', 4],
        ['-3', 10, '1-3', 3],
        ['1–4', 10, '1-4', 4],
        ['1-10', 10, '', 10],
        ['3;5', 10, '3, 5', 2],
    ];
    test.each(ok)('%s of %i pages', (input, total, text, pages) => {
        expect(parsePageRange(input, total)).toEqual({ ok: true, selection: { text, pages } });
    });

    const bad: [string, number, string][] = [
        ['11', 10, 'This file has only 10 pages, so there’s no page 11.'],
        ['2', 1, 'This file has only 1 page.'],
        ['0', 10, 'Page numbers start at 1.'],
        ['5-2', 10, 'Write 5-2 with the lower page first, such as 2-5.'],
        ['a', 10, '"a" isn’t a page number. Use ranges such as 1-5, 8.'],
        ['1-2-3', 10, '"1-2-3" isn’t a page range. Write ranges such as 2-5.'],
        ['-', 10, '"-" isn’t a page range. Write ranges such as 2-5.'],
        [',', 10, 'Enter pages such as 1-5, 8, or leave it empty for all pages.'],
    ];
    test.each(bad)('%s of %i pages is refused', (input, total, error) => {
        expect(parsePageRange(input, total)).toEqual({ ok: false, error });
    });

    test('a file without pages', () => {
        expect(parsePageRange('', 0).ok).toBe(false);
    });
});
