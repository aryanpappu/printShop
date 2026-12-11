import { Head, router, usePage } from '@inertiajs/react';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import CheckCircleIcon from '@mui/icons-material/CheckCircle';
import DownloadIcon from '@mui/icons-material/Download';
import FolderZipIcon from '@mui/icons-material/FolderZip';
import InsertDriveFileIcon from '@mui/icons-material/InsertDriveFile';
import LocalPrintshopIcon from '@mui/icons-material/LocalPrintshop';
import PhoneIcon from '@mui/icons-material/Phone';
import PhotoLibraryIcon from '@mui/icons-material/PhotoLibrary';
import StickyNote2Icon from '@mui/icons-material/StickyNote2';
import StorefrontIcon from '@mui/icons-material/Storefront';
import TaskAltIcon from '@mui/icons-material/TaskAlt';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import Divider from '@mui/material/Divider';
import MuiLink from '@mui/material/Link';
import Stack from '@mui/material/Stack';
import { alpha } from '@mui/material/styles';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import type { MouseEvent, ReactNode } from 'react';

import { digits, t, useT } from '@/i18n';
import type { TKey } from '@/i18n';
import ContactCustomer from '@/components/ContactCustomer';
import { OriginalFileLink, PageRangeChip, PPSheetBlock, StaffFileThumb } from '@/components/files/StaffFileExtras';
import OrderDiscount, { StudentChip } from '@/components/OrderDiscount';
import ServiceLines from '@/components/ServiceLines';
import StatusPill from '@/components/StatusPill';
import StaffPaymentPanel from '@/components/payments/StaffPaymentPanel';
import StaffLayout from '@/layouts/StaffLayout';
import { shopDateTime } from '@/lib/dates';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels } from '@/lib/format';
import { bsOfInstant } from '@/lib/nepaliDate';
import type { Order, OrderStatus, PaymentStatus, Shop } from '@/types';
import type { StaffPayment } from '@/types/payments';

interface Props {
    shop: Shop;
    order: Order;
    /** Accounts, online attempts and payment methods (components/payments). */
    payment?: StaffPayment | null;
}

const nextStep: Partial<Record<OrderStatus, { status: OrderStatus; label: TKey; icon: ReactNode }>> = {
    PENDING: { status: 'PRINTING', label: 'queue.start_printing', icon: <LocalPrintshopIcon /> },
    PRINTING: { status: 'READY', label: 'queue.mark_ready', icon: <CheckCircleIcon /> },
    READY: { status: 'COLLECTED', label: 'status.COLLECTED', icon: <TaskAltIcon /> },
};

const open: OrderStatus[] = ['PENDING', 'PRINTING', 'READY'];

