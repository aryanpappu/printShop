import { Head, router } from '@inertiajs/react';
import SearchIcon from '@mui/icons-material/Search';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CardContent from '@mui/material/CardContent';
import InputAdornment from '@mui/material/InputAdornment';
import MenuItem from '@mui/material/MenuItem';
import MuiLink from '@mui/material/Link';
import Pagination from '@mui/material/Pagination';
import Paper from '@mui/material/Paper';
import Stack from '@mui/material/Stack';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useEffect, useRef, useState } from 'react';
import type { FormEvent, MouseEvent } from 'react';

import { t, useT } from '@/i18n';
import StatusPill from '@/components/StatusPill';
import StaffLayout from '@/layouts/StaffLayout';
import { FOCUS_SEARCH_KEY } from '@/lib/counter';
import { shopDateTime } from '@/lib/dates';
import { npr, statusLabels } from '@/lib/format';
import type { Order, OrderStatus, Shop } from '@/types';
import type { Paginator } from '@/types/reports';

interface Filters {
    q: string;
    status: string;
    from: string;
    to: string;
}

interface Props {
    shop: Shop;
    orders: Paginator<Order>;
    filters: Filters;
}

const statuses: OrderStatus[] = ['PENDING', 'PRINTING', 'READY', 'COLLECTED', 'CANCELLED'];

// Only send filters that are set, so URLs stay short.
function query(filters: Filters, page?: number): Record<string, string> {
    const params: Record<string, string> = {};
    for (const [key, value] of Object.entries(filters)) {
        if (value) params[key] = value;
    }
    if (page && page > 1) params.page = String(page);
    return params;
}

