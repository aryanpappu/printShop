import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Logo from '@/components/Logo';

export default function PublicLayout({ children, title }: { children: ReactNode; title?: ReactNode }) {
    return (
        <div className="min-h-screen bg-paper text-stone-900">
            <header className="border-b border-stone-200 bg-white/80 backdrop-blur">
                <div className="mx-auto flex max-w-2xl items-center justify-between px-4 py-3">
                    <Link href="/" className="text-ink-800">
                        <Logo />
                    </Link>
                    {title && <span className="truncate text-sm text-stone-500">{title}</span>}
                </div>
            </header>
            <main className="mx-auto max-w-2xl px-4 py-6">{children}</main>
        </div>
    );
}
