import { Head, useForm } from '@inertiajs/react';
import LockResetIcon from '@mui/icons-material/LockReset';
import SaveIcon from '@mui/icons-material/Save';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import type { FormEvent } from 'react';

import { t, useT } from '@/i18n';
import TwoFactorSection from '@/components/account/TwoFactorSection';
import type { TwoFactorState } from '@/components/account/TwoFactorSection';
import StaffLayout from '@/layouts/StaffLayout';
import type { Shop } from '@/types';
import type { Account as AccountType } from '@/types/accounts';

interface Props {
    user: AccountType;
    shop: Shop | null;
    two_factor?: TwoFactorState;
}

export default function Account({ user, shop, two_factor }: Props) {
    useT();
    const profile = useForm({ name: user.name, email: user.email, current_password: '' });
    const password = useForm({ current_password: '', password: '', password_confirmation: '' });

    const emailChanged = profile.data.email.trim().toLowerCase() !== user.email.toLowerCase();

    const saveProfile = (event: FormEvent) => {
        event.preventDefault();
        profile.put('/staff/account', {
            preserveScroll: true,
            onFinish: () => profile.reset('current_password'),
        });
    };

    const savePassword = (event: FormEvent) => {
        event.preventDefault();
        password.put('/staff/account/password', {
            preserveScroll: true,
            onSuccess: () => password.reset(),
            onError: () => password.reset('current_password', 'password', 'password_confirmation'),
        });
    };

    return (
        <StaffLayout shopName={shop?.name ?? t('admin.title')}>
            <Head title={t('account.title')} />

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    {t('account.title')}
                </Typography>
                <Stack direction="row" spacing={1} alignItems="center" sx={{ mt: 0.5 }}>
                    <Typography variant="body2" color="text.secondary">
                        {shop ? t('account.works_at', { shop: shop.name }) : t('account.no_shop')}
                    </Typography>
                    {shop && (
                        <Chip
                            size="small"
                            label={user.role === 'owner' ? t('team.role.owner') : t('team.role.staff')}
                        />
                    )}
                    {user.super_admin && <Chip size="small" color="secondary" label={t('account.platform_admin')} />}
                </Stack>
            </Box>

            <Box
                sx={{
                    display: 'grid',
                    gap: 3,
                    gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'repeat(2, minmax(0, 1fr))' },
                    alignItems: 'start',
                    maxWidth: 960,
                }}
            >
                <Card>
                    <CardContent>
                        <Stack component="form" onSubmit={saveProfile} spacing={2}>
                            <Typography variant="h6" component="h2">
                                {t('account.details')}
                            </Typography>
                            <TextField
                                label={t('common.name')}
                                autoComplete="name"
                                value={profile.data.name}
                                onChange={(e) => profile.setData('name', e.target.value)}
                                error={Boolean(profile.errors.name)}
                                helperText={profile.errors.name}
                                required
                            />
                            <TextField
                                label={t('common.email')}
                                type="email"
                                autoComplete="email"
                                value={profile.data.email}
                                onChange={(e) => profile.setData('email', e.target.value)}
                                error={Boolean(profile.errors.email)}
                                helperText={profile.errors.email ?? t('account.email_hint')}
                                required
                            />
                            {(emailChanged || profile.errors.current_password) && (
                                <TextField
                                    label={t('account.current_password')}
                                    type="password"
                                    autoComplete="current-password"
                                    value={profile.data.current_password}
                                    onChange={(e) => profile.setData('current_password', e.target.value)}
                                    error={Boolean(profile.errors.current_password)}
                                    helperText={profile.errors.current_password ?? t('account.current_password_hint')}
                                    required
                                />
                            )}
                            <Box>
                                <Button
                                    type="submit"
                                    variant="contained"
                                    startIcon={<SaveIcon />}
                                    disabled={profile.processing}
                                >
                                    {t('account.save_details')}
                                </Button>
                            </Box>
                        </Stack>
                    </CardContent>
                </Card>

                <Card>
                    <CardContent>
                        <Stack component="form" onSubmit={savePassword} spacing={2}>
                            <Box>
                                <Typography variant="h6" component="h2">
                                    {t('common.password')}
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    {t('account.password_hint')}
                                </Typography>
                            </Box>
                            <TextField
                                label={t('account.current_password')}
                                type="password"
                                autoComplete="current-password"
                                value={password.data.current_password}
                                onChange={(e) => password.setData('current_password', e.target.value)}
                                error={Boolean(password.errors.current_password)}
                                helperText={password.errors.current_password}
                                required
                            />
                            <TextField
                                label={t('team.new_password')}
                                type="password"
                                autoComplete="new-password"
                                value={password.data.password}
                                onChange={(e) => password.setData('password', e.target.value)}
                                error={Boolean(password.errors.password)}
                                helperText={password.errors.password ?? t('signup.password_help')}
                                required
                            />
                            <TextField
                                label={t('team.repeat_password')}
                                type="password"
                                autoComplete="new-password"
                                value={password.data.password_confirmation}
                                onChange={(e) => password.setData('password_confirmation', e.target.value)}
                                required
                            />
                            <Box>
                                <Button
                                    type="submit"
                                    variant="contained"
                                    startIcon={<LockResetIcon />}
                                    disabled={password.processing}
                                >
                                    {t('account.change_password')}
                                </Button>
                            </Box>
                        </Stack>
                    </CardContent>
                </Card>
                {two_factor && <TwoFactorSection state={two_factor} />}
            </Box>
        </StaffLayout>
    );
}
