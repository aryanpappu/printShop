import type { Binding, PaperSize, Prices, PrintSettings } from '@/types';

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