export default function OrdersIndex({ shop, orders, filters }: Props) {
    useT();
    const [form, setForm] = useState<Filters>(filters);
    const search = useRef<HTMLInputElement>(null);

    useEffect(() => setForm(filters), [filters]);

    // The queue's "/" shortcut lands here with the search box ready to type in.
    useEffect(() => {
        if (sessionStorage.getItem(FOCUS_SEARCH_KEY)) {
            sessionStorage.removeItem(FOCUS_SEARCH_KEY);
            search.current?.focus();
        }
    }, []);

    const visit = (next: Filters, page?: number) => {
        router.get('/staff/orders', query(next, page), { preserveState: true, preserveScroll: page === undefined });
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        visit(form);
    };

    const filtered = Object.values(filters).some(Boolean);

    return (
        <StaffLayout shopName={shop.name}>
            <Head title={t('nav.orders')} />

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    {t('nav.orders')}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    {orders.total === 0
                        ? filtered
                            ? t('orders.none_match')
                            : t('orders.none_yet')
                        : t('orders.showing', { from: orders.from ?? 0, to: orders.to ?? 0, count: orders.total })}
                </Typography>
            </Box>

            <Card variant="outlined" sx={{ mb: 2.5 }}>
                <CardContent>
                    <Box
                        component="form"
                        onSubmit={submit}
                        sx={{
                            display: 'grid',
                            gap: 1.5,
                            gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr', lg: '2fr 1fr 1fr 1fr auto' },
                            alignItems: 'center',
                        }}
                    >
                        <TextField
                            label={t('common.search')}
                            placeholder={t('orders.search_hint')}
                            inputRef={search}
                            size="small"
                            value={form.q}
                            onChange={(e) => setForm({ ...form, q: e.target.value })}
                            slotProps={{
                                input: {
                                    startAdornment: (
                                        <InputAdornment position="start">
                                            <SearchIcon fontSize="small" />
                                        </InputAdornment>
                                    ),
                                },
                            }}
                        />
                        <TextField
                            select
                            label={t('common.status')}
                            size="small"
                            value={form.status}
                            onChange={(e) => {
                                const next = { ...form, status: e.target.value };
                                setForm(next);
                                visit(next);
                            }}
                        >
                            <MenuItem value="">{t('orders.any_status')}</MenuItem>
                            {statuses.map((status) => (
                                <MenuItem key={status} value={status}>
                                    {statusLabels[status]}
                                </MenuItem>
                            ))}
                        </TextField>
                        <TextField
                            label={t('orders.placed_from')}
                            type="date"
                            size="small"
                            value={form.from}
                            onChange={(e) => setForm({ ...form, from: e.target.value })}
                            slotProps={{ inputLabel: { shrink: true } }}
                        />
                        <TextField
                            label={t('orders.placed_to')}
                            type="date"
                            size="small"
                            value={form.to}
                            onChange={(e) => setForm({ ...form, to: e.target.value })}
                            slotProps={{ inputLabel: { shrink: true } }}
                        />
                        <Stack direction="row" spacing={1}>
                            <Button type="submit" variant="contained">
                                {t('common.search')}
                            </Button>
                            {filtered && (
                                <Button color="inherit" onClick={() => visit({ q: '', status: '', from: '', to: '' })}>
                                    {t('common.clear')}
                                </Button>
                            )}
                        </Stack>
                    </Box>
                </CardContent>
            </Card>

            {orders.data.length > 0 && (
                <TableContainer component={Paper} variant="outlined">
                    <Table size="small" sx={{ minWidth: 720 }}>
                        <TableHead>
                            <TableRow>
                                <TableCell>{t('common.code')}</TableCell>
                                <TableCell>{t('common.customer')}</TableCell>
                                <TableCell>{t('common.phone')}</TableCell>
                                <TableCell>{t('orders.placed')}</TableCell>
                                <TableCell>{t('common.status')}</TableCell>
                                <TableCell align="right">{t('common.total')}</TableCell>
                                <TableCell align="right">{t('common.payment')}</TableCell>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {orders.data.map((order) => (
                                <TableRow
                                    key={order.id}
                                    hover
                                    onClick={() => router.visit(`/staff/orders/${order.id}`)}
                                    sx={{ cursor: 'pointer', '&:last-child td': { borderBottom: 0 } }}
                                >
                                    <TableCell>
                                        <MuiLink
                                            href={`/staff/orders/${order.id}`}
                                            onClick={(e: MouseEvent) => {
                                                e.preventDefault();
                                                e.stopPropagation();
                                                router.visit(`/staff/orders/${order.id}`);
                                            }}
                                            sx={{ fontFamily: 'monospace', fontWeight: 700, letterSpacing: '0.05em' }}
                                        >
                                            {order.code}
                                        </MuiLink>
                                        {order.source === 'counter' && (
                                            <Chip
                                                size="small"
                                                label={t('common.counter')}
                                                variant="outlined"
                                                sx={{ ml: 1 }}
                                            />
                                        )}
                                    </TableCell>
                                    <TableCell>{order.customer_name}</TableCell>
                                    <TableCell sx={{ color: 'text.secondary' }}>
                                        {order.customer_phone || '—'}
                                    </TableCell>
                                    <TableCell sx={{ color: 'text.secondary', whiteSpace: 'nowrap' }}>
                                        {shopDateTime(order.created_at)}
                                    </TableCell>
                                    <TableCell>
                                        <StatusPill status={order.status} />
                                    </TableCell>
                                    <TableCell align="right">{npr(order.total_paisa)}</TableCell>
                                    <TableCell
                                        align="right"
                                        sx={{
                                            fontWeight: 600,
                                            color: order.payment_status === 'PAID' ? 'success.main' : 'error.main',
                                        }}
                                    >
                                        {order.payment_status === 'PAID' ? t('common.paid') : t('common.unpaid')}
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </TableContainer>
            )}

            {orders.last_page > 1 && (
                <Stack sx={{ mt: 2.5, alignItems: 'center' }}>
                    <Pagination
                        count={orders.last_page}
                        page={orders.current_page}
                        onChange={(_, page) => visit(filters, page)}
                        color="primary"
                        shape="rounded"
                    />
                </Stack>
            )}
        </StaffLayout>
    );
}
