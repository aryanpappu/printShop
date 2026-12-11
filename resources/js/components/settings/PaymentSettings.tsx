import { router, useForm, usePage } from '@inertiajs/react';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import UploadIcon from '@mui/icons-material/Upload';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Divider from '@mui/material/Divider';
import FormControlLabel from '@mui/material/FormControlLabel';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import type { ChangeEvent } from 'react';

import type { PaymentSettingsProps } from '@/types/payments';

/**
 * PaymentSettings is where the owner uploads the shop's own Fonepay or bank
 * QR, which customers scan to pay, and switches eSewa and Khalti on or off.
 */
export default function PaymentSettings() {
    const { props } = usePage<{ payment_settings?: PaymentSettingsProps; errors?: Record<string, string> }>();
    const settings = props.payment_settings;
    const qr = useForm<{ qr: File | null }>({ qr: null });
    const [version, setVersion] = useState(0);
    const [saving, setSaving] = useState(false);

    if (!settings) return null;

    const choose = (event: ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0] ?? null;
        event.target.value = '';
        if (!file) return;
        qr.transform(() => ({ qr: file }));
        qr.post('/staff/settings/payment-qr', {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => setVersion((v) => v + 1),
        });
    };

    const toggle = (key: 'esewa_enabled' | 'khalti_enabled', value: boolean) => {
        setSaving(true);
        router.put(
            '/staff/settings/payments',
            { esewa_enabled: settings.esewa_enabled, khalti_enabled: settings.khalti_enabled, [key]: value },
            { preserveScroll: true, onFinish: () => setSaving(false) },
        );
    };

    return (
        <Card component="section" className="no-print" sx={{ mt: 3 }}>
            <CardContent sx={{ p: { xs: 2, sm: 3 } }}>
                <Typography variant="h6" component="h2">
                    Taking payments
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
                    Customers see these on their order page. You always check the money arrived before an order counts
                    as paid by QR.
                </Typography>

                <Typography variant="subtitle2" sx={{ mb: 1 }}>
                    Your payment QR (Fonepay, NepalQR or bank)
                </Typography>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} alignItems={{ sm: 'center' }}>
                    {settings.has_qr ? (
                        <Box
                            component="img"
                            src={`${settings.qr_url}?v=${version}`}
                            alt="The shop's payment QR"
                            sx={{
                                width: 160,
                                height: 160,
                                objectFit: 'contain',
                                border: 1,
                                borderColor: 'divider',
                                borderRadius: 2,
                                bgcolor: '#fff',
                            }}
                        />
                    ) : (
                        <Typography variant="body2" color="text.secondary" sx={{ maxWidth: 320 }}>
                            Upload a screenshot or photo of the QR your bank or Fonepay gave the shop. Customers scan it
                            and tap &ldquo;I&apos;ve paid&rdquo;; you mark the order paid once the money shows.
                        </Typography>
                    )}
                    <Stack spacing={1} alignItems="flex-start">
                        <Button
                            component="label"
                            variant="outlined"
                            startIcon={<UploadIcon />}
                            disabled={qr.processing}
                        >
                            {settings.has_qr ? 'Replace QR' : 'Upload QR'}
                            <input hidden type="file" accept="image/png,image/jpeg,image/webp" onChange={choose} />
                        </Button>
                        {settings.has_qr && (
                            <Button
                                color="error"
                                startIcon={<DeleteOutlineIcon />}
                                onClick={() => router.delete('/staff/settings/payment-qr', { preserveScroll: true })}
                            >
                                Remove QR
                            </Button>
                        )}
                        <Typography variant="caption" color="text.secondary">
                            JPG, PNG or WebP, up to 2 MB.
                        </Typography>
                    </Stack>
                </Stack>
                {(qr.errors.qr || props.errors?.qr) && (
                    <Alert severity="error" sx={{ mt: 2 }}>
                        {qr.errors.qr || props.errors?.qr}
                    </Alert>
                )}

                <Divider sx={{ my: 2.5 }} />

                <Typography variant="subtitle2">Online wallets</Typography>
                <Stack>
                    <FormControlLabel
                        control={
                            <Switch
                                checked={settings.esewa_enabled}
                                disabled={saving || (!settings.esewa_available && !settings.esewa_enabled)}
                                onChange={(e) => toggle('esewa_enabled', e.target.checked)}
                            />
                        }
                        label="Take eSewa"
                    />
                    <FormControlLabel
                        control={
                            <Switch
                                checked={settings.khalti_enabled}
                                disabled={saving || (!settings.khalti_available && !settings.khalti_enabled)}
                                onChange={(e) => toggle('khalti_enabled', e.target.checked)}
                            />
                        }
                        label="Take Khalti (orders of Rs 10 or more)"
                    />
                </Stack>
                {(!settings.esewa_available || !settings.khalti_available) && (
                    <Typography variant="caption" color="text.secondary" component="p">
                        {!settings.esewa_available && !settings.khalti_available
                            ? 'eSewa and Khalti aren’t set up on this server yet.'
                            : `${settings.esewa_available ? 'Khalti' : 'eSewa'} isn’t set up on this server yet.`}{' '}
                        Payments go to the merchant account set up for Chhapo.
                    </Typography>
                )}
                {settings.sandbox && (
                    <Alert severity="info" sx={{ mt: 1.5 }}>
                        Test mode: wallets use their sandbox, so no real money moves.
                    </Alert>
                )}
            </CardContent>
        </Card>
    );
}
