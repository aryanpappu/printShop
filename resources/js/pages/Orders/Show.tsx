import { Head, Link, usePoll } from '@inertiajs/react';

import StatusPill from '@/components/StatusPill';
import PublicLayout from '@/layouts/PublicLayout';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels } from '@/lib/format';
import type { Order, OrderStatus } from '@/types';

const steps: OrderStatus[] = ['PENDING', 'PRINTING', 'READY', 'COLLECTED'];
const messages: Record<OrderStatus, string> = {
    PENDING: 'The shop has your order and will start printing soon.',
    PRINTING: 'Your files are being printed now.',
    READY: 'Your prints are ready. Show this code at the counter and pay there.',
    COLLECTED: 'Collected. Thanks for printing with us!',
    CANCELLED: 'This order was cancelled. Please ask at the counter if that is unexpected.',
};

export default function Show({ order }: { order: Order }) {
    const open = order.status !== 'COLLECTED' && order.status !== 'CANCELLED';
    usePoll(5000, { only: ['order'] }, { autoStart: open });

    const documents = (order.items ?? []).filter((i) => i.kind === 'document');
    const photos = (order.items ?? []).filter((i) => i.kind === 'collage_photo');
    const current = steps.indexOf(order.status);

    return (
        <PublicLayout title={order.shop?.name}>
            <Head title={`Order ${order.code}`} />
            <section className="rounded-3xl bg-white p-6 text-center shadow-sm ring-1 ring-stone-200">
                <p className="text-sm text-stone-500">Your order code</p>
                <p className="mt-1 font-mono text-5xl font-bold tracking-widest text-ink-800">{order.code}</p>
                <div className="mt-3 flex justify-center">
                    <StatusPill status={order.status} />
                </div>
                <p className="mt-3 text-stone-700">{messages[order.status]}</p>
                {order.status !== 'CANCELLED' && (
                    <ol className="mt-5 grid grid-cols-4 gap-1 text-[11px] text-stone-500">
                        {steps.map((step, i) => (
                            <li key={step} className="grid gap-1">
                                <span
                                    className={`h-1.5 rounded-full ${i <= current ? 'bg-ink-600' : 'bg-stone-200'}`}
                                />
                                {step === 'PENDING'
                                    ? 'Received'
                                    : step === 'READY'
                                      ? 'Ready'
                                      : step.charAt(0) + step.slice(1).toLowerCase()}
                            </li>
                        ))}
                    </ol>
                )}
            </section>

            <section className="mt-6 rounded-2xl border border-stone-200 bg-white p-5">
                <h2 className="font-semibold">What you sent</h2>
                <p className="text-sm text-stone-500">{paperLabels[order.paper_size]} paper</p>
                <ul className="mt-3 divide-y divide-stone-100">
                    {documents.map((item) => (
                        <li key={item.id} className="flex items-start justify-between gap-3 py-2 text-sm">
                            <span className="min-w-0">
                                <span className="block truncate font-medium">{item.upload?.original_name}</span>
                                <span className="text-stone-500">
                                    {item.page_count} pages × {item.copies} · {colorLabels[item.color_mode]} ·{' '}
                                    {sidesLabels[item.sides]}
                                    {item.binding !== 'NONE' && ` · ${bindingLabels[item.binding]}`}
                                </span>
                            </span>
                            <span className="font-medium">{npr(item.subtotal_paisa)}</span>
                        </li>
                    ))}
                    {photos.length > 0 && (
                        <li className="flex justify-between gap-3 py-2 text-sm">
                            <span>
                                <span className="block font-medium">Photo sheet</span>
                                <span className="text-stone-500">
                                    {photos.length} photos on {order.collage_sheets} colour sheet
                                    {order.collage_sheets === 1 ? '' : 's'}
                                </span>
                            </span>
                            <span className="font-medium">{npr(order.collage_paisa)}</span>
                        </li>
                    )}
                </ul>
                <div className="mt-3 flex items-center justify-between border-t border-stone-200 pt-3">
                    <span className="font-semibold">Total</span>
                    <span className="text-lg font-bold text-ink-800">{npr(order.total_paisa)}</span>
                </div>
                <p className="mt-1 text-right text-xs text-stone-500">
                    {order.payment_status === 'PAID' ? 'Paid at the counter' : 'Pay at the counter when you collect'}
                </p>
            </section>

            <p className="mt-6 text-center text-sm text-stone-500">
                Keep this page open or bookmark it to follow your order.{' '}
                {order.shop && (
                    <Link href={`/s/${order.shop.slug}`} className="font-medium text-ink-700 underline">
                        Send more files
                    </Link>
                )}
            </p>
        </PublicLayout>
    );
}
