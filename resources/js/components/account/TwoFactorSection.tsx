import { useForm } from '@inertiajs/react';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import PhonelinkLockIcon from '@mui/icons-material/PhonelinkLock';
import Alert from '@mui/material/Alert';
import AlertTitle from '@mui/material/AlertTitle';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { QRCodeSVG } from 'qrcode.react';
import { useState } from 'react';
import type { FormEvent } from 'react';

import { latinDigits, t } from '@/i18n';

export interface TwoFactorState {
    enabled: boolean;
    pending: { secret: string; uri: string } | null;
    /** Shown once, right after they're made. */
    recovery_codes: string[] | null;
    codes_left: number;
    demo_locked: boolean;
}

/** "ABCDEFGHIJ..." → "ABCD EFGH IJ..", easier to type into an app. */
function grouped(secret: string) {
    return secret.replace(/(.{4})/g, '$1 ').trim();
}

/**
 * Two-step sign-in with an authenticator app (TOTP): turn it on with a QR
 * code and a first code, keep the recovery codes, turn it off or make new
 * codes with the password.
 */
export default function TwoFactorSection({ state }: { state: TwoFactorState }) {
    const start = useForm({ current_password: '' });
    const confirm = useForm({ code: '' });
    const disable = useForm({ current_password: '' });
    const codes = useForm({ current_password: '' });
    const [action, setAction] = useState<'disable' | 'codes' | null>(null);
    // The server answers "already on" or a demo login's refusal under two_factor.
    const startProblem = (start.errors as Record<string, string | undefined>).two_factor;

    const startSetup = (event: FormEvent) => {
        event.preventDefault();
        start.post('/staff/account/two-factor', { preserveScroll: true, onFinish: () => start.reset() });
    };
    const confirmSetup = (event: FormEvent) => {
        event.preventDefault();
        confirm.put('/staff/account/two-factor', { preserveScroll: true, onFinish: () => confirm.reset() });
    };
    const turnOff = (event: FormEvent) => {
        event.preventDefault();
        disable.delete('/staff/account/two-factor', {
            preserveScroll: true,
            onSuccess: () => setAction(null),
            onFinish: () => disable.reset(),
        });
    };
    const newCodes = (event: FormEvent) => {
        event.preventDefault();
        codes.post('/staff/account/two-factor/recovery-codes', {
            preserveScroll: true,
            onSuccess: () => setAction(null),
            onFinish: () => codes.reset(),
        });
    };

    return (
        <Card component="section">
            <CardContent sx={{ p: { xs: 2, sm: 3 } }}>
                <Stack direction="row" spacing={1} alignItems="center">
                    <PhonelinkLockIcon color="primary" />
                    <Typography variant="h6" component="h2">
                        {t('twofactor.title')}
                    </Typography>
                    {state.enabled && <Chip size="small" color="success" label={t('twofactor.on')} />}
                </Stack>
                <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 2 }}>
                    {t('twofactor.lead')}
                </Typography>

                {state.recovery_codes && state.recovery_codes.length > 0 && (
                    <RecoveryCodes codes={state.recovery_codes} />
                )}

                {state.demo_locked ? (
                    <Alert severity="info">{t('twofactor.demo')}</Alert>
                ) : state.enabled ? (
                    <Stack spacing={2}>
                        <Typography variant="body2">
                            {t('twofactor.codes_left', { count: state.codes_left })}
                        </Typography>
                        {action === null && (
                            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1}>
                                <Button variant="outlined" onClick={() => setAction('codes')}>
                                    {t('twofactor.new_codes')}
                                </Button>
                                <Button variant="outlined" color="error" onClick={() => setAction('disable')}>
                                    {t('twofactor.turn_off')}
                                </Button>
                            </Stack>
                        )}
                        {action === 'codes' && (
                            <PasswordStep
                                form={codes}
                                onSubmit={newCodes}
                                onCancel={() => setAction(null)}
                                label={t('twofactor.make_codes')}
                                hint={t('twofactor.old_codes')}
                            />
                        )}
                        {action === 'disable' && (
                            <PasswordStep
                                form={disable}
                                onSubmit={turnOff}
                                onCancel={() => setAction(null)}
                                label={t('twofactor.turn_off_full')}
                                danger
                            />
                        )}
                    </Stack>
                ) : state.pending ? (
                    <Stack component="form" spacing={2} onSubmit={confirmSetup} noValidate>
                        <Typography variant="body2">{t('twofactor.step1')}</Typography>
                        <Box
                            sx={{
                                width: 'fit-content',
                                p: 1.5,
                                bgcolor: '#fff',
                                borderRadius: 1,
                                border: 1,
                                borderColor: 'divider',
                            }}
                        >
                            <QRCodeSVG value={state.pending.uri} size={180} marginSize={0} />
                        </Box>
                        <Typography variant="body2" sx={{ fontFamily: 'monospace', wordBreak: 'break-all' }}>
                            {grouped(state.pending.secret)}
                        </Typography>
                        <Typography variant="body2">{t('twofactor.step2')}</Typography>
                        <TextField
                            label={t('twofactor.code')}
                            value={confirm.data.code}
                            onChange={(e) => confirm.setData('code', latinDigits(e.target.value).replace(/[^\d]/g, ''))}
                            error={Boolean(confirm.errors.code)}
                            helperText={confirm.errors.code}
                            autoComplete="one-time-code"
                            sx={{ maxWidth: 220 }}
                            slotProps={{ htmlInput: { inputMode: 'numeric', maxLength: 6 } }}
                        />
                        <Box>
                            <Button
                                type="submit"
                                variant="contained"
                                disabled={confirm.processing || confirm.data.code.length !== 6}
                            >
                                {t('twofactor.turn_on')}
                            </Button>
                        </Box>
                    </Stack>
                ) : (
                    <Stack component="form" spacing={2} onSubmit={startSetup} noValidate>
                        <TextField
                            label={t('account.current_password')}
                            type="password"
                            autoComplete="current-password"
                            value={start.data.current_password}
                            onChange={(e) => start.setData('current_password', e.target.value)}
                            error={Boolean(start.errors.current_password ?? startProblem)}
                            helperText={start.errors.current_password ?? startProblem}
                            sx={{ maxWidth: 360 }}
                        />
                        <Box>
                            <Button type="submit" variant="contained" disabled={start.processing}>
                                {t('twofactor.set_up')}
                            </Button>
                        </Box>
                    </Stack>
                )}
            </CardContent>
        </Card>
    );
}

