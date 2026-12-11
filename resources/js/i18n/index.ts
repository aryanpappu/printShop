// A small typed translation layer: English (en.ts) and Nepali (ne.ts), with
// t('key', { vars }) to look a message up and useT() for components.
//
// The language comes from the server's shared `locale` prop (see
// support/i18n): the lang cookie, or Nepali on customer pages and English on
// staff pages when there is none. Components call useT(), which keeps the
// module's current language in step with the page, so plain functions such
// as npr() and t() outside components use the same language.
//
// Nepali numbers (०१२३…) are a separate, remembered choice in the language
// menu; they only apply in Nepali.
import { usePage } from '@inertiajs/react';
import { useSyncExternalStore } from 'react';

import { en } from './en';
import type { MessageKey } from './en';
import { ne } from './ne';

export type { MessageKey } from './en';
export type Locale = 'en' | 'ne';

/** A key, or the base of a plural pair (key_one / key_other). */
type PluralBase<K> = K extends `${infer Base}_other` ? Base : never;
export type TKey = MessageKey | PluralBase<MessageKey>;
export type Vars = Record<string, string | number>;

export const LOCALES: Locale[] = ['en', 'ne'];
export const LOCALE_COOKIE = 'lang';
const DIGITS_KEY = 'chhapo.nepaliDigits';

const dictionaries: Record<Locale, Record<MessageKey, string>> = { en, ne };

// The server sets <html lang> to the page's language, so the first render
// already speaks it; useT() keeps it in step after that.
const initial = globalThis.document?.documentElement.lang;
let current: Locale = isLocale(initial) ? initial : 'en';
let nepaliDigits = readDigits();
const listeners = new Set<() => void>();

function readDigits(): boolean {
    try {
        // Nepali numbers are on unless the visitor switched them off.
        return globalThis.localStorage?.getItem(DIGITS_KEY) !== '0';
    } catch {
        return true;
    }
}

export function isLocale(value: unknown): value is Locale {
    return value === 'en' || value === 'ne';
}

/** The language the app speaks now. */
export function getLocale(): Locale {
    return current;
}

/** Sets the module's language (useT() does this from the page's props). */
export function setLocale(locale: Locale) {
    current = locale;
}

/** Whether numbers show in Nepali digits now (Nepali and the setting on). */
export function usesNepaliDigits(): boolean {
    return current === 'ne' && nepaliDigits;
}

/** The remembered "Nepali numbers" setting, whatever the language. */
export function nepaliDigitsSetting(): boolean {
    return nepaliDigits;
}

export function setNepaliDigits(on: boolean) {
    nepaliDigits = on;
    try {
        globalThis.localStorage?.setItem(DIGITS_KEY, on ? '1' : '0');
    } catch {
        // Private browsing: the choice lasts until the page closes.
    }
    listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void) {
    listeners.add(listener);
    return () => listeners.delete(listener);
}

const DEVANAGARI_DIGITS = '०१२३४५६७८९';

/** Turns 0-9 into Nepali digits when Nepali numbers are on. */
export function digits(text: string): string {
    if (!usesNepaliDigits()) return text;
    return text.replace(/[0-9]/g, (d) => DEVANAGARI_DIGITS[Number(d)]);
}

/** Turns Nepali digits back into 0-9 (for numbers typed in Nepali). */
export function latinDigits(text: string): string {
    return text.replace(/[०-९]/g, (d) => String(DEVANAGARI_DIGITS.indexOf(d)));
}

const grouped = new Intl.NumberFormat('en-IN', { maximumFractionDigits: 2 });

/** A number with Indian grouping (1,25,000), in Nepali digits when on. */
export function formatNumber(value: number): string {
    return digits(grouped.format(value));
}

/** The message for key in the current language, with {vars} filled in. */
export function t(key: TKey, vars?: Vars): string {
    return lookup(current, key, vars, digits);
}

/**
 * The message for key in another language, such as the customer's own for
 * a WhatsApp message staff send. Numbers stay in 0-9.
 */
export function translate(locale: Locale, key: TKey, vars?: Vars): string {
    return lookup(locale, key, vars, (text) => text);
}

function lookup(locale: Locale, key: TKey, vars: Vars | undefined, number: (text: string) => string): string {
    const dictionary = dictionaries[locale];
    let name = key as string;
    if (vars && typeof vars.count === 'number') {
        const plural = `${key}_${vars.count === 1 ? 'one' : 'other'}`;
        if (plural in dictionary) name = plural;
    }
    const text = dictionary[name as MessageKey] ?? en[name as MessageKey] ?? name;
    if (!vars) return text;

    return text.replace(/\{(\w+)\}/g, (match, variable: string) => {
        const value = vars[variable];
        if (value === undefined) return match;
        return typeof value === 'number' ? number(String(value)) : value;
    });
}

/**
 * The translation hook. It follows the page's `locale` prop and re-renders
 * when the "Nepali numbers" setting changes.
 */
export function useT() {
    const page = usePage<{ locale?: unknown }>();
    const locale: Locale = isLocale(page.props.locale) ? page.props.locale : 'en';
    // Keep the module's language in step with the page before children
    // render, so helpers such as npr() agree with the components.
    current = locale;
    const nepaliNumbers = useSyncExternalStore(subscribe, nepaliDigitsSetting, nepaliDigitsSetting);

    return { t, locale, nepaliNumbers, digits, formatNumber };
}

/**
 * Switches the language: remembers it in the lang cookie (the server reads
 * it) and reloads the page's props in that language.
 */
export function chooseLocale(locale: Locale, reload: () => void) {
    const secure = globalThis.location?.protocol === 'https:' ? '; secure' : '';
    document.cookie = `${LOCALE_COOKIE}=${locale}; path=/; max-age=${400 * 24 * 60 * 60}; samesite=lax${secure}`;
    current = locale;
    document.documentElement.lang = locale;
    reload();
}
