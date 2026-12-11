import { Head, router, useForm } from '@inertiajs/react';
import AddIcon from '@mui/icons-material/Add';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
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

import { t, useT } from '@/i18n';
import StaffLayout from '@/layouts/StaffLayout';
import { parseRupees } from '@/lib/counter';
import { dayLabel } from '@/lib/dates';
import { npr, translatedLabels } from '@/lib/format';
import type { Shop } from '@/types';
import type { Paginator } from '@/types/reports';

type ExpenseCategory = 'paper' | 'toner' | 'electricity' | 'rent' | 'salary' | 'repairs' | 'other';

const expenseLabels = translatedLabels<ExpenseCategory>({
    paper: 'expense.paper',
    toner: 'expense.toner',
    electricity: 'expense.electricity',
    rent: 'expense.rent',
    salary: 'expense.salary',
    repairs: 'expense.repairs',
    other: 'expense.other',
});

interface Expense {
    id: number;
    spent_on: string;
    category: ExpenseCategory;
    amount_paisa: number;
    note: string | null;
}

interface CategoryTotal {
    category: ExpenseCategory;
    amount_paisa: number;
    count: number;
}

interface Props {
    shop: Shop;
    expenses: Paginator<Expense>;
    totals: CategoryTotal[];
    total_paisa: number;
    from: string;
    to: string;
    today: string;
    categories: ExpenseCategory[];
}

