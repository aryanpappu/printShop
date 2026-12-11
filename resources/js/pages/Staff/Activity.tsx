import { Head, router } from '@inertiajs/react';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import MenuItem from '@mui/material/MenuItem';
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
import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';

import StaffLayout from '@/layouts/StaffLayout';
import { shopDateTime } from '@/lib/dates';
import type { Shop } from '@/types';
import type { Paginator } from '@/types/reports';

interface Entry {
    id: number;
    shop_id: number | null;
    shop_name: string | null;
    user_id: number | null;
    user_name: string | null;
    action: string;
    subject_type: string | null;
    subject_id: string | null;
    details: Record<string, unknown> | null;
    ip: string | null;
    created_at: string;
}

interface Option {
    id: number;
    name: string;
}

interface Filters {
    from: string;
    to: string;
    group: string;
    user: string;
    shop: string;
}

interface Props {
    entries: Paginator<Entry>;
    filters: Filters;
    groups: string[];
    members: Option[];
    admin: boolean;
    shop?: Shop;
    shops?: Option[];
}

const groupLabels: Record<string, string> = {
    order: 'Orders',
    settings: 'Settings & prices',
    service: 'Services',
    expense: 'Expenses',
    team: 'Team',
    account: 'Accounts',
    two_factor: 'Two-step sign-in',
    auth: 'Sign-ins',
    shop: 'Shops',
};

const actionLabels: Record<string, string> = {
    'order.status': 'Changed an order’s status',
    'order.payment': 'Changed an order’s payment',
    'order.counter': 'Entered a counter order',
    'settings.prices': 'Changed prices',
    'settings.updated': 'Changed shop settings',
    'settings.discounts': 'Changed discounts',
    'service.created': 'Added a service',
    'service.updated': 'Changed a service',
    'service.deleted': 'Removed a service',
    'expense.created': 'Recorded an expense',
    'expense.deleted': 'Deleted an expense',
    'team.added': 'Added a team member',
    'team.updated': 'Changed a team member',
    'team.removed': 'Removed a team member',
    'team.password_reset': 'Reset a team member’s password',
    'account.updated': 'Changed account details',
    'account.password': 'Changed their password',
    'two_factor.enabled': 'Turned on two-step sign-in',
    'two_factor.disabled': 'Turned off two-step sign-in',
    'two_factor.reset_by_admin': 'Turned off a member’s two-step sign-in',
    'two_factor.recovery_codes': 'Made new recovery codes',
    'two_factor.recovery_used': 'Signed in with a recovery code',
    'auth.login': 'Signed in',
    'auth.login_failed': 'Failed sign-in',
    'auth.two_factor_failed': 'Wrong two-step code',
    'shop.signup': 'Signed up a new shop',
    'shop.approved': 'Approved a shop',
    'shop.suspended': 'Suspended a shop',
    'shop.online_orders': 'Switched online orders',
};

function show(value: unknown): string {
    if (value === null || value === undefined) return '—';
    if (typeof value === 'string') return value;
    if (typeof value === 'number' || typeof value === 'boolean') return String(value);
    return JSON.stringify(value);
}

/** The details as short "key: value" pieces; a change reads "from → to". */
function describe(details: Record<string, unknown> | null): string {
    if (!details) return '';
    return Object.entries(details)
        .map(([key, value]) => {
            const label = key.replaceAll('_', ' ');
            if (value && typeof value === 'object' && !Array.isArray(value) && 'from' in value && 'to' in value) {
                const change = value as { from: unknown; to: unknown };
                return `${label}: ${show(change.from)} → ${show(change.to)}`;
            }
            return `${label}: ${show(value)}`;
        })
        .join(' · ');
}

function query(filters: Filters, page?: number): Record<string, string> {
    const params: Record<string, string> = {};
    for (const [key, value] of Object.entries(filters)) {
        if (value) params[key] = value;
    }
    if (page && page > 1) params.page = String(page);
    return params;
}

