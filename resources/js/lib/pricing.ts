import { t } from '@/i18n';
import type { Binding, ColorMode, DiscountKind, Discounts, PaperSize, Prices, PrintSettings, Sides } from '@/types';

// Mirrors support/pricing on the server. The server always recalculates the
// total when the order is placed; this is only the live estimate.
export function pagePrice(prices: Prices, size: PaperSize, settings: Pick<PrintSettings, 'color_mode' | 'sides'>) {
    return (
        prices.pages.find(
            (p) => p.paper_size === size && p.color_mode === settings.color_mode && p.sides === settings.sides,
        )?.price_per_page ?? 0
    );
}

export function bindingPrice(prices: Prices, binding: Binding) {
    if (binding === 'NONE') return 0;
    return prices.bindings.find((b) => b.binding === binding)?.price ?? 0;
}

export function itemCost(prices: Prices, size: PaperSize, pages: number, settings: PrintSettings) {
    return (
        pages * settings.copies * pagePrice(prices, size, settings) +
        bindingPrice(prices, settings.binding) * settings.copies
    );
}

export function collageSheets(photos: number, perSheet: number) {
    return photos <= 0 ? 0 : Math.ceil(photos / perSheet);
}

export function collageCost(prices: Prices, size: PaperSize, photos: number, perSheet: number) {
    const sheets = collageSheets(photos, perSheet);
    return sheets * (pagePrice(prices, size, { color_mode: 'COLOR', sides: 'SINGLE' }) + prices.collage_sheet_fee);
}

// What the shop offers follows from its price list: an option with no price
// isn't offered, and the server refuses it (pricing.ErrNoRate).
const allSizes: PaperSize[] = ['A4', 'A3', 'LEGAL'];
const allColors: ColorMode[] = ['BW', 'COLOR'];
const allSides: Sides[] = ['SINGLE', 'DOUBLE'];
const allBindings: Binding[] = ['NONE', 'STAPLE', 'SPIRAL', 'HARD'];

export function offeredSizes(prices: Prices): PaperSize[] {
    return allSizes.filter((size) => prices.pages.some((p) => p.paper_size === size));
}

export function offeredColors(prices: Prices, size: PaperSize): ColorMode[] {
    return allColors.filter((color) => prices.pages.some((p) => p.paper_size === size && p.color_mode === color));
}

export function offeredSides(prices: Prices, size: PaperSize, color: ColorMode): Sides[] {
    return allSides.filter((sides) =>
        prices.pages.some((p) => p.paper_size === size && p.color_mode === color && p.sides === sides),
    );
}

export function offeredBindings(prices: Prices): Binding[] {
    return allBindings.filter((b) => b === 'NONE' || prices.bindings.some((p) => p.binding === b));
}

export function offersCollage(prices: Prices, size: PaperSize) {
    return offeredSides(prices, size, 'COLOR').includes('SINGLE');
}

// The cheapest page price for a paper size, for the "from Rs X/page" hint.
export function cheapestPage(prices: Prices, size: PaperSize) {
    const rates = prices.pages.filter((p) => p.paper_size === size).map((p) => p.price_per_page);
    return rates.length === 0 ? 0 : Math.min(...rates);
}

// fitSettings moves settings onto options the shop offers on this paper
// size, keeping each choice that is still available.
export function fitSettings(prices: Prices, size: PaperSize, settings: PrintSettings): PrintSettings {
    const colors = offeredColors(prices, size);
    const color_mode = colors.includes(settings.color_mode) ? settings.color_mode : (colors[0] ?? settings.color_mode);
    const sides = offeredSides(prices, size, color_mode);
    const bindings = offeredBindings(prices);

    return {
        ...settings,
        color_mode,
        sides: sides.includes(settings.sides) ? settings.sides : (sides[0] ?? settings.sides),
        binding: bindings.includes(settings.binding) ? settings.binding : 'NONE',
    };
}

// Discounts mirror support/pricing/discounts.go: a percentage off the
// per-page printing of documents (never binding, photo sheets or services).
// Bulk tiers go by pages × copies across the order; the student rate needs
// the customer to say they're a student. They never add up: the larger
// percentage wins, and a tie goes to the bulk tier.
export interface DiscountLine {
    pages: number;
    settings: Pick<PrintSettings, 'copies' | 'color_mode' | 'sides'>;
}

export interface OrderDiscount {
    kind: DiscountKind;
    percent: number;
    paisa: number;
}

export function bulkPercent(discounts: Discounts | undefined, pages: number) {
    let percent = 0;
    for (const tier of discounts?.tiers ?? []) {
        if (pages >= tier.min_pages && tier.percent > percent) percent = tier.percent;
    }
    return percent;
}

/** The discount on an order's documents, or null for none. */
export function orderDiscount(
    prices: Prices,
    size: PaperSize,
    lines: DiscountLine[],
    student: boolean,
): OrderDiscount | null {
    let pages = 0;
    let printing = 0;
    for (const line of lines) {
        pages += line.pages * line.settings.copies;
        printing += line.pages * line.settings.copies * pagePrice(prices, size, line.settings);
    }

    let best: OrderDiscount | null = null;
    const bulk = bulkPercent(prices.discounts, pages);
    if (bulk > 0) best = { kind: 'bulk', percent: bulk, paisa: 0 };
    const studentPercent = prices.discounts?.student_percent ?? 0;
    if (student && studentPercent > (best?.percent ?? 0)) best = { kind: 'student', percent: studentPercent, paisa: 0 };
    if (best === null || printing <= 0) return null;

    best.paisa = Math.floor((printing * Math.min(best.percent, 90)) / 100);
    return best.paisa > 0 ? best : null;
}

export function discountLabel(kind: DiscountKind, percent: number) {
    return t(kind === 'student' ? 'discount.student' : 'discount.bulk', { percent });
}

// Passport-size photos mirror support/pricing/pp_photos.go: shops price
// them per set of 8, so a sheet of 16 is two sets.
export const photosPerPPSet = 8;

export function ppPhotoCost(setPrice: number, perSheet: number, sheets: number) {
    if (setPrice < 0 || perSheet < photosPerPPSet || perSheet % photosPerPPSet !== 0 || sheets < 1) return 0;
    return (perSheet / photosPerPPSet) * sheets * setPrice;
}
