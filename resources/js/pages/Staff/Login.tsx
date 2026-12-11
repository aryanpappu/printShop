import { Head, Link, useForm, usePage } from '@inertiajs/react';
import LockOutlinedIcon from '@mui/icons-material/LockOutlined';
import Box from '@mui/material/Box';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Checkbox from '@mui/material/Checkbox';
import Divider from '@mui/material/Divider';
import FormControlLabel from '@mui/material/FormControlLabel';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import type { FormEvent } from 'react';

import PublicLayout from '@/layouts/PublicLayout';

interface DemoLogin {
    label: string;
    email: string;
    password: string;
}

export default function Login({
    demo_logins,
    signup_enabled = false,
}: {
    demo_logins: DemoLogin[] | null;
    signup_enabled?: boolean;
}) {
    const { flash } = usePage();
    const status = typeof flash?.status === 'string' ? flash.status : null;
    const form = useForm({ email: '', password: '', remember: false });
    const [signingIn, setSigningIn] = useState<string | null>(null);

    // Signs in with a demo login through the same form, so a refusal (such as
    // the rate limit) shows under the email field.
    const signInAs = (login: DemoLogin) => {
        setSigningIn(login.email);
        form.transform(() => ({ email: login.email, password: login.password, remember: false }));
        form.post('/login', {
            onFinish: () => {
                form.transform((data) => data);
                setSigningIn(null);
            },
        });
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    };

    return (
        <PublicLayout title="Staff login">
            <Head title="Staff login" />
            <Card sx={{ mx: 'auto', mt: { xs: 2, sm: 4 }, maxWidth: 400, borderRadius: 4 }}>
                <CardContent sx={{ p: { xs: 3, sm: 4 } }}>
                    <Stack component="form" onSubmit={submit} spacing={2.5}>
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
                                <LockOutlinedIcon fontSize="small" />
                            </Box>
                            <Box>
                                <Typography component="h1" variant="h6" sx={{ fontWeight: 700, lineHeight: 1.2 }}>
                                    Shop staff login
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    See and manage your print queue.
                                </Typography>
                            </Box>
                        </Stack>
                        {status && (
                            <Alert severity="info" sx={{ borderRadius: 3 }}>
                                {status}
                            </Alert>
                        )}
                        <TextField
                            label="Email"
                            type="email"
                            autoComplete="username"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                            error={Boolean(form.errors.email)}
                            helperText={form.errors.email}
                            required
                            size="medium"
                        />
                        <TextField
                            label="Password"
                            type="password"
                            autoComplete="current-password"
                            value={form.data.password}
                            onChange={(e) => form.setData('password', e.target.value)}
                            error={Boolean(form.errors.password)}
                            helperText={form.errors.password}
                            required
                            size="medium"
                        />
                        <FormControlLabel
                            control={
                                <Checkbox
                                    checked={form.data.remember}
                                    onChange={(e) => form.setData('remember', e.target.checked)}
                                />
                            }
                            label="Keep me logged in"
                            sx={{ '& .MuiFormControlLabel-label': { fontSize: 14 } }}
                        />
                        <Button type="submit" variant="contained" size="large" disabled={form.processing} fullWidth>
                            Log in
                        </Button>
                        {signup_enabled && (
                            <Typography variant="body2" color="text.secondary" align="center">
                                Run a print shop?{' '}
                                <Link href="/signup" style={{ fontWeight: 600 }}>
                                    Put it on Chhapo
                                </Link>
                            </Typography>
                        )}
                        {demo_logins && demo_logins.length > 0 && (
                            <>
                                <Divider>or try the demo</Divider>
                                <Alert severity="info" variant="outlined" sx={{ borderRadius: 3 }}>
                                    This is a demo. Anyone can sign in with these logins, and the demo shop resets every
                                    night.
                                    {demo_logins.map((login) => (
                                        <Typography key={login.email} variant="body2" sx={{ mt: 0.5 }}>
                                            {login.label}: <strong>{login.email}</strong> /{' '}
                                            <strong>{login.password}</strong>
                                        </Typography>
                                    ))}
                                </Alert>
                                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1}>
                                    {demo_logins.map((login) => (
                                        <Button
                                            key={login.email}
                                            variant="outlined"
                                            size="large"
                                            fullWidth
                                            disabled={signingIn !== null || form.processing}
                                            onClick={() => signInAs(login)}
                                        >
                                            Sign in as {login.label.toLowerCase()}
                                        </Button>
                                    ))}
                                </Stack>
                            </>
                        )}
                    </Stack>
                </CardContent>
            </Card>
        </PublicLayout>
    );
}
