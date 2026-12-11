import type { ReactNode } from 'react';

interface Props {
    selected: boolean;
    onSelect: () => void;
    title: ReactNode;
    hint?: ReactNode;
    badge?: ReactNode;
}

export default function Choice({ selected, onSelect, title, hint, badge }: Props) {
    return (
        <button
            type="button"
            onClick={onSelect}
            aria-pressed={selected}
            className={`relative flex flex-col items-start gap-0.5 rounded-xl border-2 px-4 py-3 text-left transition ${
                selected ? 'border-ink-700 bg-ink-50 shadow-sm' : 'border-stone-200 bg-white hover:border-stone-300'
            }`}
        >
            <span className="flex items-center gap-2 font-semibold text-stone-900">
                {title}
                {badge}
            </span>
            {hint && <span className="text-xs text-stone-500">{hint}</span>}
            {selected && (
                <span className="absolute top-2 right-2 grid size-5 place-items-center rounded-full bg-ink-700 text-[11px] text-white">
                    ✓
                </span>
            )}
        </button>
    );
}
