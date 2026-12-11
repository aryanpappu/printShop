import { readdirSync, readFileSync } from 'node:fs';
import { join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

import { describe, expect, test } from 'vite-plus/test';

import { en } from './en';
import { digits, formatNumber, latinDigits, setLocale, setNepaliDigits, t, translate } from './index';
import { ne } from './ne';

const root = fileURLToPath(new URL('..', import.meta.url));

/** Every .ts and .tsx file under resources/js, except the dictionaries and tests. */
function sources(dir = root): string[] {
    return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
        const path = join(dir, entry.name);
        if (entry.isDirectory()) return sources(path);
        if (!/\.tsx?$/.test(entry.name) || /\.test\.tsx?$/.test(entry.name)) return [];
        if (/^i18n\/(en|ne)\.ts$/.test(relative(root, path))) return [];
        return [path];
    });
}

const keys = new Set(Object.keys(en));
const code = sources().map((path) => ({ path: relative(root, path), text: readFileSync(path, 'utf8') }));

/** A key as code may name it: the key itself or the base of a plural pair. */
function known(key: string): boolean {
    return keys.has(key) || (keys.has(`${key}_one`) && keys.has(`${key}_other`));
}

const placeholders = (text: string) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

describe('dictionaries', () => {
    test('English and Nepali have exactly the same keys', () => {
        expect(Object.keys(ne).sort()).toEqual(Object.keys(en).sort());
    });

    test('no message is empty and both languages fill in the same {placeholders}', () => {
        for (const key of keys) {
            const english = en[key as keyof typeof en];
            const nepali = ne[key as keyof typeof ne];
            expect(english.trim(), key).not.toBe('');
            expect(nepali.trim(), key).not.toBe('');
            expect(placeholders(nepali), key).toEqual(placeholders(english));
        }
    });

    test('plural pairs are complete', () => {
        for (const key of keys) {
            const base = key.replace(/_(one|other)$/, '');
            if (base !== key) expect(known(base), key).toBe(true);
        }
    });
});

describe('keys used in the code', () => {
    test('every t(...) and translate(...) key exists', () => {
        const missing: string[] = [];
        for (const file of code.filter((f) => f.path !== 'i18n/index.ts')) {
            for (const match of file.text.matchAll(/\b(?:t|translate)\((?:[\w.]+,\s*)?'([^']+)'/g)) {
                if (!known(match[1])) missing.push(`${file.path}: ${match[1]}`);
            }
        }
        expect(missing).toEqual([]);
    });

    test('every key built from a template has keys with that prefix', () => {
        const missing: string[] = [];
        for (const file of code) {
            for (const match of file.text.matchAll(/\bt\(`([\w.]+)\$\{/g)) {
                if (![...keys].some((key) => key.startsWith(match[1]))) missing.push(`${file.path}: ${match[1]}`);
            }
        }
        expect(missing).toEqual([]);
    });

    test('every key in the dictionaries is used somewhere', () => {
        const all = code.map((file) => file.text).join('\n');
        const prefixes = [...all.matchAll(/`([\w.]+\.)\$\{/g)].map((m) => m[1]);
        const unused = [...keys].filter((key) => {
            const base = key.replace(/_(one|other)$/, '');
            if (all.includes(`'${key}'`) || all.includes(`'${base}'`)) return false;
            return !prefixes.some((prefix) => key.startsWith(prefix));
        });
        expect(unused).toEqual([]);
    });
});

describe('t', () => {
    test('fills in variables and picks the plural', () => {
        setLocale('en');
        expect(t('order.page_count', { count: 1 })).toBe('1 page');
        expect(t('order.page_count', { count: 3 })).toBe('3 pages');
        expect(t('status_page.title', { code: 'K7Q' })).toBe('Order K7Q');
    });

    test('speaks Nepali, with Nepali digits only when they are on', () => {
        setLocale('ne');
        setNepaliDigits(true);
        expect(t('order.page_count', { count: 12 })).toBe('१२ पाना');
        expect(digits('Rs 1,250')).toBe('Rs १,२५०');
        expect(formatNumber(125000)).toBe('१,२५,०००');
        setNepaliDigits(false);
        expect(t('order.page_count', { count: 12 })).toBe('12 पाना');
        expect(formatNumber(125000)).toBe('1,25,000');
        setNepaliDigits(true);
        setLocale('en');
        expect(digits('12')).toBe('12');
    });

    test('translate keeps 0-9 for messages sent to customers', () => {
        setLocale('ne');
        expect(translate('ne', 'order.page_count', { count: 12 })).toBe('12 पाना');
        setLocale('en');
    });

    test('reads Nepali digits typed into a field', () => {
        expect(latinDigits('१२.५०')).toBe('12.50');
    });
});

describe('message text', () => {
    test('has no HTML entities, since React shows them as typed', () => {
        for (const [key, value] of Object.entries({ ...en, ...ne })) {
            expect(value, key).not.toMatch(/&(amp|lt|gt|quot|apos|#\d+);/);
        }
    });
});
