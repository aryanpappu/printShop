export default function Logo({ className = '' }: { className?: string }) {
    return (
        <span className={`inline-flex items-center gap-2 font-bold tracking-tight ${className}`}>
            <svg viewBox="0 0 32 32" className="size-7" aria-hidden="true">
                <rect x="4" y="11" width="24" height="12" rx="3" className="fill-ink-700" />
                <rect
                    x="9"
                    y="4"
                    width="14"
                    height="9"
                    rx="1.5"
                    className="fill-white stroke-ink-700"
                    strokeWidth="2"
                />
                <rect
                    x="9"
                    y="19"
                    width="14"
                    height="9"
                    rx="1.5"
                    className="fill-saffron-400 stroke-ink-700"
                    strokeWidth="2"
                />
                <circle cx="24" cy="15.5" r="1.3" className="fill-saffron-400" />
            </svg>
            <span>Chhapo</span>
        </span>
    );
}
