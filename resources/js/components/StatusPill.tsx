import Chip from '@mui/material/Chip';
import type { ChipProps } from '@mui/material/Chip';

import { statusLabels } from '@/lib/format';
import type { OrderStatus } from '@/types';

const colors: Record<OrderStatus, ChipProps['color']> = {
    PENDING: 'secondary',
    PRINTING: 'info',
    READY: 'success',
    COLLECTED: 'default',
    CANCELLED: 'error',
};

export default function StatusPill({ status }: { status: OrderStatus }) {
    return <Chip size="small" label={statusLabels[status]} color={colors[status]} sx={{ fontWeight: 600 }} />;
}
