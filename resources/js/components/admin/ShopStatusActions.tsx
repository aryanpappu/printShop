import { router, useForm } from '@inertiajs/react';
import HistoryIcon from '@mui/icons-material/History';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import type { FormEvent } from 'react';

import { t } from '@/i18n';
import type { TKey } from '@/i18n';
import type { ShopStatus } from '@/types';

const labels: Record<ShopStatus, TKey> = {
    pending: 'admin.status.pending',
    active: 'admin.status.active',
    suspended: 'admin.status.suspended',
};

/**
 * A shop's approval state with the button that changes it: a shop that
 * signed itself up waits until it's approved; a suspended shop takes no
 * online orders.
 */
export function ShopStatusControl({ shop }: { shop: { slug: string; name: string; status?: ShopStatus } }) {
    const status = shop.status ?? 'active';
    const set = (next: 'active' | 'suspended') => {
        const question =
            next === 'suspended'
                ? t('admin.suspend_confirm', { name: shop.name })
                : status === 'pending'
                  ? t('admin.approve_confirm', { name: shop.name })
                  : t('admin.reactivate_confirm', { name: shop.name });
        if (!window.confirm(question)) return;
        router.put(`/admin/shops/${shop.slug}/status`, { status: next }, { preserveScroll: true });
    };

    return (
        <Stack
            direction="row"
            spacing={0.5}
            alignItems="center"
            justifyContent="center"
            useFlexGap
            sx={{ flexWrap: 'wrap' }}
        >
            <Chip
                size="small"
                label={t(labels[status])}
                color={status === 'active' ? 'success' : status === 'pending' ? 'warning' : 'default'}
                variant={status === 'active' ? 'outlined' : 'filled'}
            />
            {status === 'active' ? (
                <Button size="small" color="error" onClick={() => set('suspended')}>
                    {t('admin.suspend')}
                </Button>
            ) : (
                <Button size="small" onClick={() => set('active')}>
                    {status === 'pending' ? t('admin.approve') : t('admin.reactivate')}
                </Button>
            )}
        </Stack>
    );
}

/** The activity log link and turning off a member's two-step sign-in when they've lost their phone. */
export function PlatformTools() {
    const form = useForm({ email: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (!window.confirm(t('admin.tf_confirm', { email: form.data.email }))) {
            return;
        }
        form.post('/admin/two-factor/reset', { preserveScroll: true, onSuccess: () => form.reset() });
    };

    return (
        <Card sx={{ mt: 3 }}>
            <CardContent>
                <Stack spacing={2}>
                    <Stack direction="row" justifyContent="space-between" alignItems="center" spacing={1}>
                        <Typography variant="h6" component="h2">
                            {t('admin.tools')}
                        </Typography>
                        <Button size="small" startIcon={<HistoryIcon />} href="/admin/activity">
                            {t('admin.activity_log')}
                        </Button>
                    </Stack>
                    <Stack component="form" spacing={1.5} onSubmit={submit} noValidate>
                        <Typography variant="body2" color="text.secondary">
                            {t('admin.lost_phone')}
                        </Typography>
                        <TextField
                            label={t('admin.member_email')}
                            type="email"
                            size="small"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                            error={Boolean(form.errors.email)}
                            helperText={form.errors.email}
                        />
                        <Button
                            type="submit"
                            variant="outlined"
                            color="error"
                            disabled={form.processing || form.data.email.trim() === ''}
                        >
                            {t('twofactor.turn_off_full')}
                        </Button>
                    </Stack>
                </Stack>
            </CardContent>
        </Card>
    );
}
