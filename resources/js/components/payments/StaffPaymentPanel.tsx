import { router, usePage } from '@inertiajs/react';
import CheckCircleIcon from '@mui/icons-material/CheckCircle';
import MenuBookOutlinedIcon from '@mui/icons-material/MenuBookOutlined';
import PhoneIphoneIcon from '@mui/icons-material/PhoneIphone';
import ReceiptLongOutlinedIcon from '@mui/icons-material/ReceiptLongOutlined';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import Divider from '@mui/material/Divider';
import MenuItem from '@mui/material/MenuItem';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useState } from 'react';

import { t } from '@/i18n';
import type { TKey } from '@/i18n';
import { shopDateTime } from '@/lib/dates';
import { npr } from '@/lib/format';
import type { Order } from '@/types';
import { paymentMethodLabels } from '@/types/payments';
import type { ManualPaymentMethod, StaffPayment } from '@/types/payments';

const attemptLabels: Record<string, TKey> = {
    initiated: 'pay.attempt.initiated',
    completed: 'common.paid',
    failed: 'pay.attempt.failed',
    duplicate: 'pay.attempt.duplicate',
};

/** ClaimNotice is the "customer says paid" warning, for the queue card and the order page. */
export function ClaimNotice({ order, compact = false }: { order: Order; compact?: boolean }) {
    if (!order.payment_claimed_at || order.payment_status === 'PAID' || order.status === 'CANCELLED') return null;

    if (compact) {
        return (
            <Chip
                size="small"
                color="warning"
                icon={<PhoneIphoneIcon />}
                label={t('pay.claim_chip')}
                sx={{ fontWeight: 600, maxWidth: '100%' }}
            />
        );
    }

    return (
        <Alert severity="warning" icon={<PhoneIphoneIcon />}>
            {t('pay.claim_alert', { when: shopDateTime(order.payment_claimed_at) })}
        </Alert>
    );
}

/**
 * StaffPaymentPanel is the payment part of the staff order page: mark paid
 * with how it was paid, put it on a customer's credit account, see online
 * payment attempts, and print the receipt.
 */