function PasswordStep({
    form,
    onSubmit,
    onCancel,
    label,
    hint,
    danger = false,
}: {
    form: ReturnType<typeof useForm<{ current_password: string }>>;
    onSubmit: (event: FormEvent) => void;
    onCancel: () => void;
    label: string;
    hint?: string;
    danger?: boolean;
}) {
    return (
        <Stack component="form" spacing={1.5} onSubmit={onSubmit} noValidate>
            <TextField
                label={t('account.current_password')}
                type="password"
                autoComplete="current-password"
                value={form.data.current_password}
                onChange={(e) => form.setData('current_password', e.target.value)}
                error={Boolean(form.errors.current_password)}
                helperText={form.errors.current_password ?? hint}
                sx={{ maxWidth: 360 }}
                autoFocus
            />
            <Stack direction="row" spacing={1}>
                <Button
                    type="submit"
                    variant="contained"
                    color={danger ? 'error' : 'primary'}
                    disabled={form.processing}
                >
                    {label}
                </Button>
                <Button onClick={onCancel}>{t('common.cancel')}</Button>
            </Stack>
        </Stack>
    );
}

function RecoveryCodes({ codes }: { codes: string[] }) {
    const [copied, setCopied] = useState(false);

    return (
        <Alert severity="warning" sx={{ mb: 2 }}>
            <AlertTitle>{t('twofactor.save_codes')}</AlertTitle>
            <Typography variant="body2">{t('twofactor.codes_hint')}</Typography>
            <Box
                component="ul"
                sx={{
                    listStyle: 'none',
                    p: 0,
                    my: 1.5,
                    display: 'grid',
                    gridTemplateColumns: 'repeat(2, max-content)',
                    columnGap: 3,
                    rowGap: 0.5,
                    fontFamily: 'monospace',
                    fontSize: 15,
                }}
            >
                {codes.map((code) => (
                    <li key={code}>{code}</li>
                ))}
            </Box>
            <Button
                size="small"
                startIcon={<ContentCopyIcon />}
                onClick={() => {
                    void navigator.clipboard?.writeText(codes.join('\n')).then(() => setCopied(true));
                }}
            >
                {copied ? t('twofactor.copied') : t('twofactor.copy')}
            </Button>
        </Alert>
    );
}
