import { Head, router, usePage, usePoll } from '@inertiajs/react';
import AddIcon from '@mui/icons-material/Add';
import CheckCircleIcon from '@mui/icons-material/CheckCircle';
import DownloadIcon from '@mui/icons-material/Download';
import FolderZipIcon from '@mui/icons-material/FolderZip';
import InsertDriveFileIcon from '@mui/icons-material/InsertDriveFile';
import KeyboardIcon from '@mui/icons-material/Keyboard';
import LocalPrintshopIcon from '@mui/icons-material/LocalPrintshop';
import NotificationsActiveIcon from '@mui/icons-material/NotificationsActive';
import PhoneIcon from '@mui/icons-material/Phone';
import PhotoLibraryIcon from '@mui/icons-material/PhotoLibrary';
import StickyNote2Icon from '@mui/icons-material/StickyNote2';
import StorefrontIcon from '@mui/icons-material/Storefront';
import TaskAltIcon from '@mui/icons-material/TaskAlt';
import VolumeOffIcon from '@mui/icons-material/VolumeOff';
import VolumeUpIcon from '@mui/icons-material/VolumeUp';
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
import IconButton from '@mui/material/IconButton';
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
import Tooltip from '@mui/material/Tooltip';
import Typography from '@mui/material/Typography';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { ReactNode } from 'react';

import { digits, t, useT } from '@/i18n';
import type { TKey } from '@/i18n';
import ContactCustomer from '@/components/ContactCustomer';
import { OriginalFileLink, PageRangeChip, PPSheetBlock } from '@/components/files/StaffFileExtras';
import { StudentChip } from '@/components/OrderDiscount';
import { QueuePaymentChips } from '@/components/payments/StaffPaymentPanel';
import ServiceLines from '@/components/ServiceLines';
import StatusPill from '@/components/StatusPill';
import StaffLayout from '@/layouts/StaffLayout';
import {
    askNotifyPermission,
    beep,
    isMuted,
    notify,
    notifyPermission,
    setMuted as saveMuted,
    unlockSound,
} from '@/lib/alerts';
import type { NotifyPermission } from '@/lib/alerts';
import { FOCUS_SEARCH_KEY } from '@/lib/counter';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels, timeAgo } from '@/lib/format';
import type { Order, OrderStatus, PaymentStatus, Shop } from '@/types';

interface Props {
    shop: Shop;
    open: Order[];
    finished: Order[];
    is_owner: boolean;
    open_total?: number;
}

const columns: { status: OrderStatus; title: TKey; accent: string }[] = [
    { status: 'PENDING', title: 'queue.col.new', accent: 'secondary.main' },
    { status: 'PRINTING', title: 'status.PRINTING', accent: 'info.main' },
    { status: 'READY', title: 'queue.col.ready', accent: 'success.main' },
];

const nextStep: Partial<Record<OrderStatus, { status: OrderStatus; label: TKey; icon: ReactNode }>> = {
    PENDING: { status: 'PRINTING', label: 'queue.start_printing', icon: <LocalPrintshopIcon /> },
    PRINTING: { status: 'READY', label: 'queue.mark_ready', icon: <CheckCircleIcon /> },
    READY: { status: 'COLLECTED', label: 'status.COLLECTED', icon: <TaskAltIcon /> },
};

const shortcuts: [string, TKey][] = [
    ['N', 'queue.new_counter'],
    ['/', 'queue.key.search'],
    ['← ↑ → ↓', 'queue.key.pick'],
    ['Enter', 'queue.key.move'],
    ['D', 'queue.key.zip'],
    ['Esc', 'queue.key.clear'],
    ['?', 'queue.key.help'],
];

function update(order: Order, data: { status?: OrderStatus; payment_status?: PaymentStatus }) {
    router.patch(`/staff/orders/${order.id}`, data, { preserveScroll: true, preserveState: true });
}

function hasFiles(order: Order) {
    return (order.items ?? []).length > 0;
}

