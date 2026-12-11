import { Head, router } from '@inertiajs/react';
import DownloadIcon from '@mui/icons-material/Download';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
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

import BsMonthPicker, { BsDay } from '@/components/dates/BsMonthPicker';
import ReportInsights from '@/components/reports/ReportInsights';
import StaffLayout from '@/layouts/StaffLayout';
import { addDays, dayLabel, shopToday } from '@/lib/dates';
import { colorLabels, npr, paperLabels } from '@/lib/format';
import type { Shop } from '@/types';
import type { Report } from '@/types/reports';

interface Props {
    shop: Shop;
    report: Report;
}

const number = new Intl.NumberFormat('en-IN');

function presets(): { label: string; from: string; to: string }[] {
    const today = shopToday();
    return [
        { label: 'Today', from: today, to: today },
        { label: 'Yesterday', from: addDays(today, -1), to: addDays(today, -1) },
        { label: 'Last 7 days', from: addDays(today, -6), to: today },
        { label: 'Last 30 days', from: addDays(today, -29), to: today },
        { label: 'This month', from: `${today.slice(0, 8)}01`, to: today },
    ];
}

export default function Reports({ shop, report }: Props) {
    const [from, setFrom] = useState(report.from);
    const [to, setTo] = useState(report.to);

    useEffect(() => {
        setFrom(report.from);
        setTo(report.to);
    }, [report.from, report.to]);

    const show = (range: { from: string; to: string }) => {
        router.get('/staff/reports', range, { preserveScroll: true });
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        show({ from, to });
    };

    const csvUrl = `/staff/reports.csv?${new URLSearchParams({ from: report.from, to: report.to }).toString()}`;
    const { totals } = report;
    const tiles = [
        { label: 'Orders', value: number.format(totals.orders) },
        { label: 'Collected', value: number.format(totals.collected) },
        { label: 'Cancelled', value: number.format(totals.cancelled) },
        { label: 'Revenue collected', value: npr(totals.revenue_paisa), tone: 'success.main' },
        { label: 'Unpaid outstanding', value: npr(totals.unpaid_paisa), tone: 'error.main' },
        { label: 'Expenses', value: npr(totals.expenses_paisa ?? 0) },
        {
            label: 'Profit (collected − expenses)',
            value: npr(totals.profit_paisa ?? 0),
            tone: (totals.profit_paisa ?? 0) < 0 ? 'error.main' : 'success.main',
        },
    ];

    return (
        <StaffLayout shopName={shop.name}>
            <Head title="Reports" />

            <Stack
                direction={{ xs: 'column', md: 'row' }}
                spacing={2}
                sx={{ mb: 3, justifyContent: 'space-between', alignItems: { xs: 'flex-start', md: 'flex-end' } }}
            >
                <Box>
                    <Typography variant="h5" component="h1">
                        Reports
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                        {report.from === report.to
                            ? dayLabel(report.from)
                            : `${dayLabel(report.from)} to ${dayLabel(report.to)}`}{' '}
                        · days in Nepal time · orders count on the day they were placed
                    </Typography>
                </Box>
                <Button variant="outlined" startIcon={<DownloadIcon />} href={csvUrl}>
                    Download CSV
                </Button>
            </Stack>

            <Card variant="outlined" sx={{ mb: 3 }}>
                <CardContent>
                    <Stack
                        component="form"
                        onSubmit={submit}
                        direction={{ xs: 'column', sm: 'row' }}
                        spacing={1.5}
                        sx={{ alignItems: { sm: 'center' } }}
                    >
                        <TextField
                            label="From"
                            type="date"
                            size="small"
                            value={from}
                            onChange={(e) => setFrom(e.target.value)}
                            slotProps={{ inputLabel: { shrink: true } }}
                        />
                        <TextField
                            label="To"
                            type="date"
                            size="small"
                            value={to}
                            onChange={(e) => setTo(e.target.value)}
                            slotProps={{ inputLabel: { shrink: true } }}
                        />
                        <Button type="submit" variant="contained">
                            Show
                        </Button>
                    </Stack>
                    <Stack direction="row" useFlexGap sx={{ flexWrap: 'wrap', gap: 1, mt: 1.5 }}>
                        {presets().map((preset) => {
                            const active = preset.from === report.from && preset.to === report.to;
                            return (
                                <Chip
                                    key={preset.label}
                                    label={preset.label}
                                    size="small"
                                    clickable
                                    color={active ? 'primary' : 'default'}
                                    variant={active ? 'filled' : 'outlined'}
                                    onClick={() => show(preset)}
                                />
                            );
                        })}
                    </Stack>
                    <BsMonthPicker from={report.from} onPick={show} />
                </CardContent>
            </Card>

            <Box
                sx={{
                    display: 'grid',
                    gap: 2,
                    gridTemplateColumns: { xs: 'repeat(2, minmax(0, 1fr))', md: 'repeat(5, minmax(0, 1fr))' },
                    mb: 4,
                }}
            >
                {tiles.map((tile) => (
                    <Card key={tile.label} variant="outlined">
                        <CardContent>
                            <Typography variant="caption" color="text.secondary" component="p">
                                {tile.label}
                            </Typography>
                            <Typography
                                variant="h5"
                                component="p"
                                sx={{ fontWeight: 700, color: tile.tone ?? 'text.primary' }}
                            >
                                {tile.value}
                            </Typography>
                        </CardContent>
                    </Card>
                ))}
            </Box>

            <Box component="section" sx={{ mb: 4 }}>
                <Typography variant="h6" component="h2" sx={{ mb: 1.5 }}>
                    Day by day
                </Typography>
                <TableContainer component={Paper} variant="outlined">
                    <Table size="small" sx={{ minWidth: 560 }}>
                        <TableHead>
                            <TableRow>
                                <TableCell>Day</TableCell>
                                <TableCell align="right">Orders</TableCell>
                                <TableCell align="right">Collected</TableCell>
                                <TableCell align="right">Cancelled</TableCell>
                                <TableCell align="right">Revenue collected</TableCell>
                                <TableCell align="right">Unpaid</TableCell>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {report.days.map((day) => (
                                <TableRow
                                    key={day.day}
                                    hover
                                    sx={{ color: day.orders === 0 ? 'text.disabled' : undefined }}
                                >
                                    <TableCell>
                                        {dayLabel(day.day)}
                                        <BsDay day={day.day} />
                                    </TableCell>
                                    <TableCell align="right">{number.format(day.orders)}</TableCell>
                                    <TableCell align="right">{number.format(day.collected)}</TableCell>
                                    <TableCell align="right">{number.format(day.cancelled)}</TableCell>
                                    <TableCell align="right">{npr(day.revenue_paisa)}</TableCell>
                                    <TableCell align="right">{npr(day.unpaid_paisa)}</TableCell>
                                </TableRow>
                            ))}
                            <TableRow sx={{ '& td': { fontWeight: 700, borderBottom: 0 } }}>
                                <TableCell>Total</TableCell>
                                <TableCell align="right">{number.format(totals.orders)}</TableCell>
                                <TableCell align="right">{number.format(totals.collected)}</TableCell>
                                <TableCell align="right">{number.format(totals.cancelled)}</TableCell>
                                <TableCell align="right">{npr(totals.revenue_paisa)}</TableCell>
                                <TableCell align="right">{npr(totals.unpaid_paisa)}</TableCell>
                            </TableRow>
                        </TableBody>
                    </Table>
                </TableContainer>
            </Box>

            <Box component="section">
                <Typography variant="h6" component="h2">
                    What was printed
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 1.5 }}>
                    Pages are pages × copies. Cancelled orders are left out.
                </Typography>
                {report.breakdown.length === 0 ? (
                    <Typography variant="body2" color="text.disabled">
                        Nothing printed in these days.
                    </Typography>
                ) : (
                    <TableContainer component={Paper} variant="outlined">
                        <Table size="small" sx={{ minWidth: 480 }}>
                            <TableHead>
                                <TableRow>
                                    <TableCell>Paper</TableCell>
                                    <TableCell>Print</TableCell>
                                    <TableCell align="right">Orders</TableCell>
                                    <TableCell align="right">Pages</TableCell>
                                    <TableCell align="right">Amount</TableCell>
                                </TableRow>
                            </TableHead>
                            <TableBody>
                                {report.breakdown.map((row) => (
                                    <TableRow
                                        key={`${row.kind}.${row.paper_size}.${row.color_mode}`}
                                        hover
                                        sx={{ '&:last-child td': { borderBottom: 0 } }}
                                    >
                                        <TableCell>{paperLabels[row.paper_size]}</TableCell>
                                        <TableCell>
                                            {row.kind === 'photo_sheet' ? 'Photo sheets' : colorLabels[row.color_mode]}
                                        </TableCell>
                                        <TableCell align="right">{number.format(row.orders)}</TableCell>
                                        <TableCell align="right">
                                            {number.format(row.pages)}
                                            {row.kind === 'photo_sheet' && ' sheets'}
                                        </TableCell>
                                        <TableCell align="right">{npr(row.amount_paisa)}</TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </TableContainer>
                )}
            </Box>
            <ReportInsights insights={report.insights} />
        </StaffLayout>
    );
}
