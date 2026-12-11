import { Head, Link, router, useForm } from '@inertiajs/react';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import ChevronLeftIcon from '@mui/icons-material/ChevronLeft';
import ChevronRightIcon from '@mui/icons-material/ChevronRight';
import EditIcon from '@mui/icons-material/Edit';
import PrintIcon from '@mui/icons-material/Print';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import MenuItem from '@mui/material/MenuItem';
import Stack from '@mui/material/Stack';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import type { FormEvent, MouseEvent } from 'react';

import AccountDialog from '@/components/accounts/AccountDialog';
import StaffLayout from '@/layouts/StaffLayout';
import { parseRupees } from '@/lib/counter';
import { shopDateTime } from '@/lib/dates';
import { npr } from '@/lib/format';
import type { Shop } from '@/types';
import { paymentMethodLabels } from '@/types/payments';
import type { CreditAccountRow, ManualPaymentMethod, NepaliDay, Statement, StatementLine } from '@/types/payments';

interface Props {
    shop: Shop;
    account: CreditAccountRow;
    statement: Statement;
    can_manage: boolean;
    methods: ManualPaymentMethod[];
    printed_at: NepaliDay;
    pan_number: string;
    months: string[];
}

const kindLabels: Record<StatementLine['kind'], string> = {
    charge: 'Order',
    payment: 'Payment',
    reversal: 'Order taken off',
};

function signed(paisa: number) {
    return paisa < 0 ? `−${npr(-paisa)}` : npr(paisa);
}

/**
 * Staff/Accounts/Show is one credit account: its monthly statement by
 * Nepali month, which prints, and a form to record a payment.
 */
