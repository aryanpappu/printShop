// Mirrors support/pageranges on the server: reads the pages a customer wants
// printed from a file, such as "1-5, 8". The server checks the range again
// against the file's page count when the order is placed.

export const maxPageRangeLength = 200;
const maxParts = 50;

export interface PageSelection {
    /** The range written the same way every time ("1-5, 8"), or "" for every page. */
    text: string;
    /** How many pages print. */
    pages: number;
}

export type PageRangeResult = { ok: true; selection: PageSelection } | { ok: false; error: string };

interface Span {
    from: number;
    to: number;
}

class RangeError extends Error {}

const example = 'Enter pages such as 1-5, 8, or leave it empty for all pages.';

function number(raw: string, total: number): number {
    const text = raw.trim();
    if (text === '' || !/^[0-9]+$/.test(text) || text.length > 6) {
        throw new RangeError(`${JSON.stringify(text)} isn’t a page number. Use ranges such as 1-5, 8.`);
    }
    const page = Number.parseInt(text, 10);
    if (page < 1) throw new RangeError('Page numbers start at 1.');
    if (page > total) {
        if (total === 1) throw new RangeError('This file has only 1 page.');
        throw new RangeError(`This file has only ${total} pages, so there’s no page ${page}.`);
    }
    return page;
}

function parsePart(part: string, total: number): Span {
    if (part === '') throw new RangeError(example);

    const dash = part.indexOf('-');
    if (dash < 0) {
        const page = number(part, total);
        return { from: page, to: page };
    }
    const from = part.slice(0, dash);
    const to = part.slice(dash + 1);
    const notRange = `${JSON.stringify(part)} isn’t a page range. Write ranges such as 2-5.`;
    if (to.includes('-')) throw new RangeError(notRange);
    if (from.trim() === '' && to.trim() === '') throw new RangeError(notRange);

    const start = from.trim() === '' ? 1 : number(from, total);
    const end = to.trim() === '' ? total : number(to, total);
    if (start > end) throw new RangeError(`Write ${part} with the lower page first, such as ${end}-${start}.`);

    return { from: start, to: end };
}

function merge(spans: Span[]): Span[] {
    const sorted = [...spans].sort((a, b) => a.from - b.from || a.to - b.to);
    const merged: Span[] = [];
    for (const span of sorted) {
        const last = merged[merged.length - 1];
        if (last && span.from <= last.to + 1) {
            last.to = Math.max(last.to, span.to);
        } else {
            merged.push({ ...span });
        }
    }
    return merged;
}

/**
 * parsePageRange checks input against a file of `total` pages. Empty input or
 * "all" selects every page; "10-" runs to the last page and "-4" starts at
 * the first. Overlapping parts count each page once.
 */
export function parsePageRange(input: string, total: number): PageRangeResult {
    if (total < 1) return { ok: false, error: 'This file has no pages to print.' };

    let text = input.trim();
    if (text === '' || text.toLowerCase() === 'all') return { ok: true, selection: { text: '', pages: total } };
    if (new TextEncoder().encode(text).length > maxPageRangeLength) {
        return { ok: false, error: 'That page range is too long. Use ranges such as 1-5, 8.' };
    }

    // Phones type en and em dashes for "-".
    text = text.replace(/[–—‒−]/g, '-');
    const parts = text.split(/[,;]/).filter((part) => part !== '');
    if (parts.length === 0) return { ok: false, error: example };
    if (parts.length > maxParts) return { ok: false, error: `Use at most ${maxParts} parts in a page range.` };

    try {
        const merged = merge(parts.map((part) => parsePart(part.trim(), total)));
        const pages = merged.reduce((sum, span) => sum + span.to - span.from + 1, 0);
        if (pages === total) return { ok: true, selection: { text: '', pages: total } };

        const formatted = merged.map((s) => (s.from === s.to ? `${s.from}` : `${s.from}-${s.to}`)).join(', ');
        return { ok: true, selection: { text: formatted, pages } };
    } catch (error) {
        if (error instanceof RangeError) return { ok: false, error: error.message };
        throw error;
    }
}