export default function OrderShow({ shop, order, payment = null }: Props) {
    useT();
    const { errors } = usePage().props as { errors?: Record<string, string> };
    const [confirming, setConfirming] = useState(false);

    const update = (data: { status?: OrderStatus; payment_status?: PaymentStatus }) => {
        router.patch(`/staff/orders/${order.id}`, data, { preserveScroll: true });
    };

    const next = nextStep[order.status];
    const documents = (order.items ?? []).filter((i) => i.kind === 'document');
    const photos = (order.items ?? []).filter((i) => i.kind === 'collage_photo');
    const services = order.service_lines ?? [];
    const fileCount = documents.length + photos.length;

    return (
        <StaffLayout shopName={shop.name}>
            <Head title={t('status_page.title', { code: order.code })} />

            <Button
                href="/staff/orders"
                onClick={(e: MouseEvent) => {
                    e.preventDefault();
                    router.visit('/staff/orders');
                }}
                startIcon={<ArrowBackIcon />}
                color="inherit"
                size="small"
                sx={{ mb: 2, color: 'text.secondary' }}
            >
                {t('order_show.all_orders')}
            </Button>

            {errors?.status && (
                <Alert severity="error" sx={{ mb: 2 }}>
                    {errors.status}
                </Alert>
            )}

            <Box
                sx={{
                    display: 'grid',
                    gap: 2.5,
                    gridTemplateColumns: { xs: '1fr', md: 'minmax(0, 2fr) minmax(0, 1fr)' },
                    alignItems: 'start',
                }}
            >
                <Card variant="outlined">
                    <CardContent>
                        <Stack
                            direction="row"
                            spacing={2}
                            sx={{ justifyContent: 'space-between', alignItems: 'flex-start', mb: 2 }}
                        >
                            <Box sx={{ minWidth: 0 }}>
                                <Typography
                                    component="h1"
                                    sx={{
                                        fontFamily: 'monospace',
                                        fontSize: 30,
                                        fontWeight: 700,
                                        letterSpacing: '0.08em',
                                        color: 'primary.dark',
                                        lineHeight: 1.2,
                                    }}
                                >
                                    {order.code}
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    {order.source === 'counter' ? t('order_show.taken_counter') : t('orders.placed')}{' '}
                                    {shopDateTime(order.created_at)}
                                    {bsOfInstant(order.created_at) &&
                                        ` · ${t('order_show.bs', { date: bsOfInstant(order.created_at) })}`}
                                </Typography>
                            </Box>
                            <Stack spacing={0.75} sx={{ alignItems: 'flex-end' }}>
                                <StatusPill status={order.status} />
                                {order.source === 'counter' && (
                                    <Chip
                                        size="small"
                                        icon={<StorefrontIcon />}
                                        label={t('common.counter')}
                                        variant="outlined"
                                    />
                                )}
                            </Stack>
                        </Stack>

                        <Typography variant="subtitle1" sx={{ fontWeight: 700 }}>
                            {order.customer_name}
                        </Typography>
                        {order.customer_phone && (
                            <MuiLink
                                href={`tel:${order.customer_phone}`}
                                variant="body2"
                                underline="hover"
                                sx={{ display: 'inline-flex', alignItems: 'center', gap: 0.5 }}
                            >
                                <PhoneIcon sx={{ fontSize: 16 }} />
                                {order.customer_phone}
                            </MuiLink>
                        )}
                        {order.customer_phone && (
                            <Box sx={{ mt: 1.5 }}>
                                <ContactCustomer order={order} shopName={shop.name} size="medium" />
                            </Box>
                        )}

                        {order.note && (
                            <Alert severity="warning" icon={<StickyNote2Icon fontSize="small" />} sx={{ mt: 2 }}>
                                {order.note}
                            </Alert>
                        )}

                        {services.length > 0 && (
                            <>
                                <Divider sx={{ my: 2 }} />
                                <Typography variant="h6" component="h2" sx={{ mb: 1.5 }}>
                                    {t('order_show.services')}
                                </Typography>
                                <ServiceLines lines={services} />
                            </>
                        )}

                        {fileCount > 0 && <Divider sx={{ my: 2 }} />}

                        {fileCount > 0 && (
                            <Stack direction="row" spacing={1} sx={{ alignItems: 'center', mb: 1.5, flexWrap: 'wrap' }}>
                                <Typography variant="h6" component="h2">
                                    {t('order_show.files')}
                                </Typography>
                                <Chip size="small" label={paperLabels[order.paper_size]} sx={{ fontWeight: 700 }} />
                                <Button
                                    size="small"
                                    startIcon={<FolderZipIcon />}
                                    href={`/staff/orders/${order.id}/files.zip`}
                                    sx={{ ml: 'auto' }}
                                >
                                    {t('order_show.download_all')}
                                </Button>
                            </Stack>
                        )}

                        <Stack spacing={1}>
                            {documents.map((item) => (
                                <Box
                                    key={item.id}
                                    sx={{
                                        bgcolor: (theme) => alpha(theme.palette.text.primary, 0.035),
                                        borderRadius: 1,
                                        px: 1.5,
                                        py: 1,
                                    }}
                                >
                                    <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
                                        <StaffFileThumb order={order} item={item} />
                                        <MuiLink
                                            href={`/staff/orders/${order.id}/files/${item.id}`}
                                            variant="body2"
                                            sx={{
                                                display: 'flex',
                                                alignItems: 'center',
                                                gap: 0.75,
                                                fontWeight: 600,
                                                minWidth: 0,
                                                flex: 1,
                                            }}
                                        >
                                            <InsertDriveFileIcon sx={{ fontSize: 18, flexShrink: 0 }} />
                                            <Box
                                                component="span"
                                                sx={{
                                                    overflow: 'hidden',
                                                    textOverflow: 'ellipsis',
                                                    whiteSpace: 'nowrap',
                                                }}
                                            >
                                                {item.upload?.original_name ?? t('common.file')}
                                            </Box>
                                            <DownloadIcon sx={{ fontSize: 18, ml: 'auto', flexShrink: 0 }} />
                                        </MuiLink>
                                        <Typography variant="body2" sx={{ fontWeight: 600, flexShrink: 0 }}>
                                            {npr(item.subtotal_paisa)}
                                        </Typography>
                                    </Stack>
                                    <Typography
                                        variant="caption"
                                        color="text.secondary"
                                        component="p"
                                        sx={{ mt: 0.25 }}
                                    >
                                        {t('queue.pages_short', { n: item.page_count })} × {digits(String(item.copies))}{' '}
                                        · {colorLabels[item.color_mode]} · {sidesLabels[item.sides]}
                                        {item.binding !== 'NONE' && ` · ${bindingLabels[item.binding]}`}
                                    </Typography>
                                    <PageRangeChip item={item} />
                                    <OriginalFileLink order={order} item={item} />
                                </Box>
                            ))}

                            <PPSheetBlock order={order} />

                            {photos.length > 0 && (
                                <Box
                                    sx={{
                                        bgcolor: (theme) => alpha(theme.palette.secondary.main, 0.12),
                                        borderRadius: 1,
                                        px: 1.5,
                                        py: 1,
                                    }}
                                >
                                    <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
                                        <Typography
                                            variant="body2"
                                            sx={{
                                                fontWeight: 600,
                                                display: 'flex',
                                                alignItems: 'center',
                                                gap: 0.75,
                                                flex: 1,
                                            }}
                                        >
                                            <PhotoLibraryIcon sx={{ fontSize: 18, color: 'secondary.dark' }} />
                                            {t('queue.photo_sheet', {
                                                photos: t('order.photo_count', { count: photos.length }),
                                                sheets: t('order.sheet_count', { count: order.collage_sheets }),
                                            })}
                                        </Typography>
                                        <Typography variant="body2" sx={{ fontWeight: 600 }}>
                                            {npr(order.collage_paisa)}
                                        </Typography>
                                    </Stack>
                                    <Stack
                                        direction="row"
                                        useFlexGap
                                        sx={{ flexWrap: 'wrap', columnGap: 1.5, rowGap: 0.5, mt: 0.5 }}
                                    >
                                        {photos.map((item, i) => (
                                            <MuiLink
                                                key={item.id}
                                                href={`/staff/orders/${order.id}/files/${item.id}`}
                                                variant="caption"
                                                sx={{ fontWeight: 600 }}
                                            >
                                                {t('queue.photo_n', { n: i + 1 })}
                                            </MuiLink>
                                        ))}
                                    </Stack>
                                </Box>
                            )}
                        </Stack>
                    </CardContent>
                </Card>

                <Card variant="outlined">
                    <CardContent>
                        <OrderDiscount order={order} />
                        <Typography variant="caption" color="text.secondary" component="p">
                            {t('common.total')}
                        </Typography>
                        <Typography variant="h4" component="p" sx={{ fontWeight: 700, mb: 1 }}>
                            {npr(order.total_paisa)}
                        </Typography>
                        <StudentChip order={order} size="medium" />
                        <StaffPaymentPanel order={order} payment={payment} />

                        {open.includes(order.status) && (
                            <>
                                <Divider sx={{ my: 2 }} />
                                <Stack spacing={1}>
                                    {next && (
                                        <Button
                                            variant="contained"
                                            size="large"
                                            fullWidth
                                            startIcon={next.icon}
                                            onClick={() => update({ status: next.status })}
                                        >
                                            {t(next.label)}
                                        </Button>
                                    )}
                                    <Button color="error" fullWidth onClick={() => setConfirming(true)}>
                                        {t('queue.cancel_order')}
                                    </Button>
                                </Stack>
                                {order.status === 'PRINTING' && order.customer_phone && (
                                    <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 1 }}>
                                        {t('order_show.ready_sms')}
                                    </Typography>
                                )}
                            </>
                        )}
                    </CardContent>
                </Card>
            </Box>

            <Dialog
                open={confirming}
                onClose={() => setConfirming(false)}
                aria-labelledby="cancel-order-title"
                fullWidth
                maxWidth="xs"
            >
                <DialogTitle id="cancel-order-title">{t('queue.cancel_title', { code: order.code })}</DialogTitle>
                <DialogContent>
                    <DialogContentText>{t('queue.cancel_body', { name: order.customer_name })}</DialogContentText>
                </DialogContent>
                <DialogActions sx={{ px: 3, pb: 2 }}>
                    <Button color="inherit" onClick={() => setConfirming(false)} autoFocus>
                        {t('queue.keep')}
                    </Button>
                    <Button
                        variant="contained"
                        color="error"
                        onClick={() => {
                            setConfirming(false);
                            update({ status: 'CANCELLED' });
                        }}
                    >
                        {t('queue.cancel_order')}
                    </Button>
                </DialogActions>
            </Dialog>
        </StaffLayout>
    );
}
