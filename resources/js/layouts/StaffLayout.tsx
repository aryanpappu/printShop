import { Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Logo from '@/components/Logo';

interface SharedProps {
    auth: { name: string; role: string } | null;
    [key: string]: unknown;
}

export default function StaffLayout({ children, shopName }: { children: ReactNode; shopName: string }) {
    const { props, flash, url } = usePage<SharedProps>();
    const toast = flash?.toast;

    const tab = (href: string, label: string) => (
        <Link
            href={href}
            className={`rounded-lg px-3 py-1.5 text-sm font-medium ${
                url === href || url.startsWith(href + '?')
                    ? 'bg-ink-700 text-white'
                    : 'text-stone-600 hover:bg-stone-100'
            }`}
        >
            {label}
        </Link>
    );

    return (
        <div className="min-h-screen bg-paper text-stone-900">
            <header className="no-print border-b border-stone-200 bg-white">
                <div className="mx-auto flex max-w-7xl flex-wrap items-center gap-3 px-4 py-3">
                    <Logo className="text-ink-800" />
                    <span className="text-sm text-stone-500">{shopName}</span>
                    <nav className="ml-auto flex items-center gap-1">
                        {tab('/staff', 'Print queue')}
                        {props.auth?.role === 'owner' && tab('/staff/settings', 'Prices & QR')}
                        <button
                            type="button"
                            onClick={() => router.post('/staff/logout')}
                            className="rounded-lg px-3 py-1.5 text-sm text-stone-500 hover:bg-stone-100"
                        >
                            Log out
                        </button>
                    </nav>
                </div>
            </header>
            {typeof toast === 'string' && (
                <div role="status" className="mx-auto mt-3 max-w-7xl px-4">
                    <div className="rounded-lg bg-emerald-50 px-4 py-2 text-sm text-emerald-800">{toast}</div>
                </div>
            )}
            <main className="mx-auto max-w-7xl px-4 py-6">{children}</main>
        </div>
    );
}