export default function Activity({ entries, filters, groups, members, admin, shop, shops = [] }: Props) {
    const [form, setForm] = useState<Filters>(filters);
    useEffect(() => setForm(filters), [filters]);

    const path = admin ? '/admin/activity' : '/staff/activity';
    const visit = (next: Filters, page?: number) =>
        router.get(path, query(next, page), { preserveState: true, preserveScroll: page !== undefined });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        visit(form);
    };

    return (
        <StaffLayout shopName={shop?.name ?? 'All shops'}>
            <Head title="Activity" />

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    Activity
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    {admin
                        ? 'What happened across every shop: sign-ins, changes and approvals.'
                        : 'Who changed what in your shop. Kept for a year.'}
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
                            gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr', lg: 'repeat(5, minmax(0, 1fr)) auto' },
                            alignItems: 'center',
                        }}
                    >
                        <TextField
                            type="date"
                            size="small"
                            label="From"
                            value={form.from}
                            onChange={(e) => setForm({ ...form, from: e.target.value })}
                            slotProps={{ inputLabel: { shrink: true } }}
                        />
                        <TextField
                            type="date"
                            size="small"
                            label="To"
                            value={form.to}
                            onChange={(e) => setForm({ ...form, to: e.target.value })}
                            slotProps={{ inputLabel: { shrink: true } }}
                        />
                        <TextField
                            select
                            size="small"
                            label="What"
                            value={form.group}
                            onChange={(e) => setForm({ ...form, group: e.target.value })}
                        >
                            <MenuItem value="">Everything</MenuItem>
                            {groups.map((group) => (
                                <MenuItem key={group} value={group}>
                                    {groupLabels[group] ?? group}
                                </MenuItem>
                            ))}
                        </TextField>
                        {admin ? (
                            <TextField
                                select
                                size="small"
                                label="Shop"
                                value={form.shop}
                                onChange={(e) => setForm({ ...form, shop: e.target.value })}
                            >
                                <MenuItem value="">All shops</MenuItem>
                                {shops.map((s) => (
                                    <MenuItem key={s.id} value={String(s.id)}>
                                        {s.name}
                                    </MenuItem>
                                ))}
                            </TextField>
                        ) : (
                            <TextField
                                select
                                size="small"
                                label="Who"
                                value={form.user}
                                onChange={(e) => setForm({ ...form, user: e.target.value })}
                            >
                                <MenuItem value="">Anyone</MenuItem>
                                {members.map((m) => (
                                    <MenuItem key={m.id} value={String(m.id)}>
                                        {m.name}
                                    </MenuItem>
                                ))}
                            </TextField>
                        )}
                        <Box sx={{ display: { xs: 'none', lg: 'block' } }} />
                        <Button type="submit" variant="contained">
                            Show
                        </Button>
                    </Box>
                </CardContent>
            </Card>

            {entries.data.length === 0 ? (
                <Typography variant="body2" color="text.disabled">
                    Nothing recorded in these days.
                </Typography>
            ) : (
                <TableContainer component={Paper} variant="outlined">
                    <Table size="small" sx={{ minWidth: 640 }}>
                        <TableHead>
                            <TableRow>
                                <TableCell>When</TableCell>
                                <TableCell>Who</TableCell>
                                {admin && <TableCell>Shop</TableCell>}
                                <TableCell>What</TableCell>
                                <TableCell>Network</TableCell>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {entries.data.map((entry) => (
                                <TableRow key={entry.id} sx={{ '&:last-child td': { borderBottom: 0 } }}>
                                    <TableCell sx={{ whiteSpace: 'nowrap', color: 'text.secondary' }}>
                                        {shopDateTime(entry.created_at)}
                                    </TableCell>
                                    <TableCell>{entry.user_name ?? '—'}</TableCell>
                                    {admin && <TableCell>{entry.shop_name ?? '—'}</TableCell>}
                                    <TableCell>
                                        <Typography
                                            variant="body2"
                                            sx={{
                                                fontWeight: 600,
                                                color: entry.action.endsWith('failed') ? 'error.main' : 'text.primary',
                                            }}
                                        >
                                            {actionLabels[entry.action] ?? entry.action}
                                        </Typography>
                                        {entry.details && (
                                            <Typography
                                                variant="caption"
                                                color="text.secondary"
                                                component="p"
                                                sx={{ wordBreak: 'break-word' }}
                                            >
                                                {describe(entry.details)}
                                            </Typography>
                                        )}
                                    </TableCell>
                                    <TableCell sx={{ fontFamily: 'monospace', fontSize: 12, color: 'text.secondary' }}>
                                        {entry.ip ?? ''}
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </TableContainer>
            )}

            {entries.last_page > 1 && (
                <Stack sx={{ mt: 2.5, alignItems: 'center' }}>
                    <Pagination
                        count={entries.last_page}
                        page={entries.current_page}
                        onChange={(_, page) => visit(filters, page)}
                        color="primary"
                        shape="rounded"
                    />
                </Stack>
            )}
        </StaffLayout>
    );
}