function zipUrl(order: Order) {
    return `/staff/orders/${order.id}/files.zip`;
}

function typing(target: EventTarget | null) {
    if (!(target instanceof HTMLElement)) return false;
    return target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName);
}

export default function Queue({ shop, open, finished, open_total }: Props) {
    useT();
    usePoll(5000, { only: ['open', 'finished'] });
    const { errors } = usePage().props as { errors?: Record<string, string> };
    const [cancelling, setCancelling] = useState<Order | null>(null);
    const [dialogOpen, setDialogOpen] = useState(false);
    const [helpOpen, setHelpOpen] = useState(false);
    const [muted, setMuted] = useState(false);
    const [permission, setPermission] = useState<NotifyPermission>('unsupported');
    const [selected, setSelected] = useState<string | null>(null);
    const known = useRef<Set<string> | null>(null);

    const grouped = useMemo(() => columns.map((column) => open.filter((o) => o.status === column.status)), [open]);

    useEffect(() => {
        setMuted(isMuted());
        setPermission(notifyPermission());

        // Browsers play sound only after the page has been touched once.
        const unlock = () => unlockSound();
        window.addEventListener('pointerdown', unlock);
        window.addEventListener('keydown', unlock);
        return () => {
            window.removeEventListener('pointerdown', unlock);
            window.removeEventListener('keydown', unlock);
        };
    }, []);

    // Alert only for orders that weren't in the previous poll. Counter orders
    // are entered by staff themselves, so they never beep.
    useEffect(() => {
        const ids = new Set(open.map((o) => o.id));
        if (known.current === null) {
            known.current = ids;
            return;
        }

        const arrived = open.filter((o) => !known.current!.has(o.id) && o.source !== 'counter');
        known.current = ids;
        if (arrived.length === 0) return;

        if (!isMuted()) beep();
        if (document.visibilityState !== 'visible' || !document.hasFocus()) {
            notify(
                arrived.length === 1
                    ? t('queue.notify_single', { code: arrived[0].code })
                    : t('queue.notify_many', { n: arrived.length }),
                arrived.length === 1
                    ? `${arrived[0].customer_name}, ${npr(arrived[0].total_paisa)}`
                    : `${shop.name}: ${arrived.map((o) => o.code).join(', ')}`,
            );
        }
    }, [open, shop.name]);

    // Forget a picked card once it leaves the queue.
    useEffect(() => {
        if (selected && !open.some((o) => o.id === selected)) setSelected(null);
    }, [open, selected]);

    useEffect(() => {
        if (selected) document.getElementById(`order-${selected}`)?.scrollIntoView({ block: 'nearest' });
    }, [selected]);

    const askCancel = (order: Order) => {
        setCancelling(order);
        setDialogOpen(true);
    };

    const confirmCancel = () => {
        if (cancelling) update(cancelling, { status: 'CANCELLED' });
        setDialogOpen(false);
    };

    const toggleMuted = () => {
        const next = !muted;
        setMuted(next);
        saveMuted(next);
        if (!next) {
            unlockSound();
            beep();
        }
    };

    const turnOnNotifications = async () => {
        setPermission(await askNotifyPermission());
    };

    const move = useCallback(
        (key: string) => {
            const position = (id: string | null) => {
                for (let c = 0; c < grouped.length; c++) {
                    const r = grouped[c].findIndex((o) => o.id === id);
                    if (r >= 0) return { c, r };
                }
                return null;
            };

            const at = position(selected);
            if (!at) {
                const first = grouped.find((list) => list.length > 0)?.[0];
                setSelected(first?.id ?? null);
                return;
            }

            if (key === 'ArrowUp' || key === 'ArrowDown') {
                const list = grouped[at.c];
                const r = Math.min(list.length - 1, Math.max(0, at.r + (key === 'ArrowDown' ? 1 : -1)));
                setSelected(list[r].id);
                return;
            }

            const step = key === 'ArrowRight' ? 1 : -1;
            for (let c = at.c + step; c >= 0 && c < grouped.length; c += step) {
                if (grouped[c].length > 0) {
                    setSelected(grouped[c][Math.min(at.r, grouped[c].length - 1)].id);
                    return;
                }
            }
        },
        [grouped, selected],
    );

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if (event.ctrlKey || event.metaKey || event.altKey || typing(event.target)) return;
            // Enter on a focused button or link already presses it.
            if (event.key === 'Enter' && event.target instanceof HTMLElement && event.target.closest('a, button')) {
                return;
            }
            if (dialogOpen || helpOpen) return;

            const order = open.find((o) => o.id === selected);
            switch (event.key) {
                case 'n':
                case 'N':
                    event.preventDefault();
                    router.visit('/staff/orders/new');
                    break;
                case '/':
                    event.preventDefault();
                    sessionStorage.setItem(FOCUS_SEARCH_KEY, '1');
                    router.visit('/staff/orders');
                    break;
                case '?':
                    event.preventDefault();
                    setHelpOpen(true);
                    break;
                case 'ArrowUp':
                case 'ArrowDown':
                case 'ArrowLeft':
                case 'ArrowRight':
                    event.preventDefault();
                    move(event.key);
                    break;
                case 'Enter': {
                    const next = order ? nextStep[order.status] : undefined;
                    if (order && next) {
                        event.preventDefault();
                        update(order, { status: next.status });
                    }
                    break;
                }
                case 'd':
                case 'D':
                    if (order && hasFiles(order)) {
                        event.preventDefault();
                        window.location.assign(zipUrl(order));
                    }
                    break;
                case 'Escape':
                    setSelected(null);
                    break;
            }
        };

        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [open, selected, move, dialogOpen, helpOpen]);

    const title = open.length > 0 ? `(${digits(String(open.length))}) ${t('queue.title')}` : t('queue.title');

    return (
        <StaffLayout shopName={shop.name}>
            <Head title={title} />

            <Stack
                direction={{ xs: 'column', sm: 'row' }}
                spacing={1.5}
                sx={{ mb: 2.5, justifyContent: 'space-between', alignItems: { xs: 'stretch', sm: 'flex-end' } }}
            >
                <Box>
                    <Typography variant="h5" component="h1">
                        {t('queue.title')}
                    </Typography>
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
                        <Typography variant="body2">
                            {open.length === 0 ? t('queue.none_open') : t('queue.open_count', { count: open.length })}
                        </Typography>
                    </Stack>
                </Box>
                <Stack direction="row" spacing={1} sx={{ alignItems: 'center', flexWrap: 'wrap' }} useFlexGap>
                    <Tooltip title={muted ? t('queue.sound_off') : t('queue.sound_on')}>
                        <IconButton
                            onClick={toggleMuted}
                            aria-label={muted ? t('queue.sound_turn_on') : t('queue.sound_mute')}
                            aria-pressed={muted}
                        >
                            {muted ? <VolumeOffIcon /> : <VolumeUpIcon />}
                        </IconButton>
                    </Tooltip>
                    {permission === 'default' && (
                        <Button color="inherit" startIcon={<NotificationsActiveIcon />} onClick={turnOnNotifications}>
                            {t('queue.alerts_on')}
                        </Button>
                    )}
                    <Tooltip title={t('queue.shortcuts_tip')}>
                        <IconButton
                            onClick={() => setHelpOpen(true)}
                            aria-label={t('queue.shortcuts')}
                            sx={{ display: { xs: 'none', md: 'inline-flex' } }}
                        >
                            <KeyboardIcon />
                        </IconButton>
                    </Tooltip>
                    <Button
                        variant="contained"
                        size="large"
                        startIcon={<AddIcon />}
                        href="/staff/orders/new"
                        onClick={(event) => {
                            event.preventDefault();
                            router.visit('/staff/orders/new');
                        }}
                        sx={{ flexGrow: { xs: 1, sm: 0 }, minHeight: 48 }}
                    >
                        {t('queue.new_counter')}
                    </Button>
                </Stack>
            </Stack>

            {open_total !== undefined && open_total > open.length && (
                <Alert severity="info" sx={{ mb: 2 }}>
                    {t('queue.showing_oldest', { n: open.length, total: open_total })}
                </Alert>
            )}

            <Stack
                spacing={1.5}
                sx={{ mb: shop.accepting_orders === false || errors?.status || permission === 'denied' ? 2.5 : 0 }}
            >
                {shop.accepting_orders === false && <Alert severity="warning">{t('queue.online_off')}</Alert>}
                {permission === 'denied' && <Alert severity="info">{t('queue.alerts_blocked')}</Alert>}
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
                {columns.map((column, c) => {
                    const orders = grouped[c];
                    return (
                        <Box
                            component="section"
                            key={column.status}
                            aria-label={t(column.title)}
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
                                    {t(column.title)}
                                </Typography>
                                <Chip
                                    size="small"
                                    label={orders.length}
                                    aria-label={t('queue.order_count', { count: orders.length })}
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
                                        {t('queue.nothing')}
                                    </Typography>
                                )}
                                {orders.map((order) => (
                                    <OrderCard
                                        key={order.id}
                                        order={order}
                                        shopName={shop.name}
                                        selected={order.id === selected}
                                        onCancel={askCancel}
                                    />
                                ))}
                            </Stack>
                        </Box>
                    );
                })}
            </Box>

            <Box component="section" sx={{ mt: 5 }}>
                <Typography variant="h6" component="h2" sx={{ mb: 1.5 }}>
                    {t('queue.finished')}
                </Typography>
                {finished.length === 0 ? (
                    <Typography variant="body2" color="text.disabled">
                        {t('queue.none_yet')}
                    </Typography>
                ) : (
                    <TableContainer component={Paper} variant="outlined">
                        <Table size="small" sx={{ minWidth: 520 }}>
                            <TableHead>
                                <TableRow>
                                    <TableCell>{t('common.code')}</TableCell>
                                    <TableCell>{t('common.customer')}</TableCell>
                                    <TableCell>{t('common.status')}</TableCell>
                                    <TableCell align="right">{t('common.total')}</TableCell>
                                    <TableCell align="right">{t('common.payment')}</TableCell>
                                </TableRow>
                            </TableHead>
                            <TableBody>
                                {finished.map((order) => (
                                    <TableRow
                                        key={order.id}
                                        hover
                                        onClick={() => router.visit(`/staff/orders/${order.id}`)}
                                        sx={{ cursor: 'pointer', '&:last-child td': { borderBottom: 0 } }}
                                    >
                                        <TableCell sx={{ fontFamily: 'monospace', fontWeight: 700 }}>
                                            {order.code}
                                            {order.source === 'counter' && (
                                                <Chip
                                                    size="small"
                                                    label={t('common.counter')}
                                                    variant="outlined"
                                                    sx={{ ml: 1, fontFamily: 'inherit' }}
                                                />
                                            )}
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
                                            {order.payment_status === 'PAID' ? t('common.paid') : t('common.unpaid')}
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
                <DialogTitle id="cancel-order-title">
                    {t('queue.cancel_title', { code: cancelling?.code ?? '' })}
                </DialogTitle>
                <DialogContent>
                    <DialogContentText>
                        {t('queue.cancel_body', { name: cancelling?.customer_name ?? '' })}
                    </DialogContentText>
                </DialogContent>
                <DialogActions sx={{ px: 3, pb: 2 }}>
                    <Button color="inherit" onClick={() => setDialogOpen(false)} autoFocus>
                        {t('queue.keep')}
                    </Button>
                    <Button variant="contained" color="error" onClick={confirmCancel}>
                        {t('queue.cancel_order')}
                    </Button>
                </DialogActions>
            </Dialog>

            <Dialog
                open={helpOpen}
                onClose={() => setHelpOpen(false)}
                aria-labelledby="shortcuts-title"
                fullWidth
                maxWidth="xs"
            >
                <DialogTitle id="shortcuts-title">{t('queue.shortcuts')}</DialogTitle>
                <DialogContent>
                    <Table size="small">
                        <TableBody>
                            {shortcuts.map(([keys, what]) => (
                                <TableRow key={keys} sx={{ '&:last-child td': { borderBottom: 0 } }}>
                                    <TableCell sx={{ whiteSpace: 'nowrap', width: '1%', pl: 0 }}>
                                        <Box
                                            component="kbd"
                                            sx={{
                                                fontFamily: 'monospace',
                                                fontWeight: 700,
                                                px: 0.75,
                                                py: 0.25,
                                                borderRadius: 0.75,
                                                border: 1,
                                                borderColor: 'divider',
                                                bgcolor: 'background.default',
                                            }}
                                        >
                                            {keys}
                                        </Box>
                                    </TableCell>
                                    <TableCell sx={{ pr: 0 }}>{t(what)}</TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </DialogContent>
                <DialogActions sx={{ px: 3, pb: 2 }}>
                    <Button onClick={() => setHelpOpen(false)} autoFocus>
                        {t('common.close')}
                    </Button>
                </DialogActions>
            </Dialog>
        </StaffLayout>
    );
}

function OrderCard({
    order,
    shopName,
    selected,
    onCancel,
}: {
    order: Order;
    shopName: string;
    selected: boolean;
    onCancel: (order: Order) => void;
}) {
    const next = nextStep[order.status];
    const documents = (order.items ?? []).filter((i) => i.kind === 'document');
    const photos = (order.items ?? []).filter((i) => i.kind === 'collage_photo');
    const services = order.service_lines ?? [];
    const paid = order.payment_status === 'PAID';

    return (
        <Card
            component="article"
            id={`order-${order.id}`}
            elevation={0}
            aria-current={selected ? 'true' : undefined}
            sx={{
                boxShadow: '0 1px 2px rgba(28, 25, 23, 0.06)',
                outline: selected ? 3 : 0,
                outlineColor: 'primary.main',
                outlineOffset: 2,
            }}
        >
            <CardContent sx={{ pb: 1 }}>
                <Stack direction="row" spacing={1} sx={{ justifyContent: 'space-between', alignItems: 'flex-start' }}>
                    <Box sx={{ minWidth: 0 }}>
                        <MuiLink
                            href={`/staff/orders/${order.id}`}
                            underline="hover"
                            onClick={(event) => {
                                event.preventDefault();
                                router.visit(`/staff/orders/${order.id}`);
                            }}
                            sx={{
                                fontFamily: 'monospace',
                                fontSize: 22,
                                fontWeight: 700,
                                letterSpacing: '0.08em',
                                color: 'primary.dark',
                                lineHeight: 1.2,
                                display: 'block',
                            }}
                        >
                            {order.code}
                        </MuiLink>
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
                        <Stack direction="row" spacing={0.5}>
                            {order.source === 'counter' && (
                                <Chip
                                    size="small"
                                    icon={<StorefrontIcon />}
                                    label={t('common.counter')}
                                    variant="outlined"
                                    sx={{ fontWeight: 600 }}
                                />
                            )}
                            {hasFiles(order) && (
                                <Chip
                                    size="small"
                                    label={paperLabels[order.paper_size]}
                                    sx={{
                                        fontWeight: 700,
                                        color: 'primary.dark',
                                        bgcolor: (theme) => alpha(theme.palette.primary.main, 0.1),
                                    }}
                                />
                            )}
                        </Stack>
                    </Stack>
                </Stack>

                <Stack spacing={1} sx={{ mt: 1.5 }}>
                    <ServiceLines lines={services} showPrices={false} />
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
                                title={t('queue.download_file')}
                                variant="body2"
                                sx={{ display: 'flex', alignItems: 'center', gap: 0.75, fontWeight: 600, minWidth: 0 }}
                            >
                                <InsertDriveFileIcon sx={{ fontSize: 18, flexShrink: 0 }} />
                                <Box
                                    component="span"
                                    sx={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                                >
                                    {item.upload?.original_name ?? t('common.file')}
                                </Box>
                                <DownloadIcon sx={{ fontSize: 18, ml: 'auto', flexShrink: 0 }} />
                            </MuiLink>
                            <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 0.25 }}>
                                {t('queue.pages_short', { n: item.page_count })} × {digits(String(item.copies))} ·{' '}
                                {colorLabels[item.color_mode]} · {sidesLabels[item.sides]}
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
                            <Typography
                                variant="body2"
                                sx={{ fontWeight: 600, display: 'flex', alignItems: 'center', gap: 0.75 }}
                            >
                                <PhotoLibraryIcon sx={{ fontSize: 18, color: 'secondary.dark' }} />
                                {t('queue.photo_sheet', {
                                    photos: t('order.photo_count', { count: photos.length }),
                                    sheets: t('order.sheet_count', { count: order.collage_sheets }),
                                })}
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
                                        {t('queue.photo_n', { n: i + 1 })}
                                    </MuiLink>
                                ))}
                            </Stack>
                        </Box>
                    )}
                    {documents.length + photos.length > 1 && (
                        <Button
                            size="small"
                            variant="text"
                            startIcon={<FolderZipIcon />}
                            href={zipUrl(order)}
                            sx={{ alignSelf: 'flex-start' }}
                        >
                            {t('queue.download_all', { n: documents.length + photos.length })}
                        </Button>
                    )}
                </Stack>

                {order.note && (
                    <Alert
                        severity="warning"
                        icon={<StickyNote2Icon fontSize="small" />}
                        sx={{ mt: 1, py: 0, '& .MuiAlert-message': { fontSize: 13 } }}
                    >
                        {t('queue.note', { note: order.note })}
                    </Alert>
                )}

                {order.student && (
                    <Box sx={{ mt: 1 }}>
                        <StudentChip order={order} />
                    </Box>
                )}
                <QueuePaymentChips order={order} />
                <Stack direction="row" sx={{ mt: 1.5, alignItems: 'center', justifyContent: 'space-between' }}>
                    <Typography variant="h6" component="p" sx={{ fontWeight: 700 }}>
                        {npr(order.total_paisa)}
                    </Typography>
                    <Chip
                        clickable
                        onClick={() => update(order, { payment_status: paid ? 'UNPAID' : 'PAID' })}
                        icon={paid ? <CheckCircleIcon /> : undefined}
                        label={paid ? t('common.paid') : t('queue.mark_paid')}
                        color={paid ? 'success' : 'error'}
                        variant={paid ? 'filled' : 'outlined'}
                        title={paid ? t('queue.paid_tip') : t('queue.mark_paid_tip')}
                        sx={{ fontWeight: 700, height: 36, px: 0.5 }}
                    />
                </Stack>

                {order.customer_phone && (
                    <Box sx={{ mt: 1 }}>
                        <ContactCustomer order={order} shopName={shopName} />
                    </Box>
                )}
            </CardContent>

            <Divider />

            <CardActions sx={{ px: 2, py: 1.5, gap: 1 }}>
                {next && (
                    <Button
                        variant="contained"
                        size="large"
                        fullWidth
                        startIcon={next.icon}
                        onClick={() => update(order, { status: next.status })}
                        sx={{ minHeight: 48 }}
                    >
                        {t(next.label)}
                    </Button>
                )}
                <Button
                    color="inherit"
                    size="large"
                    onClick={() => onCancel(order)}
                    sx={{ color: 'text.secondary', flexShrink: 0, minHeight: 48 }}
                >
                    {t('common.cancel')}
                </Button>
            </CardActions>
        </Card>
    );
}
