import { Head, router, usePage, usePoll } from '@inertiajs/react';
import CheckCircleIcon from '@mui/icons-material/CheckCircle';
import DownloadIcon from '@mui/icons-material/Download';
import InsertDriveFileIcon from '@mui/icons-material/InsertDriveFile';
import LocalPrintshopIcon from '@mui/icons-material/LocalPrintshop';
import PhoneIcon from '@mui/icons-material/Phone';
import PhotoLibraryIcon from '@mui/icons-material/PhotoLibrary';
import StickyNote2Icon from '@mui/icons-material/StickyNote2';
import TaskAltIcon from '@mui/icons-material/TaskAlt';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardActions from '@mui/material/CardActions';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import Divider from '@mui/material/Divider';
import MuiLink from '@mui/material/Link';
import Paper from '@mui/material/Paper';
import Stack from '@mui/material/Stack';
import { alpha } from '@mui/material/styles';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import type { ReactNode } from 'react';

import StatusPill from '@/components/StatusPill';
import StaffLayout from '@/layouts/StaffLayout';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels, timeAgo } from '@/lib/format';
import type { Order, OrderStatus, PaymentStatus, Shop } from '@/types';

interface Props {
    shop: Shop;
    open: Order[];
    finished: Order[];
    is_owner: boolean;
}

const columns: { status: OrderStatus; title: string; accent: string }[] = [
    { status: 'PENDING', title: 'New', accent: 'secondary.main' },
    { status: 'PRINTING', title: 'Printing', accent: 'info.main' },
    { status: 'READY', title: 'Ready to collect', accent: 'success.main' },
];

const nextStep: Partial<Record<OrderStatus, { status: OrderStatus; label: string; icon: ReactNode }>> = {
    PENDING: { status: 'PRINTING', label: 'Start printing', icon: <LocalPrintshopIcon /> },
    PRINTING: { status: 'READY', label: 'Mark ready', icon: <CheckCircleIcon /> },
    READY: { status: 'COLLECTED', label: 'Collected', icon: <TaskAltIcon /> },
};

function update(order: Order, data: { status?: OrderStatus; payment_status?: PaymentStatus }) {
    router.patch(`/staff/orders/${order.id}`, data, { preserveScroll: true, preserveState: true });
}

