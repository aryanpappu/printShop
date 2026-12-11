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
        <StaffLayout shopName={shop?.name ?? 'Chhapo admin'}>
            <Head title="Your account" />

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    Your account
                </Typography>
                <Stack direction="row" spacing={1} alignItems="center" sx={{ mt: 0.5 }}>
                    <Typography variant="body2" color="text.secondary">
                        {shop ? `You work at ${shop.name}.` : 'Your account isn’t linked to a shop.'}
                    </Typography>
                    {shop && <Chip size="small" label={user.role === 'owner' ? 'Owner' : 'Staff'} />}
                    {user.super_admin && <Chip size="small" color="secondary" label="Platform admin" />}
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
                                Details
                            </Typography>
                            <TextField
                                label="Name"
                                autoComplete="name"
                                value={profile.data.name}
                                onChange={(e) => profile.setData('name', e.target.value)}
                                error={Boolean(profile.errors.name)}
                                helperText={profile.errors.name}
                                required
                            />
                            <TextField
                                label="Email"
                                type="email"
                                autoComplete="email"
                                value={profile.data.email}
                                onChange={(e) => profile.setData('email', e.target.value)}
                                error={Boolean(profile.errors.email)}
                                helperText={profile.errors.email ?? 'You log in with this address.'}
                                required
                            />
                            {(emailChanged || profile.errors.current_password) && (
                                <TextField
                                    label="Current password"
                                    type="password"
                                    autoComplete="current-password"
                                    value={profile.data.current_password}
                                    onChange={(e) => profile.setData('current_password', e.target.value)}
                                    error={Boolean(profile.errors.current_password)}
                                    helperText={
                                        profile.errors.current_password ?? 'Needed to change the email you log in with.'
                                    }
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
                                    Save details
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
                                    Password
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    Changing it logs you out on your other devices.
                                </Typography>
                            </Box>
                            <TextField
                                label="Current password"
                                type="password"
                                autoComplete="current-password"
                                value={password.data.current_password}
                                onChange={(e) => password.setData('current_password', e.target.value)}
                                error={Boolean(password.errors.current_password)}
                                helperText={password.errors.current_password}
                                required
                            />
                            <TextField
                                label="New password"
                                type="password"
                                autoComplete="new-password"
                                value={password.data.password}
                                onChange={(e) => password.setData('password', e.target.value)}
                                error={Boolean(password.errors.password)}
                                helperText={password.errors.password ?? 'At least 8 characters.'}
                                required
                            />
                            <TextField
                                label="Repeat new password"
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
                                    Change password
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