export default function Expenses({ shop, expenses, totals, total_paisa, from, to, today, categories }: Props) {
    useT();
    const [range, setRange] = useState({ from, to });
    useEffect(() => setRange({ from, to }), [from, to]);

    const form = useForm({ spent_on: today, category: 'paper' as ExpenseCategory, amount: '', note: '' });
    const amount = parseRupees(form.data.amount);
    const amountInvalid = form.data.amount.trim() !== '' && (amount === null || amount <= 0);
    // The server checks amount_paisa, which the form sends in place of amount.
    const amountError = (form.errors as Record<string, string | undefined>).amount_paisa;

    const show = (next: { from: string; to: string }, page?: number) =>
        router.get(
            '/staff/expenses',
            { ...next, ...(page && page > 1 ? { page: String(page) } : {}) },
            { preserveState: true, preserveScroll: page !== undefined },
        );

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (amount === null || amount <= 0) return;
        form.transform((data) => ({
            spent_on: data.spent_on,
            category: data.category,
            amount_paisa: amount,
            note: data.note.trim() === '' ? null : data.note.trim(),
        }));
        form.post('/staff/expenses', {
            preserveScroll: true,
            onSuccess: () => form.reset('amount', 'note'),
        });
    };

    const remove = (expense: Expense) => {
        if (
            !window.confirm(
                t('expense.delete_confirm', {
                    category: expenseLabels[expense.category].toLowerCase(),
                    amount: npr(expense.amount_paisa),
                }),
            )
        ) {
            return;
        }
        router.delete(`/staff/expenses/${expense.id}`, { preserveScroll: true });
    };

    return (
        <StaffLayout shopName={shop.name}>
            <Head title={t('nav.expenses')} />

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    {t('nav.expenses')}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    {t('expense.lead')}
                </Typography>
            </Box>

            <Box
                sx={{
                    display: 'grid',
                    gap: 3,
                    gridTemplateColumns: { xs: 'minmax(0, 1fr)', lg: '360px minmax(0, 1fr)' },
                    alignItems: 'start',
                }}
            >
                <Card component="section">
                    <CardContent>
                        <Typography variant="h6" component="h2" sx={{ mb: 2 }}>
                            {t('expense.add_title')}
                        </Typography>
                        <Stack component="form" spacing={2} onSubmit={submit} noValidate>
                            <TextField
                                type="date"
                                label={t('expense.date')}
                                value={form.data.spent_on}
                                onChange={(e) => form.setData('spent_on', e.target.value)}
                                error={Boolean(form.errors.spent_on)}
                                helperText={form.errors.spent_on}
                                slotProps={{ inputLabel: { shrink: true }, htmlInput: { max: today } }}
                                required
                            />
                            <TextField
                                select
                                label={t('expense.category')}
                                value={form.data.category}
                                onChange={(e) => form.setData('category', e.target.value as ExpenseCategory)}
                                error={Boolean(form.errors.category)}
                                helperText={form.errors.category}
                            >
                                {categories.map((category) => (
                                    <MenuItem key={category} value={category}>
                                        {expenseLabels[category]}
                                    </MenuItem>
                                ))}
                            </TextField>
                            <TextField
                                label={t('accounts.amount')}
                                value={form.data.amount}
                                onChange={(e) => form.setData('amount', e.target.value)}
                                error={amountInvalid || Boolean(amountError)}
                                helperText={amountError ?? (amountInvalid ? t('expense.amount_error') : undefined)}
                                required
                                slotProps={{
                                    input: {
                                        startAdornment: (
                                            <InputAdornment position="start">{t('common.rs')}</InputAdornment>
                                        ),
                                    },
                                    htmlInput: { inputMode: 'decimal', autoComplete: 'off' },
                                }}
                            />
                            <TextField
                                label={t('hours.note')}
                                value={form.data.note}
                                onChange={(e) => form.setData('note', e.target.value)}
                                error={Boolean(form.errors.note)}
                                helperText={form.errors.note ?? t('expense.note_hint')}
                                slotProps={{ htmlInput: { maxLength: 255 } }}
                            />
                            <Box>
                                <Button
                                    type="submit"
                                    variant="contained"
                                    startIcon={<AddIcon />}
                                    disabled={form.processing || amount === null || amount <= 0}
                                >
                                    {form.processing ? t('common.saving') : t('expense.add')}
                                </Button>
                            </Box>
                        </Stack>
                    </CardContent>
                </Card>

                <Box>
                    <Card variant="outlined" sx={{ mb: 2 }}>
                        <CardContent>
                            <Stack
                                component="form"
                                direction={{ xs: 'column', sm: 'row' }}
                                spacing={1.5}
                                alignItems={{ sm: 'center' }}
                                onSubmit={(event: FormEvent) => {
                                    event.preventDefault();
                                    show(range);
                                }}
                            >
                                <TextField
                                    type="date"
                                    size="small"
                                    label={t('reports.from')}
                                    value={range.from}
                                    onChange={(e) => setRange({ ...range, from: e.target.value })}
                                    slotProps={{ inputLabel: { shrink: true } }}
                                />
                                <TextField
                                    type="date"
                                    size="small"
                                    label={t('reports.to')}
                                    value={range.to}
                                    onChange={(e) => setRange({ ...range, to: e.target.value })}
                                    slotProps={{ inputLabel: { shrink: true } }}
                                />
                                <Button type="submit" variant="outlined">
                                    {t('reports.show')}
                                </Button>
                            </Stack>
                            <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>
                                {from === to
                                    ? dayLabel(from)
                                    : t('reports.range', { from: dayLabel(from), to: dayLabel(to) })}
                                :{' '}
                                <Box component="strong" sx={{ color: 'text.primary' }}>
                                    {npr(total_paisa)}
                                </Box>
                            </Typography>
                            {totals.length > 0 && (
                                <Stack direction="row" useFlexGap sx={{ flexWrap: 'wrap', gap: 1, mt: 1 }}>
                                    {totals.map((total) => (
                                        <Typography
                                            key={total.category}
                                            variant="caption"
                                            sx={{ bgcolor: 'action.hover', borderRadius: 1, px: 1, py: 0.5 }}
                                        >
                                            {expenseLabels[total.category]}: {npr(total.amount_paisa)}
                                        </Typography>
                                    ))}
                                </Stack>
                            )}
                        </CardContent>
                    </Card>

                    {expenses.data.length === 0 ? (
                        <Typography variant="body2" color="text.disabled">
                            {t('expense.none')}
                        </Typography>
                    ) : (
                        <TableContainer component={Paper} variant="outlined">
                            <Table size="small" sx={{ minWidth: 480 }}>
                                <TableHead>
                                    <TableRow>
                                        <TableCell>{t('expense.date')}</TableCell>
                                        <TableCell>{t('expense.category')}</TableCell>
                                        <TableCell>{t('counter.note')}</TableCell>
                                        <TableCell align="right">{t('accounts.amount')}</TableCell>
                                        <TableCell padding="checkbox" />
                                    </TableRow>
                                </TableHead>
                                <TableBody>
                                    {expenses.data.map((expense) => (
                                        <TableRow
                                            key={expense.id}
                                            hover
                                            sx={{ '&:last-child td': { borderBottom: 0 } }}
                                        >
                                            <TableCell sx={{ whiteSpace: 'nowrap' }}>
                                                {dayLabel(expense.spent_on)}
                                            </TableCell>
                                            <TableCell>{expenseLabels[expense.category]}</TableCell>
                                            <TableCell sx={{ color: 'text.secondary' }}>{expense.note}</TableCell>
                                            <TableCell align="right" sx={{ fontWeight: 600 }}>
                                                {npr(expense.amount_paisa)}
                                            </TableCell>
                                            <TableCell padding="checkbox">
                                                <IconButton
                                                    size="small"
                                                    aria-label={t('expense.delete')}
                                                    onClick={() => remove(expense)}
                                                >
                                                    <DeleteOutlineIcon fontSize="small" />
                                                </IconButton>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </TableContainer>
                    )}

                    {expenses.last_page > 1 && (
                        <Stack sx={{ mt: 2.5, alignItems: 'center' }}>
                            <Pagination
                                count={expenses.last_page}
                                page={expenses.current_page}
                                onChange={(_, page) => show({ from, to }, page)}
                                color="primary"
                                shape="rounded"
                            />
                        </Stack>
                    )}
                </Box>
            </Box>
        </StaffLayout>
    );
}
