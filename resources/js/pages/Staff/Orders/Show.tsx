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

const nextStep: Partial<Record<OrderStatus, { status: OrderStatus; label: string; icon: ReactNode }>> = {
    PENDING: { status: 'PRINTING', label: 'Start printing', icon: <LocalPrintshopIcon /> },
    PRINTING: { status: 'READY', label: 'Mark ready', icon: <CheckCircleIcon /> },
    READY: { status: 'COLLECTED', label: 'Collected', icon: <TaskAltIcon /> },
};

const open: OrderStatus[] = ['PENDING', 'PRINTING', 'READY'];

export default function OrderShow({ shop, order, payment = null }: Props) {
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
            <Head title={`Order ${order.code}`} />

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
                All orders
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
                                    {order.source === 'counter' ? 'Taken at the counter' : 'Placed'}{' '}
                                    {shopDateTime(order.created_at)}
                                    {bsOfInstant(order.created_at) && ` · ${bsOfInstant(order.created_at)} BS`}
                                </Typography>
                            </Box>
                            <Stack spacing={0.75} sx={{ alignItems: 'flex-end' }}>
                                <StatusPill status={order.status} />
                                {order.source === 'counter' && (
                                    <Chip size="small" icon={<StorefrontIcon />} label="Counter" variant="outlined" />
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
                                    Services
                                </Typography>
                                <ServiceLines lines={services} />
                            </>
                        )}

                        {fileCount > 0 && <Divider sx={{ my: 2 }} />}

                        {fileCount > 0 && (
                            <Stack direction="row" spacing={1} sx={{ alignItems: 'center', mb: 1.5, flexWrap: 'wrap' }}>
                                <Typography variant="h6" component="h2">
                                    Files
                                </Typography>
                                <Chip size="small" label={paperLabels[order.paper_size]} sx={{ fontWeight: 700 }} />
                                <Button
                                    size="small"
                                    startIcon={<FolderZipIcon />}
                                    href={`/staff/orders/${order.id}/files.zip`}
                                    sx={{ ml: 'auto' }}
                                >
                                    Download all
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
                                                {item.upload?.original_name ?? 'File'}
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
                                        {item.page_count}p × {item.copies} · {colorLabels[item.color_mode]} ·{' '}
                                        {sidesLabels[item.sides]}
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
                                            Photo sheet: {photos.length} photos on {order.collage_sheets} sheet
                                            {order.collage_sheets === 1 ? '' : 's'}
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
                                                Photo {i + 1}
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
                            Total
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
                                            {next.label}
                                        </Button>
                                    )}
                                    <Button color="error" fullWidth onClick={() => setConfirming(true)}>
                                        Cancel order
                                    </Button>
                                </Stack>
                                {order.status === 'PRINTING' && order.customer_phone && (
                                    <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 1 }}>
                                        Marking it ready also texts the customer, when SMS is set up.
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
                <DialogTitle id="cancel-order-title">Cancel order {order.code}?</DialogTitle>
                <DialogContent>
                    <DialogContentText>
                        {order.customer_name}'s order will be removed from the queue. This can't be undone.
                    </DialogContentText>
                </DialogContent>
                <DialogActions sx={{ px: 3, pb: 2 }}>
                    <Button color="inherit" onClick={() => setConfirming(false)} autoFocus>
                        Keep order
                    </Button>
                    <Button
                        variant="contained"
                        color="error"
                        onClick={() => {
                            setConfirming(false);
                            update({ status: 'CANCELLED' });
                        }}
                    >
                        Cancel order
                    </Button>
                </DialogActions>
            </Dialog>
        </StaffLayout>
    );
}
