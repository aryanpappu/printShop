import { Head, useForm } from '@inertiajs/react';
import { QRCodeSVG } from 'qrcode.react';
import type { FormEvent } from 'react';

import StaffLayout from '@/layouts/StaffLayout';
import { bindingLabels, colorLabels, paperLabels, sidesLabels } from '@/lib/format';
import type { BindingPrice, ColorMode, PagePrice, PaperSize, Prices, Shop, Sides } from '@/types';

interface Props {
    shop: Shop;
    prices: Prices;
}

const sizes: PaperSize[] = ['A4', 'A3', 'LEGAL'];
const combos: { color_mode: ColorMode; sides: Sides }[] = [
    { color_mode: 'BW', sides: 'SINGLE' },
    { color_mode: 'BW', sides: 'DOUBLE' },
    { color_mode: 'COLOR', sides: 'SINGLE' },
    { color_mode: 'COLOR', sides: 'DOUBLE' },
];
const bindings: BindingPrice['binding'][] = ['STAPLE', 'SPIRAL', 'HARD'];

// Prices are stored in paisa and edited in rupees.
const toRupees = (paisa: number) => String(paisa / 100);
const toPaisa = (rupees: string) => Math.max(0, Math.round((Number(rupees) || 0) * 100));

export default function Settings({ shop, prices }: Props) {
    const pageGrid: Record<string, string> = {};
    for (const size of sizes) {
        for (const combo of combos) {
            const found = prices.pages.find(
                (p) => p.paper_size === size && p.color_mode === combo.color_mode && p.sides === combo.sides,
            );
            pageGrid[`${size}.${combo.color_mode}.${combo.sides}`] = found ? toRupees(found.price_per_page) : '';
        }
    }
    const bindingGrid: Record<string, string> = {};
    for (const b of bindings) {
        const found = prices.bindings.find((p) => p.binding === b);
        bindingGrid[b] = found ? toRupees(found.price) : '';
    }

    const form = useForm({
        name: shop.name,
        address: shop.address,
        phone: shop.phone,
        accepting_orders: shop.accepting_orders !== false,
        collage_sheet_fee: toRupees(prices.collage_sheet_fee),
        pageGrid,
        bindingGrid,
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.transform((data) => ({
            name: data.name,
            address: data.address,
            phone: data.phone,
            accepting_orders: data.accepting_orders,
            collage_sheet_fee: toPaisa(data.collage_sheet_fee),
            // A blank price means the shop doesn't offer that option.
            pages: Object.entries(data.pageGrid)
                .filter(([, value]) => value.trim() !== '')
                .map<PagePrice>(([key, value]) => {
                    const [paper_size, color_mode, sides] = key.split('.') as [PaperSize, ColorMode, Sides];
                    return { paper_size, color_mode, sides, price_per_page: toPaisa(value) };
                }),
            bindings: Object.entries(data.bindingGrid)
                .filter(([, value]) => value.trim() !== '')
                .map<BindingPrice>(([binding, value]) => ({
                    binding: binding as BindingPrice['binding'],
                    price: toPaisa(value),
                })),
        }));
        form.put('/staff/settings', { preserveScroll: true });
    };

    const orderUrl = `${window.location.origin}/s/${shop.slug}`;
    const errorList = Object.values(form.errors);

    return (
        <StaffLayout shopName={shop.name}>
            <Head title="Prices & QR code" />
            <div className="grid gap-6 lg:grid-cols-[1fr_340px]">
                <form onSubmit={submit} className="no-print grid gap-6">
                    {errorList.length > 0 && (
                        <ul className="rounded-lg bg-red-50 px-4 py-2 text-sm text-red-700">
                            {errorList.map((error) => (
                                <li key={error}>{error}</li>
                            ))}
                        </ul>
                    )}

                    <section className="grid gap-3 rounded-2xl border border-stone-200 bg-white p-5">
                        <h2 className="font-semibold">Shop details</h2>
                        <Input
                            label="Shop name"
                            value={form.data.name}
                            onChange={(v) => form.setData('name', v)}
                            required
                        />
                        <Input label="Address" value={form.data.address} onChange={(v) => form.setData('address', v)} />
                        <Input label="Phone" value={form.data.phone} onChange={(v) => form.setData('phone', v)} />
                        <label className="flex items-center gap-2 text-sm font-medium">
                            <input
                                type="checkbox"
                                checked={form.data.accepting_orders}
                                onChange={(e) => form.setData('accepting_orders', e.target.checked)}
                            />
                            Take online orders
                        </label>
                    </section>

                    <section className="rounded-2xl border border-stone-200 bg-white p-5">
                        <h2 className="font-semibold">Price per page (Rs)</h2>
                        <p className="text-sm text-stone-500">Leave a box empty if you don't offer that option.</p>
                        <div className="mt-3 overflow-x-auto">
                            <table className="w-full text-sm">
                                <thead>
                                    <tr className="text-left text-stone-500">
                                        <th className="py-2 pr-3 font-medium">Paper</th>
                                        {combos.map((c) => (
                                            <th key={`${c.color_mode}${c.sides}`} className="py-2 pr-3 font-medium">
                                                {colorLabels[c.color_mode]}
                                                <br />
                                                <span className="font-normal">{sidesLabels[c.sides]}</span>
                                            </th>
                                        ))}
                                    </tr>
                                </thead>
                                <tbody>
                                    {sizes.map((size) => (
                                        <tr key={size} className="border-t border-stone-100">
                                            <td className="py-2 pr-3 font-semibold">{paperLabels[size]}</td>
                                            {combos.map((c) => {
                                                const key = `${size}.${c.color_mode}.${c.sides}`;
                                                return (
                                                    <td key={key} className="py-2 pr-3">
                                                        <MoneyInput
                                                            label={`${paperLabels[size]} ${colorLabels[c.color_mode]} ${sidesLabels[c.sides]}`}
                                                            value={form.data.pageGrid[key]}
                                                            onChange={(v) =>
                                                                form.setData('pageGrid', {
                                                                    ...form.data.pageGrid,
                                                                    [key]: v,
                                                                })
                                                            }
                                                        />
                                                    </td>
                                                );
                                            })}
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </section>

                    <section className="grid gap-3 rounded-2xl border border-stone-200 bg-white p-5">
                        <h2 className="font-semibold">Binding (Rs per copy) and photo sheet</h2>
                        <div className="grid gap-3 sm:grid-cols-4">
                            {bindings.map((b) => (
                                <label key={b} className="grid gap-1 text-sm font-medium">
                                    {bindingLabels[b]}
                                    <MoneyInput
                                        label={bindingLabels[b]}
                                        value={form.data.bindingGrid[b]}
                                        onChange={(v) =>
                                            form.setData('bindingGrid', { ...form.data.bindingGrid, [b]: v })
                                        }
                                    />
                                </label>
                            ))}
                            <label className="grid gap-1 text-sm font-medium">
                                Photo sheet fee
                                <MoneyInput
                                    label="Photo sheet fee"
                                    value={form.data.collage_sheet_fee}
                                    onChange={(v) => form.setData('collage_sheet_fee', v)}
                                />
                            </label>
                        </div>
                        <p className="text-xs text-stone-500">
                            A photo sheet costs the colour single-sided page price plus this fee, per sheet.
                        </p>
                    </section>

                    <div>
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="rounded-lg bg-ink-700 px-5 py-2.5 font-semibold text-white disabled:opacity-60"
                        >
                            Save changes
                        </button>
                    </div>
                </form>

                <aside className="h-fit rounded-2xl border border-stone-200 bg-white p-6 text-center print:border-0">
                    <p className="text-sm font-semibold tracking-wide text-ink-700 uppercase">Scan to print</p>
                    <h2 className="mt-1 text-xl font-bold">{shop.name}</h2>
                    <div className="mx-auto mt-4 w-fit rounded-xl bg-white p-3 ring-2 ring-ink-700">
                        <QRCodeSVG value={orderUrl} size={220} fgColor="#12464a" marginSize={0} />
                    </div>
                    <p className="mt-3 text-sm text-stone-600">
                        Upload your files from your phone and pay at the counter.
                    </p>
                    <p className="mt-2 font-mono text-xs break-all text-stone-500">{orderUrl}</p>
                    <button
                        type="button"
                        onClick={() => window.print()}
                        className="no-print mt-4 rounded-lg border border-stone-300 px-4 py-2 text-sm font-medium hover:bg-stone-50"
                    >
                        Print this QR poster
                    </button>
                </aside>
            </div>
        </StaffLayout>
    );
}

function Input({
    label,
    value,
    onChange,
    required,
}: {
    label: string;
    value: string;
    onChange: (value: string) => void;
    required?: boolean;
}) {
    return (
        <label className="grid gap-1 text-sm font-medium">
            {label}
            <input
                value={value}
                onChange={(e) => onChange(e.target.value)}
                required={required}
                className="rounded-lg border border-stone-300 px-3 py-2 font-normal"
            />
        </label>
    );
}

function MoneyInput({ label, value, onChange }: { label: string; value: string; onChange: (value: string) => void }) {
    return (
        <input
            aria-label={label}
            type="number"
            min={0}
            step="0.5"
            inputMode="decimal"
            value={value}
            onChange={(e) => onChange(e.target.value)}
            className="w-24 rounded-lg border border-stone-300 px-2 py-1.5"
        />
    );
}
