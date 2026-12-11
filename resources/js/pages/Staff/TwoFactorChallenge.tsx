import { Head, Link, useForm } from '@inertiajs/react';
import PhonelinkLockIcon from '@mui/icons-material/PhonelinkLock';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import type { FormEvent } from 'react';

import { latinDigits, t, useT } from '@/i18n';
import PublicLayout from '@/layouts/PublicLayout';

/** The second step of signing in, after the password, for an account with two-step sign-in. */
export default function TwoFactorChallenge() {
    useT();
    const [useRecovery, setUseRecovery] = useState(false);
    const form = useForm({ code: '', recovery_code: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.transform((data) => (useRecovery ? { recovery_code: data.recovery_code } : { code: data.code }));
        form.post('/login/two-factor', { onFinish: () => form.reset() });
    };

    const error = form.errors.code ?? form.errors.recovery_code;

    return (
        <PublicLayout title={t('twofactor.title')}>
            <Head title={t('twofactor.title')} />
            <Card sx={{ mx: 'auto', mt: { xs: 2, sm: 4 }, maxWidth: 400, borderRadius: 4 }}>
                <CardContent sx={{ p: { xs: 3, sm: 4 } }}>
                    <Stack component="form" onSubmit={submit} spacing={2.5} noValidate>
                        <Stack direction="row" spacing={1.5} alignItems="center">
                            <Box
                                sx={{
                                    display: 'grid',
                                    placeItems: 'center',
                                    width: 40,
                                    height: 40,
                                    borderRadius: 3,
                                    bgcolor: 'primary.main',
                                    color: 'primary.contrastText',
                                }}
                            >
                                <PhonelinkLockIcon fontSize="small" />
                            </Box>
                            <Box>
                                <Typography component="h1" variant="h6" sx={{ fontWeight: 700, lineHeight: 1.2 }}>
                                    {t('twofactor.title')}
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    {useRecovery ? t('twofactor.recovery_lead') : t('twofactor.code_lead')}
                                </Typography>
                            </Box>
                        </Stack>

                        {useRecovery ? (
                            <TextField
                                key="recovery"
                                label={t('twofactor.recovery_code')}
                                value={form.data.recovery_code}
                                onChange={(e) => form.setData('recovery_code', e.target.value)}
                                error={Boolean(error)}
                                helperText={error}
                                autoComplete="off"
                                autoFocus
                                placeholder="XXXXX-XXXXX"
                                slotProps={{ htmlInput: { maxLength: 21, autoCapitalize: 'characters' } }}
                            />
                        ) : (
                            <TextField
                                key="code"
                                label={t('twofactor.code')}
                                value={form.data.code}
                                onChange={(e) =>
                                    form.setData('code', latinDigits(e.target.value).replace(/[^\d]/g, ''))
                                }
                                error={Boolean(error)}
                                helperText={error}
                                autoComplete="one-time-code"
                                autoFocus
                                slotProps={{
                                    htmlInput: {
                                        inputMode: 'numeric',
                                        maxLength: 6,
                                        style: { letterSpacing: '0.3em', fontSize: 22 },
                                    },
                                }}
                            />
                        )}

                        <Button type="submit" variant="contained" size="large" disabled={form.processing} fullWidth>
                            {t('common.continue')}
                        </Button>
                        <Button
                            variant="text"
                            onClick={() => {
                                form.clearErrors();
                                setUseRecovery(!useRecovery);
                            }}
                        >
                            {useRecovery ? t('twofactor.use_app') : t('twofactor.use_recovery')}
                        </Button>
                        <Typography variant="body2" color="text.secondary" align="center">
                            <Link href="/login">{t('twofactor.back')}</Link>
                        </Typography>
                    </Stack>
                </CardContent>
            </Card>
        </PublicLayout>
    );
}
