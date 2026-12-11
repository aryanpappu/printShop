import { Head } from '@inertiajs/react';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import PrintIcon from '@mui/icons-material/Print';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Stack from '@mui/material/Stack';
import ToggleButton from '@mui/material/ToggleButton';
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup';
import Typography from '@mui/material/Typography';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';

import { digits, t, useT } from '@/i18n';
import { quantityLabel } from '@/lib/counter';
import { shopDateTime } from '@/lib/dates';
import { colorLabels, npr, paperLabels, sidesLabels, bindingLabels } from '@/lib/format';
import { nepaliDayLong } from '@/lib/nepaliDate';
import { discountLabel } from '@/lib/pricing';
import type { OrderItem } from '@/types';
import { paymentMethodLabels } from '@/types/payments';
import type { Receipt } from '@/types/payments';

type Paper = '58' | '80' | 'a4';

const papers: Record<Paper, { label: string; width: string; page: string; font: number }> = {
    // Thermal rolls print about 48 mm and 72 mm wide.
    '58': { label: '58 mm', width: '48mm', page: '@page { size: 58mm auto; margin: 3mm 5mm; }', font: 11 },
    '80': { label: '80 mm', width: '72mm', page: '@page { size: 80mm auto; margin: 3mm 4mm; }', font: 12 },
    a4: { label: 'A4', width: '180mm', page: '@page { size: A4; margin: 15mm; }', font: 13 },
};

const PAPER_KEY = 'chhapo.receiptPaper';

function savedPaper(): Paper {
    if (typeof window === 'undefined') return '80';
    const saved = window.localStorage.getItem(PAPER_KEY);
    return saved === '58' || saved === '80' || saved === 'a4' ? saved : '80';
}

interface Props {
    receipt: Receipt;
    back_url: string;
    staff: boolean;
}

function itemTitle(item: OrderItem): string {
    if (item.kind === 'pp_photo') {
        const sheets = t('order.sheet_count', { count: item.copies });
        return t('receipt.pp_title', { sheets, per: item.photos_per_sheet ?? 8 });
    }
    return item.upload?.original_name ?? t('receipt.document');
}

function itemDetail(item: OrderItem, paper: string): string {
    if (item.kind === 'pp_photo') return '';
    const pages = t('order.page_count', { count: item.page_count });
    const parts = [
        `${pages} × ${digits(String(item.copies))}`,
        paper,
        colorLabels[item.color_mode],
        sidesLabels[item.sides],
        item.binding !== 'NONE' ? bindingLabels[item.binding] : '',
    ];
    return parts.filter(Boolean).join(', ');
}

/**
 * Receipts/Show is an order's printable bill, on a thermal roll (58 or 80
 * mm) or A4. It's a receipt, not a VAT tax invoice.
 */
