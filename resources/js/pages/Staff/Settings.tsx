import { Head, useForm } from '@inertiajs/react';
import PrintIcon from '@mui/icons-material/Print';
import SaveIcon from '@mui/icons-material/Save';
import Alert from '@mui/material/Alert';
import AlertTitle from '@mui/material/AlertTitle';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import FormControlLabel from '@mui/material/FormControlLabel';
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
import Typography from '@mui/material/Typography';
import { QRCodeSVG } from 'qrcode.react';
import { useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import { latinDigits, t, useT } from '@/i18n';
import DiscountSettings from '@/components/settings/DiscountSettings';
import PaymentSettings from '@/components/settings/PaymentSettings';
import ReceiptSettings from '@/components/settings/ReceiptSettings';
import HoursSettings from '@/components/settings/HoursSettings';
import StaffLayout from '@/layouts/StaffLayout';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels } from '@/lib/format';
import type { BindingPrice, ColorMode, PagePrice, PaperSize, Prices, Shop, Sides } from '@/types';

interface Props {
    shop: Shop;
    prices: Prices;
    // The public order page, built on the server from APP_URL.
    order_url?: string;
}

const sizes: PaperSize[] = ['A4', 'A3', 'LEGAL'];
const combos: { color_mode: ColorMode; sides: Sides }[] = [
    { color_mode: 'BW', sides: 'SINGLE' },
    { color_mode: 'BW', sides: 'DOUBLE' },
    { color_mode: 'COLOR', sides: 'SINGLE' },
    { color_mode: 'COLOR', sides: 'DOUBLE' },
];
const bindings: BindingPrice['binding'][] = ['STAPLE', 'SPIRAL', 'HARD'];

// Prices are stored in paisa and edited in rupees.
const toRupees = (paisa: number) => String(paisa / 100);
const maxRupees = 10_000;
// Whole rupees with up to two decimals (paisa), such as 2, 2.5 or 2.50.
const rupeePattern = /^\d+(\.\d{1,2})?$/;
const toPaisa = (rupees: string) => Math.round(Number(latinDigits(rupees.trim())) * 100);

// priceError explains why a typed price can't be saved, or returns null.
// A typo must never quietly become Rs 0 and make that option free.
function priceError(value: string, label: string): string | null {
    const typed = latinDigits(value.trim());
    if (typed === '') return null;
    if (!rupeePattern.test(typed)) {
        return t('settings.price_format', { label });
    }
    if (Number(typed) > maxRupees) return t('settings.price_max', { label, max: npr(maxRupees * 100) });
    return null;
}

