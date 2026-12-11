import { Head, Link, useForm } from '@inertiajs/react';
import StorefrontIcon from '@mui/icons-material/Storefront';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Checkbox from '@mui/material/Checkbox';
import Divider from '@mui/material/Divider';
import FormControlLabel from '@mui/material/FormControlLabel';
import FormHelperText from '@mui/material/FormHelperText';
import InputAdornment from '@mui/material/InputAdornment';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import type { FormEvent } from 'react';

import PublicLayout from '@/layouts/PublicLayout';

/** "Shree Ganesh Photocopy" → "shree-ganesh-photocopy" */
function slugify(name: string) {
    return name
        .toLowerCase()
        .normalize('NFKD')
        .replace(/[^a-z0-9]+/g, '-')
        .replace(/^-+|-+$/g, '')
        .slice(0, 60);
}

/** A print shop puts itself on Chhapo. It starts pending until Chhapo approves it. */
export default function Signup() {
    const form = useForm({
        shop_name: '',
        slug: '',
        address: '',
        phone: '',
        owner_name: '',
        email: '',
        password: '',
        password_confirmation: '',
        terms: false,
        website: '',
    });
    const [slugEdited, setSlugEdited] = useState(false);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/signup', { onFinish: () => form.reset('password', 'password_confirmation') });
    };

    const origin = typeof window === 'undefined' ? '' : window.location.host;

    return (
        <PublicLayout title="Put your shop on Chhapo">
            <Head title="Put your shop on Chhapo" />
            <Card sx={{ mx: 'auto', mt: { xs: 2, sm: 4 }, maxWidth: 520, borderRadius: 4 }}>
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
                                <StorefrontIcon fontSize="small" />
                            </Box>
                            <Box>
                                <Typography component="h1" variant="h6" sx={{ fontWeight: 700, lineHeight: 1.2 }}>
                                    Put your print shop on Chhapo
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    Customers scan your QR, upload files and pay at the counter.
                                </Typography>
                            </Box>
                        </Stack>

                        <Alert severity="info" sx={{ borderRadius: 3 }}>
                            You can sign in and set your prices straight away. Customers can order once we&apos;ve
                            checked and approved your shop.
                        </Alert>

                        <Typography variant="subtitle2">Your shop</Typography>
                        <TextField
                            label="Shop name"
                            value={form.data.shop_name}
                            onChange={(e) => {
                                form.setData((data) => ({
                                    ...data,
                                    shop_name: e.target.value,
                                    slug: slugEdited ? data.slug : slugify(e.target.value),
                                }));
                            }}
                            error={Boolean(form.errors.shop_name)}
                            helperText={form.errors.shop_name}
                            required
                            slotProps={{ htmlInput: { maxLength: 100 } }}
                        />
                        <TextField
                            label="Web address"
                            value={form.data.slug}
                            onChange={(e) => {
                                setSlugEdited(true);
                                form.setData('slug', e.target.value.toLowerCase());
                            }}
                            error={Boolean(form.errors.slug)}
                            helperText={form.errors.slug ?? 'Lowercase letters, numbers and dashes. Customers see it.'}
                            required
                            slotProps={{
                                input: {
                                    startAdornment: <InputAdornment position="start">{origin}/s/</InputAdornment>,
                                },
                                htmlInput: { maxLength: 60, autoCapitalize: 'none', spellCheck: false },
                            }}
                        />
                        <TextField
                            label="Address"
                            value={form.data.address}
                            onChange={(e) => form.setData('address', e.target.value)}
                            error={Boolean(form.errors.address)}
                            helperText={form.errors.address ?? 'Such as "Bagbazar, Kathmandu"'}
                            required
                            slotProps={{ htmlInput: { maxLength: 255 } }}
                        />
                        <TextField
                            label="Shop phone"
                            type="tel"
                            value={form.data.phone}
                            onChange={(e) => form.setData('phone', e.target.value)}
                            error={Boolean(form.errors.phone)}
                            helperText={form.errors.phone}
                            required
                            slotProps={{ htmlInput: { maxLength: 20, inputMode: 'tel' } }}
                        />

                        <Divider />
                        <Typography variant="subtitle2">Your login</Typography>
                        <TextField
                            label="Your name"
                            value={form.data.owner_name}
                            onChange={(e) => form.setData('owner_name', e.target.value)}
                            error={Boolean(form.errors.owner_name)}
                            helperText={form.errors.owner_name}
                            required
                            autoComplete="name"
                            slotProps={{ htmlInput: { maxLength: 100 } }}
                        />
                        <TextField
                            label="Email"
                            type="email"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                            error={Boolean(form.errors.email)}
                            helperText={form.errors.email}
                            required
                            autoComplete="email"
                        />
                        <TextField
                            label="Password"
                            type="password"
                            value={form.data.password}
                            onChange={(e) => form.setData('password', e.target.value)}
                            error={Boolean(form.errors.password)}
                            helperText={form.errors.password ?? 'At least 8 characters.'}
                            required
                            autoComplete="new-password"
                        />
                        <TextField
                            label="Password again"
                            type="password"
                            value={form.data.password_confirmation}
                            onChange={(e) => form.setData('password_confirmation', e.target.value)}
                            required
                            autoComplete="new-password"
                        />
                        {/* Left empty by people; bots that fill every field are turned away. */}
                        <Box
                            aria-hidden
                            sx={{ position: 'absolute', left: -10000, width: 1, height: 1, overflow: 'hidden' }}
                        >
                            <label>
                                Website
                                <input
                                    type="text"
                                    name="website"
                                    tabIndex={-1}
                                    autoComplete="off"
                                    value={form.data.website}
                                    onChange={(e) => form.setData('website', e.target.value)}
                                />
                            </label>
                        </Box>

                        <Box>
                            <FormControlLabel
                                control={
                                    <Checkbox
                                        checked={form.data.terms}
                                        onChange={(e) => form.setData('terms', e.target.checked)}
                                    />
                                }
                                label="I agree to use Chhapo fairly: only for my own shop's printing, and to keep customers' files private."
                                sx={{ alignItems: 'flex-start', '& .MuiCheckbox-root': { pt: 0.5 } }}
                            />
                            {form.errors.terms && <FormHelperText error>{form.errors.terms}</FormHelperText>}
                        </Box>

                        <Button type="submit" variant="contained" size="large" disabled={form.processing} fullWidth>
                            {form.processing ? 'Creating your shop…' : 'Create my shop'}
                        </Button>
                        <Typography variant="body2" color="text.secondary" align="center">
                            Already on Chhapo? <Link href="/login">Sign in</Link>
                        </Typography>
                    </Stack>
                </CardContent>
            </Card>
        </PublicLayout>
    );
}
