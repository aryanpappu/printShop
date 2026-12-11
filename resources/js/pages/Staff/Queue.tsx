import { Head, router, usePage, usePoll } from '@inertiajs/react';

import StatusPill from '@/components/StatusPill';
import StaffLayout from '@/layouts/StaffLayout';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels, timeAgo } from '@/lib/format';
import type { Order, OrderStatus, PaymentStatus, Shop } from '@/types';

interface Props {
    shop: Shop;
    open: Order[];
    finished: Order[];
    is_owner: boolean;
}

const columns: { status: OrderStatus; title: string }[] = [
    { status: 'PENDING', title: 'New' },
    { status: 'PRINTING', title: 'Printing' },
    { status: 'READY', title: 'Ready to collect' },
];

const nextStep: Partial<Record<OrderStatus, { status: OrderStatus; label: string }>> = {
    PENDING: { status: 'PRINTING', label: 'Start printing' },
    PRINTING: { status: 'READY', label: 'Mark ready' },
    READY: { status: 'COLLECTED', label: 'Collected' },
};

function update(order: Order, data: { status?: OrderStatus; payment_status?: PaymentStatus }) {
    router.patch(`/staff/orders/${order.id}`, data, { preserveScroll: true, preserveState: true });
}

export default function Queue({ shop, open, finished }: Props) {
    usePoll(5000, { only: ['open', 'finished'] });
    const { errors } = usePage().props as { errors?: Record<string, string> };

    return (
        <StaffLayout shopName={shop.name}>
            <Head title="Print queue" />
            {shop.accepting_orders === false && (
                <p className="mb-4 rounded-lg bg-saffron-100 px-4 py-2 text-sm">
                    Online orders are switched off. Customers see a notice when they scan your QR code.
                </p>
            )}
            {errors?.status && (
                <p className="mb-4 rounded-lg bg-red-50 px-4 py-2 text-sm text-red-700">{errors.status}</p>
            )}

            <div className="grid gap-4 lg:grid-cols-3">
                {columns.map((column) => {
                    const orders = open.filter((o) => o.status === column.status);
                    return (
                        <section key={column.status} className="rounded-2xl bg-stone-100 p-3">
                            <h2 className="mb-3 flex items-center justify-between px-1 font-semibold">
                                {column.title}
                                <span className="rounded-full bg-white px-2 text-sm text-stone-600">
                                    {orders.length}
                                </span>
                            </h2>
                            <div className="grid gap-3">
                                {orders.length === 0 && (
                                    <p className="px-1 py-6 text-center text-sm text-stone-400">Nothing here</p>
                                )}
                                {orders.map((order) => (
                                    <OrderCard key={order.id} order={order} />
                                ))}
                            </div>
                        </section>
                    );
                })}
            </div>

            <section className="mt-8">
                <h2 className="mb-2 font-semibold text-stone-700">Finished in the last 24 hours</h2>
                {finished.length === 0 ? (
                    <p className="text-sm text-stone-400">None yet.</p>
                ) : (
                    <ul className="divide-y divide-stone-200 rounded-2xl border border-stone-200 bg-white">
                        {finished.map((order) => (
                            <li key={order.id} className="flex flex-wrap items-center gap-3 px-4 py-2 text-sm">
                                <span className="font-mono font-semibold">{order.code}</span>
                                <span>{order.customer_name}</span>
                                <StatusPill status={order.status} />
                                <span className="ml-auto text-stone-500">{npr(order.total_paisa)}</span>
                                <span className={order.payment_status === 'PAID' ? 'text-emerald-700' : 'text-red-600'}>
                                    {order.payment_status === 'PAID' ? 'Paid' : 'Unpaid'}
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </StaffLayout>
    );
}

function OrderCard({ order }: { order: Order }) {
    const next = nextStep[order.status];
    const documents = (order.items ?? []).filter((i) => i.kind === 'document');
    const photos = (order.items ?? []).filter((i) => i.kind === 'collage_photo');
    const paid = order.payment_status === 'PAID';

    return (
        <article className="rounded-xl bg-white p-4 shadow-sm ring-1 ring-stone-200">
            <header className="flex items-start justify-between gap-2">
                <div>
                    <p className="font-mono text-xl font-bold tracking-wider text-ink-800">{order.code}</p>
                    <p className="text-sm font-medium">{order.customer_name}</p>
                    {order.customer_phone && (
                        <a href={`tel:${order.customer_phone}`} className="text-xs text-ink-700">
                            {order.customer_phone}
                        </a>
                    )}
                </div>
                <div className="text-right">
                    <p className="text-xs text-stone-500">{timeAgo(order.created_at)}</p>
                    <p className="mt-1 rounded bg-ink-50 px-2 text-xs font-semibold text-ink-800">
                        {paperLabels[order.paper_size]}
                    </p>
                </div>
            </header>

            <ul className="mt-3 grid gap-2 text-sm">
                {documents.map((item) => (
                    <li key={item.id} className="rounded-lg bg-stone-50 px-3 py-2">
                        <a
                            href={`/staff/orders/${order.id}/files/${item.id}`}
                            className="block truncate font-medium text-ink-700 underline"
                            title="Download file"
                        >
                            {item.upload?.original_name ?? 'File'}
                        </a>
                        <span className="text-xs text-stone-600">
                            {item.page_count}p × {item.copies} · {colorLabels[item.color_mode]} ·{' '}
                            {sidesLabels[item.sides]}
                            {item.binding !== 'NONE' && ` · ${bindingLabels[item.binding]}`}
                        </span>
                    </li>
                ))}
                {photos.length > 0 && (
                    <li className="rounded-lg bg-saffron-100/60 px-3 py-2">
                        <p className="font-medium">
                            Photo sheet: {photos.length} photos on {order.collage_sheets} sheet
                            {order.collage_sheets === 1 ? '' : 's'}
                        </p>
                        <div className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-xs">
                            {photos.map((item, i) => (
                                <a
                                    key={item.id}
                                    href={`/staff/orders/${order.id}/files/${item.id}`}
                                    className="text-ink-700 underline"
                                >
                                    Photo {i + 1}
                                </a>
                            ))}
                        </div>
                    </li>
                )}
            </ul>

            {order.note && <p className="mt-2 rounded-lg bg-saffron-100 px-3 py-2 text-xs">Note: {order.note}</p>}

            <div className="mt-3 flex items-center justify-between">
                <span className="text-lg font-bold">{npr(order.total_paisa)}</span>
                <button
                    type="button"
                    onClick={() => update(order, { payment_status: paid ? 'UNPAID' : 'PAID' })}
                    className={`rounded-full px-3 py-1 text-xs font-semibold ${
                        paid ? 'bg-emerald-100 text-emerald-800' : 'bg-red-50 text-red-700'
                    }`}
                >
                    {paid ? 'Paid ✓' : 'Mark paid'}
                </button>
            </div>

            <div className="mt-3 flex gap-2">
                {next && (
                    <button
                        type="button"
                        onClick={() => update(order, { status: next.status })}
                        className="flex-1 rounded-lg bg-ink-700 px-3 py-2 text-sm font-semibold text-white hover:bg-ink-800"
                    >
                        {next.label}
                    </button>
                )}
                <button
                    type="button"
                    onClick={() => {
                        if (confirm(`Cancel order ${order.code}?`)) update(order, { status: 'CANCELLED' });
                    }}
                    className="rounded-lg px-3 py-2 text-sm text-stone-500 hover:bg-stone-100"
                >
                    Cancel
                </button>
            </div>
        </article>
    );
}
