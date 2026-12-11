import LocalOfferOutlinedIcon from '@mui/icons-material/LocalOfferOutlined';
import SchoolIcon from '@mui/icons-material/School';
import Chip from '@mui/material/Chip';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import { t } from '@/i18n';
import { npr } from '@/lib/format';
import { discountLabel } from '@/lib/pricing';
import type { Order } from '@/types';

/** The discount an order got, as a line above its total. The total already has it taken off. */
export default function OrderDiscount({
    order,
}: {
    order: Pick<Order, 'discount_kind' | 'discount_percent' | 'discount_paisa'>;
}) {
    if (!order.discount_kind || !order.discount_paisa) return null;

    return (
        <Stack direction="row" justifyContent="space-between" alignItems="center" spacing={1} sx={{ py: 0.75 }}>
            <Typography
                variant="body2"
                sx={{ display: 'flex', alignItems: 'center', gap: 0.75, color: 'success.dark', fontWeight: 600 }}
            >
                <LocalOfferOutlinedIcon sx={{ fontSize: 18 }} />
                {discountLabel(order.discount_kind, order.discount_percent ?? 0)}
            </Typography>
            <Typography variant="body2" sx={{ color: 'success.dark', fontWeight: 600 }}>
                −{npr(order.discount_paisa)}
            </Typography>
        </Stack>
    );
}

/** Tells staff to check the customer's student ID before handing over the prints. */
export function StudentChip({ order, size = 'small' }: { order: Pick<Order, 'student'>; size?: 'small' | 'medium' }) {
    if (!order.student) return null;

    return (
        <Chip
            size={size}
            color="warning"
            icon={<SchoolIcon />}
            label={t('discount.student_chip')}
            sx={{ fontWeight: 600 }}
        />
    );
}
