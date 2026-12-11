import { statusLabels } from '@/lib/format';
import type { OrderStatus } from '@/types';

const styles: Record<OrderStatus, string> = {
    PENDING: 'bg-saffron-100 text-stone-800',
    PRINTING: 'bg-sky-100 text-sky-800',
    READY: 'bg-emerald-100 text-emerald-800',
    COLLECTED: 'bg-stone-200 text-stone-600',
    CANCELLED: 'bg-red-100 text-red-700',
};

export default function StatusPill({ status }: { status: OrderStatus }) {
    return (
        <span className={`rounded-full px-2.5 py-0.5 text-xs font-semibold ${styles[status]}`}>
            {statusLabels[status]}
        </span>
    );
}
