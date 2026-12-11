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
        <StaffLayout shopName="Chhapo admin">
            <Head title="Shops" />

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    Shops
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    Every print shop on Chhapo. Pause a shop to stop new online orders; its queue keeps working.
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
                            <Typography color="text.secondary">No shops yet. Open the first one.</Typography>
                        </CardContent>
                    ) : (
                        <TableContainer>
                            <Table size="small">
                                <TableHead>
                                    <TableRow>
                                        <TableCell>Shop</TableCell>
                                        <TableCell align="right">Open orders</TableCell>
                                        <TableCell align="right">All orders</TableCell>
                                        <TableCell align="right">Team</TableCell>
                                        <TableCell align="center">Taking orders</TableCell>
                                        <TableCell align="center">Status</TableCell>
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
                                                        <Tooltip title="Open the order page">
                                                            <IconButton
                                                                size="small"
                                                                href={shop.order_url ?? `${origin}/s/${shop.slug}`}
                                                                target="_blank"
                                                                rel="noopener"
                                                                aria-label={`Open ${shop.name}'s order page`}
                                                            >
                                                                <OpenInNewIcon fontSize="inherit" />
                                                            </IconButton>
                                                        </Tooltip>
                                                    </Stack>
                                                </TableCell>
                                                <TableCell align="right">{shop.open_orders_count}</TableCell>
                                                <TableCell align="right">{shop.orders_count}</TableCell>
                                                <TableCell align="right">{shop.members_count}</TableCell>
                                                <TableCell align="center">
                                                    <Switch
                                                        checked={accepting}
                                                        onChange={(e) => setAccepting(shop, e.target.checked)}
                                                        slotProps={{
                                                            input: {
                                                                'aria-label': `${shop.name} is taking online orders`,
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
                                    Open a shop
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    The shop starts with the default price list, which its owner can change.
                                </Typography>
                            </Box>

                            {errorList.length > 0 && (
                                <Alert severity="error">
                                    <AlertTitle>Please fix the following</AlertTitle>
                                    <Box component="ul" sx={{ m: 0, pl: 2.5 }}>
                                        {errorList.map((error) => (
                                            <li key={error}>{error}</li>
                                        ))}
                                    </Box>
                                </Alert>
                            )}

                            <TextField
                                label="Shop name"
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
                                label="Web address"
                                value={form.data.slug}
                                onChange={(e) => form.setData('slug', e.target.value.toLowerCase())}
                                error={Boolean(form.errors.slug)}
                                helperText="Lowercase letters, numbers and dashes."
                                required
                                slotProps={{
                                    input: { startAdornment: <InputAdornment position="start">/s/</InputAdornment> },
                                }}
                            />
                            <TextField
                                label="Address"
                                value={form.data.address}
                                onChange={(e) => form.setData('address', e.target.value)}
                                error={Boolean(form.errors.address)}
                            />
                            <TextField
                                label="Phone"
                                value={form.data.phone}
                                onChange={(e) => form.setData('phone', e.target.value)}
                                error={Boolean(form.errors.phone)}
                            />

                            <Divider textAlign="left">
                                <Typography variant="caption" color="text.secondary">
                                    First owner
                                </Typography>
                            </Divider>

                            <TextField
                                label="Owner's name"
                                value={form.data.owner_name}
                                onChange={(e) => form.setData('owner_name', e.target.value)}
                                error={Boolean(form.errors.owner_name)}
                                required
                            />
                            <TextField
                                label="Owner's email"
                                type="email"
                                autoComplete="off"
                                value={form.data.owner_email}
                                onChange={(e) => form.setData('owner_email', e.target.value)}
                                error={Boolean(form.errors.owner_email)}
                                required
                            />
                            <TextField
                                label="Owner's starting password"
                                type="password"
                                autoComplete="new-password"
                                value={form.data.owner_password}
                                onChange={(e) => form.setData('owner_password', e.target.value)}
                                error={Boolean(form.errors.owner_password)}
                                helperText="At least 8 characters. They can change it from their Account page."
                                required
                            />
                            <Button
                                type="submit"
                                variant="contained"
                                startIcon={<AddBusinessIcon />}
                                disabled={form.processing}
                            >
                                Open shop
                            </Button>
                        </Stack>
                    </CardContent>
                </Card>
            </Box>
            <PlatformTools />
        </StaffLayout>
    );
}
