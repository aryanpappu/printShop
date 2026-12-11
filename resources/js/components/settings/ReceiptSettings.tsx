import { useForm, usePage } from '@inertiajs/react';
import SaveIcon from '@mui/icons-material/Save';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import FormControlLabel from '@mui/material/FormControlLabel';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import type { FormEvent } from 'react';

import type { PaymentSettingsProps } from '@/types/payments';

/** ReceiptSettings sets what printed bills show: the shop's PAN or VAT number and a VAT line. */
export default function ReceiptSettings() {
    const { props } = usePage<{ payment_settings?: PaymentSettingsProps }>();
    const settings = props.payment_settings;
    const form = useForm({
        pan_number: settings?.pan_number ?? '',
        vat_registered: settings?.vat_registered ?? false,
    });

    if (!settings) return null;

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.put('/staff/settings/receipts', { preserveScroll: true });
    };

    return (
        <Card component="section" className="no-print" sx={{ mt: 3 }}>
            <CardContent sx={{ p: { xs: 2, sm: 3 } }}>
                <Typography variant="h6" component="h2">
                    Receipts
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
                    Printed bills show the shop&apos;s name, address and phone, and the number below. Bill numbers start
                    again at 1 each fiscal year, on Shrawan 1.
                </Typography>
                <Stack component="form" spacing={2} onSubmit={submit} noValidate sx={{ maxWidth: 420 }}>
                    <TextField
                        label="PAN or VAT number"
                        inputMode="numeric"
                        value={form.data.pan_number}
                        onChange={(e) => form.setData('pan_number', e.target.value.trim())}
                        error={Boolean(form.errors.pan_number)}
                        helperText={form.errors.pan_number ?? '9 digits. Leave empty if the shop has none.'}
                        slotProps={{ htmlInput: { maxLength: 9 } }}
                    />
                    <FormControlLabel
                        control={
                            <Switch
                                checked={form.data.vat_registered}
                                onChange={(e) => form.setData('vat_registered', e.target.checked)}
                            />
                        }
                        label="VAT registered: show 13% VAT included in the total"
                    />
                    <Alert severity="info">
                        Chhapo prints a receipt, not a tax invoice. Check with the Inland Revenue Department (IRD) or
                        your accountant which bills your shop must issue.
                    </Alert>
                    <Button
                        type="submit"
                        variant="contained"
                        startIcon={<SaveIcon />}
                        disabled={form.processing}
                        sx={{ alignSelf: 'flex-start' }}
                    >
                        Save
                    </Button>
                </Stack>
            </CardContent>
        </Card>
    );
}