export default function Settings({ shop, prices, order_url: serverOrderUrl }: Props) {
    useT();
    const pageGrid: Record<string, string> = {};
    for (const size of sizes) {
        for (const combo of combos) {
            const found = prices.pages.find(
                (p) => p.paper_size === size && p.color_mode === combo.color_mode && p.sides === combo.sides,
            );
            pageGrid[`${size}.${combo.color_mode}.${combo.sides}`] = found ? toRupees(found.price_per_page) : '';
        }
    }
    const bindingGrid: Record<string, string> = {};
    for (const b of bindings) {
        const found = prices.bindings.find((p) => p.binding === b);
        bindingGrid[b] = found ? toRupees(found.price) : '';
    }

    const form = useForm({
        name: shop.name,
        address: shop.address,
        phone: shop.phone,
        accepting_orders: shop.accepting_orders !== false,
        collage_sheet_fee: toRupees(prices.collage_sheet_fee),
        pageGrid,
        bindingGrid,
    });

    const [priceErrors, setPriceErrors] = useState<Record<string, string>>({});

    const checkPrices = () => {
        const found: Record<string, string> = {};
        for (const size of sizes) {
            for (const c of combos) {
                const key = `${size}.${c.color_mode}.${c.sides}`;
                const label = `${paperLabels[size]} ${colorLabels[c.color_mode].toLowerCase()} ${sidesLabels[c.sides].toLowerCase()}`;
                const problem = priceError(form.data.pageGrid[key], label);
                if (problem) found[`page.${key}`] = problem;
            }
        }
        for (const b of bindings) {
            const problem = priceError(form.data.bindingGrid[b], bindingLabels[b]);
            if (problem) found[`binding.${b}`] = problem;
        }
        const fee = priceError(form.data.collage_sheet_fee, t('settings.photo_fee'));
        if (fee) found.collage = fee;
        return found;
    };

    const clearPriceError = (key: string) =>
        setPriceErrors((errors) => {
            if (!(key in errors)) return errors;
            const { [key]: _, ...rest } = errors;
            return rest;
        });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        const problems = checkPrices();
        setPriceErrors(problems);
        if (Object.keys(problems).length > 0) {
            window.scrollTo({ top: 0, behavior: 'smooth' });
            return;
        }
        form.transform((data) => ({
            name: data.name,
            address: data.address,
            phone: data.phone,
            accepting_orders: data.accepting_orders,
            collage_sheet_fee: data.collage_sheet_fee.trim() === '' ? 0 : toPaisa(data.collage_sheet_fee),
            // A blank price means the shop doesn't offer that option.
            pages: Object.entries(data.pageGrid)
                .filter(([, value]) => value.trim() !== '')
                .map<PagePrice>(([key, value]) => {
                    const [paper_size, color_mode, sides] = key.split('.') as [PaperSize, ColorMode, Sides];
                    return { paper_size, color_mode, sides, price_per_page: toPaisa(value) };
                }),
            bindings: Object.entries(data.bindingGrid)
                .filter(([, value]) => value.trim() !== '')
                .map<BindingPrice>(([binding, value]) => ({
                    binding: binding as BindingPrice['binding'],
                    price: toPaisa(value),
                })),
        }));
        form.put('/staff/settings', { preserveScroll: true });
    };

    const orderUrl = serverOrderUrl ?? `${window.location.origin}/s/${shop.slug}`;
    const errorList = [...Object.values(priceErrors), ...Object.values(form.errors)];

    return (
        <StaffLayout shopName={shop.name}>
            <Head title={t('settings.title')} />

            <Box className="no-print" sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    {t('settings.title')}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    {t('settings.lead')}
                </Typography>
            </Box>

            <Box
                sx={{
                    display: 'grid',
                    gap: 3,
                    gridTemplateColumns: { xs: 'minmax(0, 1fr)', lg: 'minmax(0, 1fr) 340px' },
                    alignItems: 'start',
                }}
            >
                <Box component="form" onSubmit={submit} className="no-print" sx={{ display: 'grid', gap: 3 }}>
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

                    <Section title={t('settings.shop_details')}>
                        <Stack spacing={2}>
                            <TextField
                                label={t('signup.shop_name')}
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                error={Boolean(form.errors.name)}
                                required
                            />
                            <TextField
                                label={t('signup.address')}
                                value={form.data.address}
                                onChange={(e) => form.setData('address', e.target.value)}
                                error={Boolean(form.errors.address)}
                            />
                            <TextField
                                label={t('common.phone')}
                                type="tel"
                                value={form.data.phone}
                                onChange={(e) => form.setData('phone', e.target.value)}
                                error={Boolean(form.errors.phone)}
                            />
                            <Box>
                                <FormControlLabel
                                    control={
                                        <Switch
                                            checked={form.data.accepting_orders}
                                            onChange={(e) => form.setData('accepting_orders', e.target.checked)}
                                        />
                                    }
                                    label={t('settings.take_online')}
                                    slotProps={{ typography: { sx: { fontWeight: 600 } } }}
                                />
                                <Typography variant="caption" color="text.secondary" component="p" sx={{ ml: 6 }}>
                                    {form.data.accepting_orders ? t('settings.online_on') : t('settings.online_off')}
                                </Typography>
                            </Box>
                        </Stack>
                    </Section>

                    <Section title={t('settings.price_per_page')} subtitle={t('settings.price_per_page_hint')}>
                        <TableContainer sx={{ mx: -1 }}>
                            <Table size="small" sx={{ minWidth: 620 }}>
                                <TableHead>
                                    <TableRow>
                                        <TableCell sx={{ color: 'text.secondary', fontWeight: 600 }}>
                                            {t('receipt.paper')}
                                        </TableCell>
                                        {combos.map((c) => (
                                            <TableCell
                                                key={`${c.color_mode}${c.sides}`}
                                                sx={{ color: 'text.secondary', fontWeight: 600, lineHeight: 1.3 }}
                                            >
                                                {colorLabels[c.color_mode]}
                                                <Typography
                                                    variant="caption"
                                                    component="span"
                                                    sx={{ display: 'block', fontWeight: 400 }}
                                                >
                                                    {sidesLabels[c.sides]}
                                                </Typography>
                                            </TableCell>
                                        ))}
                                    </TableRow>
                                </TableHead>
                                <TableBody>
                                    {sizes.map((size) => (
                                        <TableRow key={size} sx={{ '&:last-child td': { borderBottom: 0 } }}>
                                            <TableCell component="th" scope="row" sx={{ fontWeight: 700 }}>
                                                {paperLabels[size]}
                                            </TableCell>
                                            {combos.map((c) => {
                                                const key = `${size}.${c.color_mode}.${c.sides}`;
                                                return (
                                                    <TableCell key={key} sx={{ py: 1 }}>
                                                        <MoneyInput
                                                            label={`${paperLabels[size]} ${colorLabels[c.color_mode]} ${sidesLabels[c.sides]}`}
                                                            value={form.data.pageGrid[key]}
                                                            error={Boolean(priceErrors[`page.${key}`])}
                                                            onChange={(v) => {
                                                                clearPriceError(`page.${key}`);
                                                                form.setData('pageGrid', {
                                                                    ...form.data.pageGrid,
                                                                    [key]: v,
                                                                });
                                                            }}
                                                        />
                                                    </TableCell>
                                                );
                                            })}
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </TableContainer>
                    </Section>

                    <Section title={t('settings.binding_title')} subtitle={t('settings.binding_hint')}>
                        <Box
                            sx={{
                                display: 'grid',
                                gap: 2,
                                gridTemplateColumns: {
                                    xs: 'repeat(2, minmax(0, 1fr))',
                                    sm: 'repeat(4, minmax(0, 1fr))',
                                },
                            }}
                        >
                            {bindings.map((b) => (
                                <MoneyInput
                                    key={b}
                                    label={bindingLabels[b]}
                                    showLabel
                                    value={form.data.bindingGrid[b]}
                                    error={Boolean(priceErrors[`binding.${b}`])}
                                    onChange={(v) => {
                                        clearPriceError(`binding.${b}`);
                                        form.setData('bindingGrid', { ...form.data.bindingGrid, [b]: v });
                                    }}
                                />
                            ))}
                            <MoneyInput
                                label={t('settings.photo_fee')}
                                showLabel
                                value={form.data.collage_sheet_fee}
                                error={Boolean(priceErrors.collage)}
                                onChange={(v) => {
                                    clearPriceError('collage');
                                    form.setData('collage_sheet_fee', v);
                                }}
                            />
                        </Box>
                        <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 1.5 }}>
                            {t('settings.photo_fee_hint')}
                        </Typography>
                    </Section>

                    <Box>
                        <Button
                            type="submit"
                            variant="contained"
                            size="large"
                            startIcon={<SaveIcon />}
                            disabled={form.processing}
                        >
                            {form.processing ? t('common.saving') : t('common.save_changes')}
                        </Button>
                    </Box>
                </Box>

                <Card
                    component="aside"
                    sx={{
                        textAlign: 'center',
                        position: { lg: 'sticky' },
                        top: { lg: 96 },
                        '@media print': { border: 0, maxWidth: 420, mx: 'auto', mt: 4 },
                    }}
                >
                    <CardContent sx={{ p: 3 }}>
                        <Typography
                            variant="overline"
                            sx={{ color: 'primary.main', fontWeight: 700, letterSpacing: '0.12em' }}
                        >
                            {t('settings.scan_to_print')}
                        </Typography>
                        <Typography variant="h5" component="h2" sx={{ mt: 0.5 }}>
                            {shop.name}
                        </Typography>
                        <Box
                            sx={{
                                mx: 'auto',
                                mt: 2.5,
                                width: 'fit-content',
                                p: 1.5,
                                bgcolor: '#fff',
                                borderRadius: 1,
                                border: 2,
                                borderColor: 'primary.main',
                            }}
                        >
                            <QRCodeSVG value={orderUrl} size={220} fgColor="#12464a" marginSize={0} />
                        </Box>
                        <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
                            {t('settings.poster_lead')}
                        </Typography>
                        <Typography
                            variant="caption"
                            color="text.secondary"
                            component="p"
                            sx={{ mt: 1, fontFamily: 'monospace', wordBreak: 'break-all' }}
                        >
                            {orderUrl}
                        </Typography>
                        <Button
                            className="no-print"
                            variant="outlined"
                            startIcon={<PrintIcon />}
                            onClick={() => window.print()}
                            sx={{ mt: 2.5 }}
                        >
                            {t('settings.print_poster')}
                        </Button>
                    </CardContent>
                </Card>
            </Box>
            <DiscountSettings discounts={prices.discounts} />
            <PaymentSettings />
            <ReceiptSettings />
            <HoursSettings />
        </StaffLayout>
    );
}