export default function Show({ receipt, back_url: backUrl, staff }: Props) {
    const { digits: localDigits } = useT();
    const [paper, setPaper] = useState<Paper>('80');
    useEffect(() => setPaper(savedPaper()), []);

    const choose = (_: unknown, value: Paper | null) => {
        if (!value) return;
        setPaper(value);
        window.localStorage.setItem(PAPER_KEY, value);
    };

    const { order, shop } = receipt;
    const layout = papers[paper];
    const thermal = paper !== 'a4';
    const documents = (order.items ?? []).filter((item) => item.kind !== 'collage_photo');
    const paid = order.payment_status === 'PAID';
    const method = paymentMethodLabels[order.payment_method] ?? order.payment_method;

    return (
        <Box sx={{ minHeight: '100vh', bgcolor: { xs: '#fff', sm: 'grey.100' }, py: { xs: 0, sm: 3 } }}>
            <Head title={t('receipt.title', { bill: receipt.bill_number })} />
            <style>{`${layout.page} @media print { body { background: #fff !important; } }`}</style>

            <Stack
                className="no-print"
                direction="row"
                spacing={1}
                alignItems="center"
                justifyContent="center"
                flexWrap="wrap"
                useFlexGap
                sx={{ px: 2, py: 1.5 }}
            >
                <Button href={backUrl} startIcon={<ArrowBackIcon />} color="inherit">
                    {t('common.back')}
                </Button>
                <ToggleButtonGroup
                    size="small"
                    exclusive
                    value={paper}
                    onChange={choose}
                    aria-label={t('receipt.paper')}
                >
                    {(Object.keys(papers) as Paper[]).map((key) => (
                        <ToggleButton key={key} value={key}>
                            {papers[key].label}
                        </ToggleButton>
                    ))}
                </ToggleButtonGroup>
                <Button variant="contained" startIcon={<PrintIcon />} onClick={() => window.print()}>
                    {t('receipt.print')}
                </Button>
            </Stack>

            <Box
                component="article"
                aria-label={t('receipt.label')}
                sx={{
                    width: layout.width,
                    maxWidth: '100%',
                    mx: 'auto',
                    bgcolor: '#fff',
                    color: '#000',
                    p: thermal ? '4mm' : '10mm',
                    boxShadow: { xs: 0, sm: 1 },
                    fontSize: layout.font,
                    lineHeight: 1.35,
                    fontFamily: thermal ? '"Courier New", ui-monospace, monospace' : undefined,
                    '& p': { m: 0 },
                    '@media print': { boxShadow: 0, p: 0, width: '100%' },
                }}
            >
                <Box sx={{ textAlign: 'center', mb: 1 }}>
                    <Typography sx={{ fontWeight: 700, fontSize: '1.3em', fontFamily: 'inherit' }}>
                        {shop.name}
                    </Typography>
                    {shop.address && <p>{shop.address}</p>}
                    {shop.phone && <p>{t('receipt.phone', { phone: shop.phone })}</p>}
                    {shop.pan_number && (
                        <p>
                            {t(shop.vat_registered ? 'receipt.vat_no' : 'receipt.pan_no', { number: shop.pan_number })}
                        </p>
                    )}
                    <Typography sx={{ fontWeight: 700, mt: 1, fontFamily: 'inherit', fontSize: '1.1em' }}>
                        {receipt.cancelled ? t('receipt.cancelled_bill') : t('receipt.heading')}
                    </Typography>
                </Box>

                <Rule />
                <Row label={t('receipt.bill_no')} value={localDigits(receipt.bill_number)} />
                <Row label={t('receipt.date_bs')} value={nepaliDayLong(receipt.issued)} />
                <Row
                    label={t('receipt.date_ad')}
                    value={receipt.issued_at ? shopDateTime(receipt.issued_at) : receipt.issued.ad}
                />
                <Row label={t('receipt.order')} value={order.code} />
                <Row label={t('receipt.customer')} value={order.customer_name} />
                {staff && receipt.account_name && <Row label={t('receipt.account')} value={receipt.account_name} />}
                <Rule />

                {documents.map((item) => (
                    <Line
                        key={item.id}
                        title={itemTitle(item)}
                        detail={itemDetail(item, paperLabels[order.paper_size])}
                        amount={item.subtotal_paisa}
                    />
                ))}
                {order.collage_sheets > 0 && (
                    <Line
                        title={t('receipt.photo_sheets', { count: order.collage_sheets })}
                        detail={`${localDigits(String(order.collage_sheets))} × ${paperLabels[order.paper_size]}`}
                        amount={order.collage_paisa}
                    />
                )}
                {(order.service_lines ?? []).map((line) => (
                    <Line
                        key={`s${line.id}`}
                        title={line.name}
                        detail={`${quantityLabel(line.quantity, line.unit)} × ${npr(line.unit_paisa)}`}
                        amount={line.subtotal_paisa}
                    />
                ))}
                {order.discount_kind && Boolean(order.discount_paisa) && (
                    <Line
                        title={discountLabel(order.discount_kind, order.discount_percent ?? 0)}
                        amount={-(order.discount_paisa ?? 0)}
                    />
                )}

                <Rule />
                {shop.vat_registered && receipt.vat_paisa > 0 && (
                    <>
                        <Row label={t('receipt.taxable')} value={npr(receipt.taxable_paisa)} />
                        <Row label={t('receipt.vat')} value={npr(receipt.vat_paisa)} />
                    </>
                )}
                <Row
                    label={<strong>{t('common.total')}</strong>}
                    value={<strong>{npr(order.total_paisa)}</strong>}
                    big
                />
                <Row
                    label={t('receipt.payment')}
                    value={
                        paid
                            ? t('receipt.paid_method', { method })
                            : receipt.cancelled
                              ? t('receipt.cancelled')
                              : t('receipt.not_paid')
                    }
                />
                <Rule />

                <Box sx={{ textAlign: 'center', mt: 1 }}>
                    <p>{t('receipt.thanks')}</p>
                    <Typography sx={{ fontSize: '0.85em', fontFamily: 'inherit', mt: 0.5 }}>
                        {t('receipt.not_invoice')}
                    </Typography>
                </Box>
            </Box>
        </Box>
    );
}

function Rule() {
    return <Box sx={{ borderTop: '1px dashed #000', my: 1 }} />;
}

function Row({ label, value, big = false }: { label: ReactNode; value: ReactNode; big?: boolean }) {
    return (
        <Box sx={{ display: 'flex', justifyContent: 'space-between', gap: 1, fontSize: big ? '1.15em' : undefined }}>
            <span>{label}</span>
            <span style={{ textAlign: 'right', overflowWrap: 'anywhere' }}>{value}</span>
        </Box>
    );
}

function Line({ title, detail, amount }: { title: string; detail?: string; amount: number }) {
    return (
        <Box sx={{ mb: 0.75, breakInside: 'avoid' }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', gap: 1 }}>
                <span style={{ overflowWrap: 'anywhere' }}>{title}</span>
                <span style={{ whiteSpace: 'nowrap' }}>{amount < 0 ? `−${npr(-amount)}` : npr(amount)}</span>
            </Box>
            {detail && <Box sx={{ fontSize: '0.85em' }}>{detail}</Box>}
        </Box>
    );
}
