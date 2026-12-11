import { Head, useForm } from '@inertiajs/react';
import LockOutlinedIcon from '@mui/icons-material/LockOutlined';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Checkbox from '@mui/material/Checkbox';
import FormControlLabel from '@mui/material/FormControlLabel';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import type { FormEvent } from 'react';

import PublicLayout from '@/layouts/PublicLayout';

export default function Login() {
    const form = useForm({ email: '', password: '', remember: false });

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
                    </Stack>
                </CardContent>
            </Card>
        </PublicLayout>
    );
}
