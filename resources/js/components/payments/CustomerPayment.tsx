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

import { npr } from '@/lib/format';
import type { Order } from '@/types';
import { paymentMethodLabels } from '@/types/payments';
import type { CustomerPayment as Payment, PaymentNotice } from '@/types/payments';

const notices: Record<PaymentNotice, { severity: 'success' | 'info' | 'warning' | 'error'; text: string }> = {
    claimed: {
        severity: 'info',
        text: "Thanks! The shop will check your payment on their phone and mark the order paid. Keep your payment's confirmation until then.",
    },
    paid: { severity: 'success', text: 'Payment received. Thank you!' },
    already_done: { severity: 'success', text: 'This payment was already received.' },
    duplicate: {
        severity: 'warning',
        text: 'This order was already paid, so this second payment will be refunded. Please show it to the shop.',
    },
    pending: {
        severity: 'info',
        text: "Your payment isn't confirmed yet. Tap “Check payment” in a minute, or show your confirmation at the counter.",
    },
    failed: { severity: 'warning', text: "The payment didn't go through. No money was taken for this order." },
    mismatch: {
        severity: 'error',
        text: "We couldn't match this payment to your order, so it isn't marked paid. Please show your payment confirmation at the counter.",
    },
    unconfirmed: {
        severity: 'warning',
        text: "We couldn't reach the wallet to confirm your payment. Tap “Check payment” in a minute, or show your confirmation at the counter.",
    },
};

/** paidLabel says how a paid order was paid, for the customer. */
export function paidLabel(method: string): string {
    switch (method) {
        case 'ESEWA':
        case 'KHALTI':
            return `Paid with ${paymentMethodLabels[method]}`;
        case 'FONEPAY':
            return 'Paid by QR';
        case 'ACCOUNT':
            return 'Charged to your account';
        default:
            return 'Paid at the counter';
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
                    {notice && <Alert severity={notice.severity}>{notice.text}</Alert>}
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
                                Receipt
                            </Button>
                        </Stack>
                    ) : null}

                    {offers && (
                        <>
                            <Typography id="pay-heading" variant="h6" component="h2" sx={{ fontWeight: 700 }}>
                                Pay now
                            </Typography>

                            {payment.qr && (
                                <Stack spacing={1.5} alignItems="center">
                                    <Typography align="center">
                                        Pay <strong>{npr(order.total_paisa)}</strong> by scanning the shop&apos;s QR
                                        with your banking or wallet app.
                                    </Typography>
                                    <Box
                                        component="img"
                                        src={payment.qr_url}
                                        alt={`${order.shop?.name ?? 'The shop'}'s payment QR`}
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
                                        Put your order code <strong>{order.code}</strong> in the payment remarks if your
                                        app asks.
                                    </Typography>
                                    {payment.claimed_at ? (
                                        <Alert severity="info" icon={<QrCode2Icon />} sx={{ width: '100%' }}>
                                            You told the shop you&apos;ve paid. They&apos;ll mark it paid once they see
                                            it.
                                        </Alert>
                                    ) : (
                                        <Button
                                            variant="contained"
                                            size="large"
                                            disabled={busy !== null}
                                            onClick={() => post('claim', `${base}/payment-claim`)}
                                        >
                                            I&apos;ve paid
                                        </Button>
                                    )}
                                </Stack>
                            )}

                            {payment.qr && wallets && <Divider>or</Divider>}

                            {wallets && (
                                <Stack spacing={1}>
                                    {!payment.qr && (
                                        <Typography>
                                            Pay <strong>{npr(order.total_paisa)}</strong> online:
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
                                                {busy === 'esewa' ? 'Opening eSewa…' : 'Pay with eSewa'}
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
                                                {busy === 'khalti' ? 'Opening Khalti…' : 'Pay with Khalti'}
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
                                    {busy === 'check' ? 'Checking…' : 'Check payment'}
                                </Button>
                            )}
                        </>
                    )}
                </Stack>
            </CardContent>
        </Card>
    );
}
