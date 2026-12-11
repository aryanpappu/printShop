import { router, usePage } from '@inertiajs/react';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import ReceiptLongOutlinedIcon from '@mui/icons-material/ReceiptLongOutlined';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Divider from '@mui/material/Divider';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useState } from 'react';

import { t, useT } from '@/i18n';
import type { TKey } from '@/i18n';
import { npr } from '@/lib/format';
import type { Order } from '@/types';
import { paymentMethodLabels } from '@/types/payments';
import type { CustomerPayment as Payment, PaymentNotice } from '@/types/payments';

const notices: Record<PaymentNotice, { severity: 'success' | 'info' | 'warning' | 'error'; text: TKey }> = {
    claimed: { severity: 'info', text: 'pay.notice.claimed' },
    paid: { severity: 'success', text: 'pay.notice.paid' },
    already_done: { severity: 'success', text: 'pay.notice.already_done' },
    duplicate: { severity: 'warning', text: 'pay.notice.duplicate' },
    pending: { severity: 'info', text: 'pay.notice.pending' },
    failed: { severity: 'warning', text: 'pay.notice.failed' },
    mismatch: { severity: 'error', text: 'pay.notice.mismatch' },
    unconfirmed: { severity: 'warning', text: 'pay.notice.unconfirmed' },
};

/** paidLabel says how a paid order was paid, for the customer. */
export function paidLabel(method: string): string {
    switch (method) {
        case 'ESEWA':
        case 'KHALTI':
            return t('pay.paid_with', { method: paymentMethodLabels[method] });
        case 'FONEPAY':
            return t('pay.paid_by_qr');
        case 'ACCOUNT':
            return t('pay.paid_account');
        default:
            return t('pay.paid_counter');
    }
}

interface Props {
    order: Order;
    payment?: Payment | null;
}

/**
 * CustomerPayment is the paying card on the customer's order page: the
 * shop's own QR with an "I've paid" button, eSewa and Khalti where the shop
 * takes them, and the receipt once the order is paid.
 */
export default function CustomerPayment({ order, payment }: Props) {
    const { flash, props } = usePage<{ errors?: Record<string, string> }>();
    const [busy, setBusy] = useState<string | null>(null);
    useT();

    if (!payment) return null;

    const notice = typeof flash?.payment === 'string' ? notices[flash.payment as PaymentNotice] : undefined;
    const error = props.errors?.payment;
    const wallets = payment.esewa || payment.khalti;

    const post = (key: string, url: string) => {
        setBusy(key);
        router.post(url, {}, { preserveScroll: true, onFinish: () => setBusy(null) });
    };
    const base = `/orders/${order.id}`;

    const offers = payment.payable && (payment.qr || wallets || payment.checking);
    if (!offers && !payment.receipt_url && !notice && !error) return null;

    return (
        <Card component="section" sx={{ mt: 3, borderRadius: 4 }} aria-labelledby="pay-heading">
            <CardContent sx={{ p: { xs: 2, sm: 3 }, pb: '16px !important' }}>
                <Stack spacing={2}>
                    {notice && <Alert severity={notice.severity}>{t(notice.text)}</Alert>}
                    {error && <Alert severity="error">{error}</Alert>}

                    {payment.receipt_url ? (
                        <Stack direction="row" spacing={1.5} alignItems="center" justifyContent="space-between">
                            <Stack direction="row" spacing={1} alignItems="center">
                                <CheckCircleOutlineIcon color="success" />
                                <Typography id="pay-heading" fontWeight={600}>
                                    {paidLabel(payment.method)}
                                </Typography>
                            </Stack>
                            <Button
                                href={payment.receipt_url}
                                variant="outlined"
                                size="small"
                                startIcon={<ReceiptLongOutlinedIcon />}
                            >
                                {t('pay.receipt')}
                            </Button>
                        </Stack>
                    ) : null}

                    {offers && (
                        <>
                            <Typography id="pay-heading" variant="h6" component="h2" sx={{ fontWeight: 700 }}>
                                {t('pay.now')}
                            </Typography>

                            {payment.qr && (
                                <Stack spacing={1.5} alignItems="center">
                                    <Typography align="center">
                                        {t('pay.scan_before')}
                                        <strong>{npr(order.total_paisa)}</strong>
                                        {t('pay.scan_after')}
                                    </Typography>
                                    <Box
                                        component="img"
                                        src={payment.qr_url}
                                        alt={t('pay.qr_alt', { shop: order.shop?.name ?? t('pay.the_shop') })}
                                        sx={{
                                            width: '100%',
                                            maxWidth: 280,
                                            borderRadius: 2,
                                            border: 1,
                                            borderColor: 'divider',
                                            bgcolor: '#fff',
                                        }}
                                    />
                                    <Typography variant="body2" color="text.secondary" align="center">
                                        {t('pay.remarks_before')}
                                        <strong>{order.code}</strong>
                                        {t('pay.remarks_after')}
                                    </Typography>
                                    {payment.claimed_at ? (
                                        <Alert severity="info" icon={<QrCode2Icon />} sx={{ width: '100%' }}>
                                            {t('pay.claimed_info')}
                                        </Alert>
                                    ) : (
                                        <Button
                                            variant="contained"
                                            size="large"
                                            disabled={busy !== null}
                                            onClick={() => post('claim', `${base}/payment-claim`)}
                                        >
                                            {t('pay.claim')}
                                        </Button>
                                    )}
                                </Stack>
                            )}

                            {payment.qr && wallets && <Divider>{t('common.or')}</Divider>}

                            {wallets && (
                                <Stack spacing={1}>
                                    {!payment.qr && (
                                        <Typography>
                                            {t('pay.online_before')}
                                            <strong>{npr(order.total_paisa)}</strong>
                                            {t('pay.online_after')}
                                        </Typography>
                                    )}
                                    <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1}>
                                        {payment.esewa && (
                                            <Button
                                                variant="outlined"
                                                size="large"
                                                fullWidth
                                                disabled={busy !== null}
                                                onClick={() => post('esewa', `${base}/payments/esewa`)}
                                                sx={{ borderColor: '#41a124', color: '#2f7a19' }}
                                            >
                                                {busy === 'esewa'
                                                    ? t('pay.opening', { wallet: 'eSewa' })
                                                    : t('pay.with', { wallet: 'eSewa' })}
                                            </Button>
                                        )}
                                        {payment.khalti && (
                                            <Button
                                                variant="outlined"
                                                size="large"
                                                fullWidth
                                                disabled={busy !== null}
                                                onClick={() => post('khalti', `${base}/payments/khalti`)}
                                                sx={{ borderColor: '#5c2d91', color: '#5c2d91' }}
                                            >
                                                {busy === 'khalti'
                                                    ? t('pay.opening', { wallet: 'Khalti' })
                                                    : t('pay.with', { wallet: 'Khalti' })}
                                            </Button>
                                        )}
                                    </Stack>
                                </Stack>
                            )}

                            {payment.checking && (
                                <Button
                                    variant="text"
                                    disabled={busy !== null}
                                    onClick={() => post('check', `${base}/payments/check`)}
                                >
                                    {busy === 'check' ? t('pay.checking') : t('pay.check')}
                                </Button>
                            )}
                        </>
                    )}
                </Stack>
            </CardContent>
        </Card>
    );
}