function Section({ title, subtitle, children }: { title: string; subtitle?: string; children: ReactNode }) {
    return (
        <Card component="section">
            <CardContent sx={{ p: { xs: 2, sm: 3 } }}>
                <Typography variant="h6" component="h2">
                    {title}
                </Typography>
                {subtitle && (
                    <Typography variant="body2" color="text.secondary">
                        {subtitle}
                    </Typography>
                )}
                <Box sx={{ mt: 2 }}>{children}</Box>
            </CardContent>
        </Card>
    );
}

function MoneyInput({
    label,
    value,
    onChange,
    error = false,
    showLabel = false,
}: {
    label: string;
    value: string;
    onChange: (value: string) => void;
    error?: boolean;
    showLabel?: boolean;
}) {
    // A text box, not type="number": browsers blank out what they can't parse
    // (such as "1,50"), which would quietly drop the price.
    return (
        <TextField
            label={showLabel ? label : undefined}
            value={value}
            error={error}
            onChange={(e) => onChange(e.target.value)}
            placeholder="—"
            sx={showLabel ? undefined : { minWidth: 112 }}
            slotProps={{
                input: { startAdornment: <InputAdornment position="start">{t('common.rs')}</InputAdornment> },
                htmlInput: {
                    'aria-label': showLabel ? undefined : label,
                    'aria-invalid': error || undefined,
                    inputMode: 'decimal',
                    autoComplete: 'off',
                },
                inputLabel: showLabel ? { shrink: true } : undefined,
            }}
        />
    );
}
