import { Head, router, useForm } from '@inertiajs/react';
import AddBusinessIcon from '@mui/icons-material/AddBusiness';
import OpenInNewIcon from '@mui/icons-material/OpenInNew';
import Alert from '@mui/material/Alert';
import AlertTitle from '@mui/material/AlertTitle';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Divider from '@mui/material/Divider';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import TextField from '@mui/material/TextField';
import Tooltip from '@mui/material/Tooltip';
import Typography from '@mui/material/Typography';
import type { FormEvent } from 'react';

import { formatNumber, t, useT } from '@/i18n';
import { PlatformTools, ShopStatusControl } from '@/components/admin/ShopStatusActions';
import StaffLayout from '@/layouts/StaffLayout';
import type { ShopSummary } from '@/types/accounts';

interface Props {
    shops: ShopSummary[];
}

const slugify = (name: string) =>
    name
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, '-')
        .replace(/^-+|-+$/g, '')
        .slice(0, 60);

export default function Shops({ shops }: Props) {
    useT();
    const form = useForm({
        name: '',
        slug: '',
        address: '',
        phone: '',
        owner_name: '',
        owner_email: '',
        owner_password: '',
    });
    const errorList = Object.values(form.errors);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/admin/shops', { preserveScroll: true, onSuccess: () => form.reset() });
    };

    const setAccepting = (shop: ShopSummary, accepting: boolean) => {
        router.patch(`/admin/shops/${shop.slug}`, { accepting_orders: accepting }, { preserveScroll: true });
    };

    const origin = typeof window === 'undefined' ? '' : window.location.origin;

    return (
        <StaffLayout shopName={t('admin.title')}>
            <Head title={t('admin.shops')} />

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    {t('admin.shops')}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    {t('admin.lead')}
                </Typography>
            </Box>

            <Box
                sx={{
                    display: 'grid',
                    gap: 3,
                    gridTemplateColumns: { xs: 'minmax(0, 1fr)', lg: 'minmax(0, 1fr) 380px' },
                    alignItems: 'start',
                }}
            >
                <Card>
                    {shops.length === 0 ? (
                        <CardContent>
                            <Typography color="text.secondary">{t('admin.none')}</Typography>
                        </CardContent>
                    ) : (
                        <TableContainer>
                            <Table size="small">
                                <TableHead>
                                    <TableRow>
                                        <TableCell>{t('activity.shop')}</TableCell>
                                        <TableCell align="right">{t('admin.open_orders')}</TableCell>
                                        <TableCell align="right">{t('order_show.all_orders')}</TableCell>
                                        <TableCell align="right">{t('nav.team')}</TableCell>
                                        <TableCell align="center">{t('admin.taking')}</TableCell>
                                        <TableCell align="center">{t('common.status')}</TableCell>
                                    </TableRow>
                                </TableHead>
                                <TableBody>
                                    {shops.map((shop) => {
                                        const accepting = shop.accepting_orders !== false;
                                        return (
                                            <TableRow key={shop.id} hover>
                                                <TableCell>
                                                    <Stack direction="row" spacing={0.5} alignItems="center">
                                                        <Box>
                                                            <Typography variant="body2" sx={{ fontWeight: 600 }}>
                                                                {shop.name}
                                                            </Typography>
                                                            <Typography variant="caption" color="text.secondary">
                                                                /s/{shop.slug}
                                                                {shop.phone && ` · ${shop.phone}`}
                                                            </Typography>
                                                        </Box>
                                                        <Tooltip title={t('admin.open_page')}>
                                                            <IconButton
                                                                size="small"
                                                                href={shop.order_url ?? `${origin}/s/${shop.slug}`}
                                                                target="_blank"
                                                                rel="noopener"
                                                                aria-label={t('admin.open_named', { name: shop.name })}
                                                            >
                                                                <OpenInNewIcon fontSize="inherit" />
                                                            </IconButton>
                                                        </Tooltip>
                                                    </Stack>
                                                </TableCell>
                                                <TableCell align="right">
                                                    {formatNumber(shop.open_orders_count)}
                                                </TableCell>
                                                <TableCell align="right">{formatNumber(shop.orders_count)}</TableCell>
                                                <TableCell align="right">{formatNumber(shop.members_count)}</TableCell>
                                                <TableCell align="center">
                                                    <Switch
                                                        checked={accepting}
                                                        onChange={(e) => setAccepting(shop, e.target.checked)}
                                                        slotProps={{
                                                            input: {
                                                                'aria-label': t('admin.taking_named', {
                                                                    name: shop.name,
                                                                }),
                                                            },
                                                        }}
                                                    />
                                                </TableCell>
                                                <TableCell align="center">
                                                    <ShopStatusControl shop={shop} />
                                                </TableCell>
                                            </TableRow>
                                        );
                                    })}
                                </TableBody>
                            </Table>
                        </TableContainer>
                    )}
                </Card>

                <Card>
                    <CardContent>
                        <Stack component="form" onSubmit={submit} spacing={2}>
                            <Box>
                                <Typography variant="h6" component="h2">
                                    {t('admin.open_title')}
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    {t('admin.open_hint')}
                                </Typography>
                            </Box>

                            {errorList.length > 0 && (
                                <Alert severity="error">
                                    <AlertTitle>{t('settings.fix')}</AlertTitle>
                                    <Box component="ul" sx={{ m: 0, pl: 2.5 }}>
                                        {errorList.map((error) => (
                                            <li key={error}>{error}</li>
                                        ))}
                                    </Box>
                                </Alert>
                            )}

                            <TextField
                                label={t('signup.shop_name')}
                                value={form.data.name}
                                onChange={(e) => {
                                    const wasAuto = form.data.slug === slugify(form.data.name);
                                    form.setData((data) => ({
                                        ...data,
                                        name: e.target.value,
                                        slug: wasAuto ? slugify(e.target.value) : data.slug,
                                    }));
                                }}
                                error={Boolean(form.errors.name)}
                                required
                            />
                            <TextField
                                label={t('signup.web_address')}
                                value={form.data.slug}
                                onChange={(e) => form.setData('slug', e.target.value.toLowerCase())}
                                error={Boolean(form.errors.slug)}
                                helperText={t('admin.slug_hint')}
                                required
                                slotProps={{
                                    input: { startAdornment: <InputAdornment position="start">/s/</InputAdornment> },
                                }}
                            />
                            <TextField
                                label={t('signup.address')}
                                value={form.data.address}
                                onChange={(e) => form.setData('address', e.target.value)}
                                error={Boolean(form.errors.address)}
                            />
                            <TextField
                                label={t('common.phone')}
                                value={form.data.phone}
                                onChange={(e) => form.setData('phone', e.target.value)}
                                error={Boolean(form.errors.phone)}
                            />

                            <Divider textAlign="left">
                                <Typography variant="caption" color="text.secondary">
                                    {t('admin.first_owner')}
                                </Typography>
                            </Divider>

                            <TextField
                                label={t('admin.owner_name')}
                                value={form.data.owner_name}
                                onChange={(e) => form.setData('owner_name', e.target.value)}
                                error={Boolean(form.errors.owner_name)}
                                required
                            />
                            <TextField
                                label={t('admin.owner_email')}
                                type="email"
                                autoComplete="off"
                                value={form.data.owner_email}
                                onChange={(e) => form.setData('owner_email', e.target.value)}
                                error={Boolean(form.errors.owner_email)}
                                required
                            />
                            <TextField
                                label={t('admin.owner_password')}
                                type="password"
                                autoComplete="new-password"
                                value={form.data.owner_password}
                                onChange={(e) => form.setData('owner_password', e.target.value)}
                                error={Boolean(form.errors.owner_password)}
                                helperText={t('admin.password_hint')}
                                required
                            />
                            <Button
                                type="submit"
                                variant="contained"
                                startIcon={<AddBusinessIcon />}
                                disabled={form.processing}
                            >
                                {t('admin.open')}
                            </Button>
                        </Stack>
                    </CardContent>
                </Card>
            </Box>
            <PlatformTools />
        </StaffLayout>
    );
}