export default function AccountShow({
    shop,
    account,
    statement,
    can_manage: canManage,
    methods,
    printed_at: printedAt,
    pan_number: panNumber,
    months,
}: Props) {
    const [editing, setEditing] = useState(false);
    const [amount, setAmount] = useState('');
    const [amountError, setAmountError] = useState('');
    const payment = useForm({ amount_paisa: 0, method: methods[0] ?? 'CASH', note: '' });

    const goto = (month: string) => {
        if (month) router.get(`/staff/accounts/${account.id}`, { month }, { preserveScroll: true });
    };

    const record = (event: FormEvent) => {
        event.preventDefault();
        const paisa = parseRupees(amount);
        if (paisa === null || paisa <= 0) {
            setAmountError('Enter the amount in rupees, such as 1500.');
            return;
        }
        setAmountError('');
        payment.transform((data) => ({ ...data, amount_paisa: paisa }));
        payment.post(`/staff/accounts/${account.id}/payments`, {
            preserveScroll: true,
            onSuccess: () => {
                payment.reset('note');
                setAmount('');
            },
        });
    };

    const monthLabel = `${statement.month_name} ${statement.year}`;
    const years = [statement.year - 1, statement.year, statement.year + 1];

    return (
        <StaffLayout shopName={shop.name}>
            <Head title={`${account.name}: ${monthLabel}`} />

            <Button
                href="/staff/accounts"
                onClick={(event: MouseEvent) => {
                    event.preventDefault();
                    router.visit('/staff/accounts');
                }}
                startIcon={<ArrowBackIcon />}
                color="inherit"
                size="small"
                className="no-print"
                sx={{ mb: 2, color: 'text.secondary' }}
            >
                All accounts
            </Button>

            <Stack
                direction={{ xs: 'column', sm: 'row' }}
                spacing={2}
                sx={{ justifyContent: 'space-between', alignItems: { sm: 'flex-start' }, mb: 2 }}
            >
                <Box sx={{ minWidth: 0 }}>
                    <Typography variant="h5" component="h1" sx={{ fontWeight: 700 }}>
                        {account.name}
                    </Typography>
                    <Typography color="text.secondary">
                        {[account.organisation, account.phone].filter(Boolean).join(' · ')}
                    </Typography>
                    {account.archived_at && (
                        <Typography variant="body2" color="warning.main">
                            Closed: takes no new charges.
                        </Typography>
                    )}
                </Box>
                <Box sx={{ textAlign: { sm: 'right' } }}>
                    <Typography variant="caption" color="text.secondary">
                        Owes now
                    </Typography>
                    <Typography
                        variant="h4"
                        sx={{ fontWeight: 700, color: account.balance_paisa > 0 ? 'error.main' : 'success.main' }}
                    >
                        {signed(account.balance_paisa)}
                    </Typography>
                    <Typography variant="caption" color="text.secondary">
                        {account.credit_limit_paisa > 0 ? `Limit ${npr(account.credit_limit_paisa)}` : 'No limit'}
                    </Typography>
                </Box>
            </Stack>

            {account.notes && (
                <Alert severity="info" className="no-print" sx={{ mb: 2 }}>
                    {account.notes}
                </Alert>
            )}

            <Stack direction="row" spacing={1} className="no-print" sx={{ mb: 2 }} flexWrap="wrap" useFlexGap>
                <Button variant="outlined" startIcon={<PrintIcon />} onClick={() => window.print()}>
                    Print statement
                </Button>
                {canManage && (
                    <Button variant="text" startIcon={<EditIcon />} onClick={() => setEditing(true)}>
                        Change account
                    </Button>
                )}
            </Stack>

            <Card variant="outlined" className="no-print" sx={{ mb: 2 }}>
                <CardContent>
                    <Typography variant="subtitle1" component="h2" sx={{ fontWeight: 700, mb: 1.5 }}>
                        Record a payment
                    </Typography>
                    <Box
                        component="form"
                        onSubmit={record}
                        noValidate
                        sx={{
                            display: 'grid',
                            gap: 1.5,
                            gridTemplateColumns: { xs: '1fr', sm: '140px 160px 1fr auto' },
                            alignItems: 'start',
                        }}
                    >
                        <TextField
                            label="Amount"
                            size="small"
                            inputMode="decimal"
                            value={amount}
                            onChange={(e) => setAmount(e.target.value)}
                            error={Boolean(amountError || payment.errors.amount_paisa)}
                            helperText={amountError || payment.errors.amount_paisa}
                            slotProps={{
                                input: { startAdornment: <InputAdornment position="start">Rs</InputAdornment> },
                            }}
                        />
                        <TextField
                            select
                            size="small"
                            label="Paid by"
                            value={payment.data.method}
                            onChange={(e) => payment.setData('method', e.target.value as ManualPaymentMethod)}
                            error={Boolean(payment.errors.method)}
                            helperText={payment.errors.method}
                        >
                            {methods.map((m) => (
                                <MenuItem key={m} value={m}>
                                    {paymentMethodLabels[m]}
                                </MenuItem>
                            ))}
                        </TextField>
                        <TextField
                            label="Note (optional)"
                            size="small"
                            value={payment.data.note}
                            onChange={(e) => payment.setData('note', e.target.value)}
                            error={Boolean(payment.errors.note)}
                            helperText={payment.errors.note}
                            slotProps={{ htmlInput: { maxLength: 255 } }}
                        />
                        <Button type="submit" variant="contained" disabled={payment.processing}>
                            Record
                        </Button>
                    </Box>
                </CardContent>
            </Card>

            <Card variant="outlined" sx={{ '@media print': { border: 0 } }}>
                <CardContent>
                    <Box sx={{ display: 'none', '@media print': { display: 'block', mb: 2 } }}>
                        <Typography sx={{ fontWeight: 700, fontSize: 18 }}>{shop.name}</Typography>
                        <Typography variant="body2">
                            {[shop.address, shop.phone, panNumber && `PAN ${panNumber}`].filter(Boolean).join(' · ')}
                        </Typography>
                        <Typography variant="body2" sx={{ mt: 1 }}>
                            Statement for {account.name}
                            {account.organisation ? `, ${account.organisation}` : ''}. Printed {printedAt.bs_long} (
                            {printedAt.ad}).
                        </Typography>
                    </Box>

                    <Stack direction="row" spacing={1} sx={{ alignItems: 'center', mb: 2 }}>
                        <IconButton
                            className="no-print"
                            aria-label="Previous month"
                            onClick={() => goto(statement.previous_month)}
                            disabled={!statement.previous_month}
                        >
                            <ChevronLeftIcon />
                        </IconButton>
                        <Box sx={{ flex: 1, textAlign: 'center' }}>
                            <Typography variant="h6" component="h2" sx={{ fontWeight: 700 }}>
                                {monthLabel}
                            </Typography>
                            <Typography variant="caption" color="text.secondary">
                                {statement.from} to {statement.to} (AD)
                            </Typography>
                        </Box>
                        <IconButton
                            className="no-print"
                            aria-label="Next month"
                            onClick={() => goto(statement.next_month)}
                            disabled={!statement.next_month}
                        >
                            <ChevronRightIcon />
                        </IconButton>
                    </Stack>

                    <Stack direction="row" spacing={1} className="no-print" sx={{ justifyContent: 'center', mb: 2 }}>
                        <TextField
                            select
                            size="small"
                            label="Month"
                            value={statement.month}
                            onChange={(e) => goto(`${statement.year}-${String(e.target.value).padStart(2, '0')}`)}
                        >
                            {months.map((name, i) => (
                                <MenuItem key={name} value={i + 1}>
                                    {name}
                                </MenuItem>
                            ))}
                        </TextField>
                        <TextField
                            select
                            size="small"
                            label="Year"
                            value={statement.year}
                            onChange={(e) => goto(`${e.target.value}-${String(statement.month).padStart(2, '0')}`)}
                        >
                            {years.map((y) => (
                                <MenuItem key={y} value={y}>
                                    {y}
                                </MenuItem>
                            ))}
                        </TextField>
                        {statement.current_month && (
                            <Button size="small" onClick={() => goto(statement.current_month)}>
                                This month
                            </Button>
                        )}
                    </Stack>

                    <Box sx={{ overflowX: 'auto' }}>
                        <Table size="small" aria-label={`Statement for ${monthLabel}`}>
                            <TableHead>
                                <TableRow>
                                    <TableCell>Date (BS)</TableCell>
                                    <TableCell>Details</TableCell>
                                    <TableCell align="right">Amount</TableCell>
                                    <TableCell align="right">Balance</TableCell>
                                </TableRow>
                            </TableHead>
                            <TableBody>
                                <TableRow>
                                    <TableCell colSpan={3}>Opening balance</TableCell>
                                    <TableCell align="right">{signed(statement.opening_paisa)}</TableCell>
                                </TableRow>
                                {statement.lines.map((line) => (
                                    <TableRow key={line.id}>
                                        <TableCell sx={{ whiteSpace: 'nowrap' }}>
                                            {line.day.bs}
                                            <Typography
                                                variant="caption"
                                                color="text.secondary"
                                                component="div"
                                                title={shopDateTime(line.created_at)}
                                            >
                                                {line.day.ad}
                                            </Typography>
                                        </TableCell>
                                        <TableCell>
                                            {kindLabels[line.kind]}
                                            {line.order_code && (
                                                <>
                                                    {' '}
                                                    <Link href={`/staff/orders/${line.order_id}`}>
                                                        {line.order_code}
                                                    </Link>
                                                </>
                                            )}
                                            {line.kind === 'payment' && line.method
                                                ? `, ${paymentMethodLabels[line.method] ?? line.method}`
                                                : ''}
                                            {line.note && (
                                                <Typography variant="caption" color="text.secondary" component="div">
                                                    {line.note}
                                                </Typography>
                                            )}
                                        </TableCell>
                                        <TableCell align="right">{signed(line.amount_paisa)}</TableCell>
                                        <TableCell align="right">{signed(line.balance_paisa)}</TableCell>
                                    </TableRow>
                                ))}
                                {statement.lines.length === 0 && (
                                    <TableRow>
                                        <TableCell colSpan={4} sx={{ color: 'text.secondary' }}>
                                            Nothing charged or paid in {monthLabel}.
                                        </TableCell>
                                    </TableRow>
                                )}
                            </TableBody>
                        </Table>
                    </Box>

                    <Box
                        sx={{
                            display: 'grid',
                            gridTemplateColumns: 'repeat(auto-fit, minmax(130px, 1fr))',
                            gap: 2,
                            mt: 2,
                        }}
                    >
                        <Figure label="Opening" value={signed(statement.opening_paisa)} />
                        <Figure label="Charged" value={npr(statement.charges_paisa)} />
                        <Figure label="Paid" value={npr(statement.payments_paisa)} />
                        <Figure label="Closing" value={signed(statement.closing_paisa)} strong />
                    </Box>
                </CardContent>
            </Card>

            {canManage && <AccountDialog open={editing} onClose={() => setEditing(false)} account={account} />}
        </StaffLayout>
    );
}

function Figure({ label, value, strong = false }: { label: string; value: string; strong?: boolean }) {
    return (
        <Box>
            <Typography variant="caption" color="text.secondary">
                {label}
            </Typography>
            <Typography sx={{ fontWeight: strong ? 700 : 600 }}>{value}</Typography>
        </Box>
    );
}
