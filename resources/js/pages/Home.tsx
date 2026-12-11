import { Head, Link } from '@inertiajs/react';

import PublicLayout from '@/layouts/PublicLayout';
import type { Shop } from '@/types';

export default function Home({ shops }: { shops: Shop[] }) {
    return (
        <PublicLayout>
            <Head title="Print from your phone" />
            <section className="rounded-3xl bg-ink-800 px-6 py-10 text-white">
                <p className="text-sm font-medium tracking-wide text-saffron-400 uppercase">Skip the pen drive</p>
                <h1 className="mt-2 text-3xl leading-tight font-bold">
                    Send your files to the print shop from your phone.
                </h1>
                <p className="mt-3 text-ink-100">
                    Scan the QR code at the counter, upload your PDFs or photos, pick the paper and colour, and collect
                    your prints when they're ready. You pay at the counter.
                </p>
            </section>

            <h2 className="mt-8 mb-3 font-semibold text-stone-700">Shops on Chhapo</h2>
            {shops.length === 0 ? (
                <p className="text-sm text-stone-500">No shops yet.</p>
            ) : (
                <ul className="grid gap-3">
                    {shops.map((shop) => (
                        <li key={shop.id}>
                            <Link
                                href={`/s/${shop.slug}`}
                                className="flex items-center justify-between rounded-2xl border border-stone-200 bg-white px-5 py-4 hover:border-ink-600"
                            >
                                <span>
                                    <span className="block font-semibold">{shop.name}</span>
                                    {shop.address && <span className="text-sm text-stone-500">{shop.address}</span>}
                                </span>
                                <span className="text-sm font-medium text-ink-700">Order →</span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}

            <p className="mt-10 text-center text-sm text-stone-500">
                Run a shop?{' '}
                <Link href="/login" className="font-medium text-ink-700 underline">
                    Staff login
                </Link>
            </p>
        </PublicLayout>
    );
}