export default function StaffPaymentPanel({ order, payment }: { order: Order; payment?: StaffPayment | null }) {
    const { errors } = usePage().props as { errors?: Record<string, string> };
    const [method, setMethod] = useState<ManualPaymentMethod>(order.payment_claimed_at ? 'FONEPAY' : 'CASH');
    const [accountId, setAccountId] = useState<number | ''>('');

    const paid = order.payment_status === 'PAID';
    const cancelled = order.status === 'CANCELLED';
    const online = order.payment_method === 'ESEWA' || order.payment_method === 'KHALTI';
    const onAccount = Boolean(order.credit_account_id);
    const methods = payment?.methods ?? ['CASH', 'FONEPAY', 'BANK'];
    const accounts = payment?.accounts ?? [];
    const base = `/staff/orders/${order.id}`;

    const patch = (data: Record<string, string>) => router.patch(base, data, { preserveScroll: true });

    return (
        <Stack spacing={1.5}>
            <ClaimNotice order={order} />
            {errors?.payment_status && <Alert severity="error">{errors.payment_status}</Alert>}
            {errors?.credit_account_id && <Alert severity="error">{errors.credit_account_id}</Alert>}

            {paid ? (
                <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap>
                    <Chip
                        icon={<CheckCircleIcon />}
                        color="success"
                        label={`${t('common.paid')} · ${paymentMethodLabels[order.payment_method] ?? order.payment_method}`}
                        sx={{ fontWeight: 700 }}
                    />
                    {order.paid_at && (
                        <Typography variant="caption" color="text.secondary">
                            {shopDateTime(order.paid_at)}
                        </Typography>
                    )}
                </Stack>
            ) : (
                !cancelled && (
                    <Stack direction="row" spacing={1} alignItems="center">
                        <TextField
                            select
                            size="small"
                            label={t('pay.paid_by')}
                            value={method}
                            onChange={(e) => setMethod(e.target.value as ManualPaymentMethod)}
                            sx={{ minWidth: 140 }}
                        >
                            {methods.map((m) => (
                                <MenuItem key={m} value={m}>
                                    {paymentMethodLabels[m]}
                                </MenuItem>
                            ))}
                        </TextField>
                        <Button
                            variant="outlined"
                            color="success"
                            onClick={() => patch({ payment_status: 'PAID', payment_method: method })}
                            sx={{ fontWeight: 700 }}
                        >
                            {t('queue.mark_paid')}
                        </Button>
                    </Stack>
                )
            )}

            {paid && !online && !onAccount && !cancelled && (
                <Button
                    size="small"
                    color="inherit"
                    onClick={() => patch({ payment_status: 'UNPAID' })}
                    sx={{ alignSelf: 'flex-start', color: 'text.secondary' }}
                >
                    {t('pay.mark_unpaid')}
                </Button>
            )}
            {online && (
                <Typography variant="caption" color="text.secondary">
                    {t('pay.refund_portal', { method: paymentMethodLabels[order.payment_method] })}
                </Typography>
            )}

            {onAccount && payment?.account && (
                <Stack spacing={0.5}>
                    <Stack direction="row" spacing={1} alignItems="center">
                        <MenuBookOutlinedIcon fontSize="small" color="action" />
                        <Typography variant="body2">
                            {t('pay.on_account_label')}{' '}
                            <Button
                                size="small"
                                href={`/staff/accounts/${payment.account.id}`}
                                sx={{ p: 0, minWidth: 0, fontWeight: 700 }}
                            >
                                {payment.account.name}
                            </Button>{' '}
                            {t('pay.owes_paren', { amount: npr(payment.account.balance_paisa) })}
                        </Typography>
                    </Stack>
                    {!cancelled && (
                        <Button
                            size="small"
                            color="inherit"
                            onClick={() => router.delete(`${base}/account`, { preserveScroll: true })}
                            sx={{ alignSelf: 'flex-start', color: 'text.secondary' }}
                        >
                            {t('pay.take_off')}
                        </Button>
                    )}
                </Stack>
            )}

            {!paid && !cancelled && accounts.length > 0 && (
                <Stack direction="row" spacing={1} alignItems="center">
                    <TextField
                        select
                        size="small"
                        label={t('pay.put_on_account')}
                        value={accountId}
                        onChange={(e) => setAccountId(Number(e.target.value))}
                        sx={{ minWidth: 180, flex: 1 }}
                    >
                        {accounts.map((a) => (
                            <MenuItem key={a.id} value={a.id}>
                                {a.name}
                                {a.organisation ? ` (${a.organisation})` : ''} ·{' '}
                                {t('pay.owes', { amount: npr(a.balance_paisa) })}
                            </MenuItem>
                        ))}
                    </TextField>
                    <Button
                        variant="outlined"
                        disabled={accountId === ''}
                        onClick={() =>
                            router.post(`${base}/account`, { credit_account_id: accountId }, { preserveScroll: true })
                        }
                    >
                        {t('pay.charge')}
                    </Button>
                </Stack>
            )}

            {(payment?.attempts.length ?? 0) > 0 && (
                <>
                    <Divider />
                    <Typography variant="caption" color="text.secondary">
                        {t('pay.online_payments')}
                    </Typography>
                    {payment?.attempts.map((attempt) => (
                        <Stack key={attempt.id} direction="row" justifyContent="space-between" spacing={1}>
                            <Typography variant="body2">
                                {paymentMethodLabels[attempt.provider.toUpperCase()]} · {npr(attempt.amount_paisa)}
                            </Typography>
                            <Typography
                                variant="body2"
                                color={
                                    attempt.status === 'completed'
                                        ? 'success.main'
                                        : attempt.status === 'duplicate'
                                          ? 'error.main'
                                          : 'text.secondary'
                                }
                            >
                                {attemptLabels[attempt.status] ? t(attemptLabels[attempt.status]) : attempt.status}
                            </Typography>
                        </Stack>
                    ))}
                </>
            )}

            {(!cancelled || order.bill_number) && (
                <Button
                    variant="outlined"
                    startIcon={<ReceiptLongOutlinedIcon />}
                    href={`${base}/receipt`}
                    sx={{ alignSelf: 'flex-start' }}
                >
                    {order.bill_number
                        ? t('pay.receipt_number', { number: `${order.bill_fiscal_year}-${order.bill_number}` })
                        : t('pay.print_receipt')}
                </Button>
            )}
        </Stack>
    );
}

/** QueuePaymentChips is the payment line of a queue card: the customer's claim, an account charge and the receipt. */
export function QueuePaymentChips({ order }: { order: Order }) {
    const claimed = Boolean(order.payment_claimed_at) && order.payment_status !== 'PAID';
    const onAccount = order.payment_method === 'ACCOUNT';

    return (
        <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap sx={{ mt: 1 }}>
            {claimed && <ClaimNotice order={order} compact />}
            {onAccount && (
                <Chip
                    size="small"
                    icon={<MenuBookOutlinedIcon />}
                    label={t('method.ACCOUNT')}
                    sx={{ fontWeight: 600 }}
                />
            )}
            <Button
                size="small"
                href={`/staff/orders/${order.id}/receipt`}
                startIcon={<ReceiptLongOutlinedIcon />}
                sx={{ ml: 'auto' }}
            >
                {t('pay.receipt')}
            </Button>
        </Stack>
    );
}