export default function Queue({ shop, open, finished }: Props) {
    usePoll(5000, { only: ['open', 'finished'] });
    const { errors } = usePage().props as { errors?: Record<string, string> };
    const [cancelling, setCancelling] = useState<Order | null>(null);
    const [dialogOpen, setDialogOpen] = useState(false);

    const askCancel = (order: Order) => {
        setCancelling(order);
        setDialogOpen(true);
    };

    const confirmCancel = () => {
        if (cancelling) update(cancelling, { status: 'CANCELLED' });
        setDialogOpen(false);
    };

    return (
        <StaffLayout shopName={shop.name}>
            <Head title="Print queue" />

            <Stack
                direction={{ xs: 'column', sm: 'row' }}
                spacing={1}
                sx={{ mb: 2.5, justifyContent: 'space-between', alignItems: { xs: 'flex-start', sm: 'flex-end' } }}
            >
                <Box>
                    <Typography variant="h5" component="h1">
                        Print queue
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                        {open.length === 0
                            ? 'No open orders right now.'
                            : `${open.length} open order${open.length === 1 ? '' : 's'}`}
                    </Typography>
                </Box>
                <Stack direction="row" spacing={1} sx={{ alignItems: 'center', color: 'text.secondary' }}>
                    <Box
                        sx={{
                            width: 8,
                            height: 8,
                            borderRadius: '50%',
                            bgcolor: 'success.main',
                            boxShadow: (theme) => `0 0 0 4px ${alpha(theme.palette.success.main, 0.18)}`,
                        }}
                    />
                    <Typography variant="caption">Live, refreshes every few seconds</Typography>
                </Stack>
            </Stack>

            <Stack spacing={1.5} sx={{ mb: shop.accepting_orders === false || errors?.status ? 2.5 : 0 }}>
                {shop.accepting_orders === false && (
                    <Alert severity="warning">
                        Online orders are switched off. Customers see a notice when they scan your QR code.
                    </Alert>
                )}
                {errors?.status && <Alert severity="error">{errors.status}</Alert>}
            </Stack>

            <Box
                sx={{
                    display: 'grid',
                    gap: 2,
                    gridTemplateColumns: { xs: '1fr', lg: 'repeat(3, minmax(0, 1fr))' },
                    alignItems: 'start',
                }}
            >
                {columns.map((column) => {
                    const orders = open.filter((o) => o.status === column.status);
                    return (
                        <Box
                            component="section"
                            key={column.status}
                            sx={{
                                bgcolor: (theme) => alpha(theme.palette.text.primary, 0.04),
                                borderRadius: 1.5,
                                p: 1.5,
                                borderTop: 4,
                                borderColor: column.accent,
                            }}
                        >
                            <Stack
                                direction="row"
                                sx={{ alignItems: 'center', justifyContent: 'space-between', px: 0.5, mb: 1.5 }}
                            >
                                <Typography variant="subtitle1" component="h2" sx={{ fontWeight: 700 }}>
                                    {column.title}
                                </Typography>
                                <Chip
                                    size="small"
                                    label={orders.length}
                                    aria-label={`${orders.length} orders`}
                                    sx={{ bgcolor: 'background.paper', fontWeight: 700, minWidth: 32 }}
                                />
                            </Stack>
                            <Stack spacing={1.5}>
                                {orders.length === 0 && (
                                    <Typography
                                        variant="body2"
                                        color="text.disabled"
                                        sx={{ textAlign: 'center', py: 4 }}
                                    >
                                        Nothing here
                                    </Typography>
                                )}
                                {orders.map((order) => (
                                    <OrderCard key={order.id} order={order} onCancel={askCancel} />
                                ))}
                            </Stack>
                        </Box>
                    );
                })}
            </Box>

            <Box component="section" sx={{ mt: 5 }}>
                <Typography variant="h6" component="h2" sx={{ mb: 1.5 }}>
                    Finished in the last 24 hours
                </Typography>
                {finished.length === 0 ? (
                    <Typography variant="body2" color="text.disabled">
                        None yet.
                    </Typography>
                ) : (
                    <TableContainer component={Paper} variant="outlined">
                        <Table size="small" sx={{ minWidth: 520 }}>
                            <TableHead>
                                <TableRow>
                                    <TableCell>Code</TableCell>
                                    <TableCell>Customer</TableCell>
                                    <TableCell>Status</TableCell>
                                    <TableCell align="right">Total</TableCell>
                                    <TableCell align="right">Payment</TableCell>
                                </TableRow>
                            </TableHead>
                            <TableBody>
                                {finished.map((order) => (
                                    <TableRow key={order.id} hover sx={{ '&:last-child td': { borderBottom: 0 } }}>
                                        <TableCell sx={{ fontFamily: 'monospace', fontWeight: 700 }}>
                                            {order.code}
                                        </TableCell>
                                        <TableCell>{order.customer_name}</TableCell>
                                        <TableCell>
                                            <StatusPill status={order.status} />
                                        </TableCell>
                                        <TableCell align="right" sx={{ color: 'text.secondary' }}>
                                            {npr(order.total_paisa)}
                                        </TableCell>
                                        <TableCell
                                            align="right"
                                            sx={{
                                                fontWeight: 600,
                                                color: order.payment_status === 'PAID' ? 'success.main' : 'error.main',
                                            }}
                                        >
                                            {order.payment_status === 'PAID' ? 'Paid' : 'Unpaid'}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </TableContainer>
                )}
            </Box>

            <Dialog
                open={dialogOpen}
                onClose={() => setDialogOpen(false)}
                aria-labelledby="cancel-order-title"
                fullWidth
                maxWidth="xs"
                slotProps={{ transition: { onExited: () => setCancelling(null) } }}
            >
                <DialogTitle id="cancel-order-title">Cancel order {cancelling?.code}?</DialogTitle>
                <DialogContent>
                    <DialogContentText>
                        {cancelling?.customer_name}'s order will be removed from the queue. This can't be undone.
                    </DialogContentText>
                </DialogContent>
                <DialogActions sx={{ px: 3, pb: 2 }}>
                    <Button color="inherit" onClick={() => setDialogOpen(false)} autoFocus>
                        Keep order
                    </Button>
                    <Button variant="contained" color="error" onClick={confirmCancel}>
                        Cancel order
                    </Button>
                </DialogActions>
            </Dialog>
        </StaffLayout>
    );
}

function OrderCard({ order, onCancel }: { order: Order; onCancel: (order: Order) => void }) {
    const next = nextStep[order.status];
    const documents = (order.items ?? []).filter((i) => i.kind === 'document');
    const photos = (order.items ?? []).filter((i) => i.kind === 'collage_photo');
    const paid = order.payment_status === 'PAID';

    return (
        <Card component="article" elevation={0} sx={{ boxShadow: '0 1px 2px rgba(28, 25, 23, 0.06)' }}>
            <CardContent sx={{ pb: 1 }}>
                <Stack direction="row" spacing={1} sx={{ justifyContent: 'space-between', alignItems: 'flex-start' }}>
                    <Box sx={{ minWidth: 0 }}>
                        <Typography
                            sx={{
                                fontFamily: 'monospace',
                                fontSize: 22,
                                fontWeight: 700,
                                letterSpacing: '0.08em',
                                color: 'primary.dark',
                                lineHeight: 1.2,
                            }}
                        >
                            {order.code}
                        </Typography>
                        <Typography variant="body2" sx={{ fontWeight: 600 }} noWrap>
                            {order.customer_name}
                        </Typography>
                        {order.customer_phone && (
                            <MuiLink
                                href={`tel:${order.customer_phone}`}
                                variant="caption"
                                underline="hover"
                                sx={{ display: 'inline-flex', alignItems: 'center', gap: 0.5 }}
                            >
                                <PhoneIcon sx={{ fontSize: 14 }} />
                                {order.customer_phone}
                            </MuiLink>
                        )}
                    </Box>
                    <Stack spacing={0.75} sx={{ alignItems: 'flex-end', flexShrink: 0 }}>
                        <Typography variant="caption" color="text.secondary">
                            {timeAgo(order.created_at)}
                        </Typography>
                        <Chip
                            size="small"
                            label={paperLabels[order.paper_size]}
                            sx={{
                                fontWeight: 700,
                                color: 'primary.dark',
                                bgcolor: (theme) => alpha(theme.palette.primary.main, 0.1),
                            }}
                        />
                    </Stack>
                </Stack>

                <Stack spacing={1} sx={{ mt: 1.5 }}>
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
                            <MuiLink
                                href={`/staff/orders/${order.id}/files/${item.id}`}
                                title="Download file"
                                variant="body2"
                                sx={{ display: 'flex', alignItems: 'center', gap: 0.75, fontWeight: 600, minWidth: 0 }}
                            >
                                <InsertDriveFileIcon sx={{ fontSize: 18, flexShrink: 0 }} />
                                <Box
                                    component="span"
                                    sx={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                                >
                                    {item.upload?.original_name ?? 'File'}
                                </Box>
                                <DownloadIcon sx={{ fontSize: 18, ml: 'auto', flexShrink: 0 }} />
                            </MuiLink>
                            <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 0.25 }}>
                                {item.page_count}p × {item.copies} · {colorLabels[item.color_mode]} ·{' '}
                                {sidesLabels[item.sides]}
                                {item.binding !== 'NONE' && ` · ${bindingLabels[item.binding]}`}
                            </Typography>
                        </Box>
                    ))}
                    {photos.length > 0 && (
                        <Box
                            sx={{
                                bgcolor: (theme) => alpha(theme.palette.secondary.main, 0.12),
                                borderRadius: 1,
                                px: 1.5,
                                py: 1,
                            }}
                        >
                            <Typography
                                variant="body2"
                                sx={{ fontWeight: 600, display: 'flex', alignItems: 'center', gap: 0.75 }}
                            >
                                <PhotoLibraryIcon sx={{ fontSize: 18, color: 'secondary.dark' }} />
                                Photo sheet: {photos.length} photos on {order.collage_sheets} sheet
                                {order.collage_sheets === 1 ? '' : 's'}
                            </Typography>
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

                {order.note && (
                    <Alert
                        severity="warning"
                        icon={<StickyNote2Icon fontSize="small" />}
                        sx={{ mt: 1, py: 0, '& .MuiAlert-message': { fontSize: 13 } }}
                    >
                        Note: {order.note}
                    </Alert>
                )}

                <Stack direction="row" sx={{ mt: 1.5, alignItems: 'center', justifyContent: 'space-between' }}>
                    <Typography variant="h6" component="p" sx={{ fontWeight: 700 }}>
                        {npr(order.total_paisa)}
                    </Typography>
                    <Chip
                        size="small"
                        clickable
                        onClick={() => update(order, { payment_status: paid ? 'UNPAID' : 'PAID' })}
                        icon={paid ? <CheckCircleIcon /> : undefined}
                        label={paid ? 'Paid' : 'Mark paid'}
                        color={paid ? 'success' : 'error'}
                        variant={paid ? 'filled' : 'outlined'}
                        title={paid ? 'Paid. Click to mark unpaid' : 'Mark this order as paid'}
                        sx={{ fontWeight: 700 }}
                    />
                </Stack>
            </CardContent>

            <Divider />

            <CardActions sx={{ px: 2, py: 1.5, gap: 1 }}>
                {next && (
                    <Button
                        variant="contained"
                        fullWidth
                        startIcon={next.icon}
                        onClick={() => update(order, { status: next.status })}
                    >
                        {next.label}
                    </Button>
                )}
                <Button color="inherit" onClick={() => onCancel(order)} sx={{ color: 'text.secondary', flexShrink: 0 }}>
                    Cancel
                </Button>
            </CardActions>
        </Card>
    );
}
