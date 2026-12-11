import { Head, Link, usePoll } from '@inertiajs/react';
import type { InertiaLinkProps } from '@inertiajs/react';
import BookmarkBorderIcon from '@mui/icons-material/BookmarkBorder';
import CallOutlinedIcon from '@mui/icons-material/CallOutlined';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import DescriptionOutlinedIcon from '@mui/icons-material/DescriptionOutlined';
import IosShareIcon from '@mui/icons-material/IosShare';
import FaceOutlinedIcon from '@mui/icons-material/FaceOutlined';
import PhotoLibraryOutlinedIcon from '@mui/icons-material/PhotoLibraryOutlined';
import PlaceOutlinedIcon from '@mui/icons-material/PlaceOutlined';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Divider from '@mui/material/Divider';
import MuiLink from '@mui/material/Link';
import Stack from '@mui/material/Stack';
import Step from '@mui/material/Step';
import StepLabel from '@mui/material/StepLabel';
import Stepper from '@mui/material/Stepper';
import Typography from '@mui/material/Typography';
import { useEffect, useState } from 'react';
import type { AnchorHTMLAttributes, ReactNode, Ref } from 'react';

import StatusPill from '@/components/StatusPill';
import { t, useT } from '@/i18n';
import type { TKey } from '@/i18n';
import PublicLayout from '@/layouts/PublicLayout';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels, telHref } from '@/lib/format';
import type { Order, OrderStatus, Shop } from '@/types';
import OrderDiscount from '@/components/OrderDiscount';
import ServiceLines from '@/components/ServiceLines';
import ShopHoursCard from '@/components/orders/ShopHoursCard';
import type { ShopHours } from '@/types';
import CustomerPayment, { paidLabel } from '@/components/payments/CustomerPayment';
import type { CustomerPayment as CustomerPaymentProps } from '@/types/payments';

const steps: OrderStatus[] = ['PENDING', 'PRINTING', 'READY', 'COLLECTED'];
const stepLabels: Partial<Record<OrderStatus, TKey>> = {
    PENDING: 'status_page.step.PENDING',
    PRINTING: 'status_page.step.PRINTING',
    READY: 'status_page.step.READY',
    COLLECTED: 'status_page.step.COLLECTED',
};
const messages: Record<OrderStatus, TKey> = {
    PENDING: 'status_page.message.PENDING',
    PRINTING: 'status_page.message.PRINTING',
    READY: 'status_page.message.READY',
    COLLECTED: 'status_page.message.COLLECTED',
    CANCELLED: 'status_page.message.CANCELLED',
};

interface Props {
    order: Order;
    // How many of the shop's orders placed earlier are still waiting or
    // printing; null once this order is ready or finished.
    queue_ahead?: number | null;
    /** The shop's opening hours, closures and map link. */
    shop_hours?: ShopHours | null;
    /** How the customer can pay (components/payments/CustomerPayment). */
    payment?: CustomerPaymentProps | null;
}

export default function Show({
    order,
    queue_ahead: ahead = null,
    shop_hours: shopHours = null,
    payment = null,
}: Props) {
    const { digits } = useT();
    const open = order.status !== 'COLLECTED' && order.status !== 'CANCELLED';
    const { stop } = usePoll(5000, { only: ['order', 'queue_ahead', 'payment'] }, { autoStart: open });

    // The poll keeps running after the page loads, so stop it once the order
    // is collected or cancelled: nothing will change after that.
    useEffect(() => {
        if (!open) stop();
    }, [open, stop]);

    const documents = (order.items ?? []).filter((i) => i.kind === 'document');
    const photos = (order.items ?? []).filter((i) => i.kind === 'collage_photo');
    const current = steps.indexOf(order.status);
    // Every step up to the current one is done; once collected, the whole run is complete.
    const activeStep = order.status === 'COLLECTED' ? steps.length : current;

    return (
        <PublicLayout title={order.shop?.name}>
            <Head title={t('status_page.title', { code: order.code })} />
            <Card
                component="section"
                sx={{
                    borderRadius: 6,
                    textAlign: 'center',
                    borderTop: 4,
                    borderTopColor: order.status === 'READY' ? 'success.main' : 'primary.main',
                }}
            >
                <CardContent sx={{ px: { xs: 2, sm: 4 }, pt: 3, pb: '24px !important' }}>
                    <Typography variant="body2" color="text.secondary">
                        {t('status_page.code')}
                    </Typography>
                    <Typography
                        data-testid="order-code"
                        sx={{
                            mt: 0.5,
                            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
                            fontSize: { xs: 44, sm: 52 },
                            fontWeight: 700,
                            letterSpacing: '0.12em',
                            lineHeight: 1.1,
                            color: 'primary.dark',
                            wordBreak: 'break-all',
                        }}
                    >
                        {order.code}
                    </Typography>
                    <Box sx={{ mt: 1.5 }}>
                        <StatusPill status={order.status} />
                    </Box>
                    <Typography sx={{ mt: 1.5, color: 'text.primary' }}>{t(messages[order.status])}</Typography>
                    {ahead !== null && (
                        <Typography variant="body2" sx={{ mt: 1, fontWeight: 600, color: 'primary.dark' }}>
                            {queueText(ahead, order.status)}
                        </Typography>
                    )}
                    {order.status !== 'CANCELLED' && (
                        <Stepper
                            activeStep={activeStep}
                            alternativeLabel
                            sx={{
                                mt: 3,
                                mx: { xs: -1, sm: 0 },
                                '& .MuiStepLabel-label': { fontSize: 12, mt: '6px !important' },
                            }}
                        >
                            {steps.map((step) => (
                                <Step key={step}>
                                    <StepLabel>{t(stepLabels[step]!)}</StepLabel>
                                </Step>
                            ))}
                        </Stepper>
                    )}
                </CardContent>
            </Card>

            <Card component="section" sx={{ mt: 3, borderRadius: 4 }}>
                <CardContent sx={{ p: { xs: 2, sm: 3 }, pb: '16px !important' }}>
                    <Typography component="h2" variant="h6" sx={{ fontSize: 17 }}>
                        {t('status_page.what_you_sent')}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                        {t('status_page.paper', { paper: paperLabels[order.paper_size] })}
                    </Typography>
                    <Stack
                        component="ul"
                        divider={<Divider component="li" />}
                        sx={{ listStyle: 'none', p: 0, mt: 1.5 }}
                    >
                        {documents.map((item) => (
                            <ItemRow
                                key={item.id}
                                icon={<DescriptionOutlinedIcon fontSize="small" />}
                                title={item.upload?.original_name}
                                detail={
                                    <>
                                        {t('order.page_count', { count: item.page_count })}
                                        {item.page_range ? ` (${item.page_range})` : ''} × {digits(String(item.copies))}{' '}
                                        · {colorLabels[item.color_mode]} · {sidesLabels[item.sides]}
                                        {item.binding !== 'NONE' && ` · ${bindingLabels[item.binding]}`}
                                    </>
                                }
                                amount={npr(item.subtotal_paisa)}
                            />
                        ))}
                        {photos.length > 0 && (
                            <ItemRow
                                icon={<PhotoLibraryOutlinedIcon fontSize="small" />}
                                title={t('status_page.photo_sheet')}
                                detail={t('status_page.photos_on_sheets', {
                                    photos: t('order.photo_count', { count: photos.length }),
                                    sheets: t('status_page.colour_sheet_count', { count: order.collage_sheets }),
                                })}
                                amount={npr(order.collage_paisa)}
                            />
                        )}
                        {(order.items ?? [])
                            .filter((i) => i.kind === 'pp_photo')
                            .map((item) => (
                                <ItemRow
                                    key={item.id}
                                    icon={<FaceOutlinedIcon fontSize="small" />}
                                    title={t('status_page.pp_photos')}
                                    detail={t('status_page.pp_detail', {
                                        photos: (item.photos_per_sheet ?? 8) * item.copies,
                                        per: item.photos_per_sheet ?? 8,
                                        sheets: t('order.sheet_count', { count: item.copies }),
                                    })}
                                    amount={npr(item.subtotal_paisa)}
                                />
                            ))}
                    </Stack>
                    {(order.service_lines ?? []).length > 0 && (
                        <Box sx={{ mt: 1.5 }}>
                            <ServiceLines lines={order.service_lines ?? []} />
                        </Box>
                    )}
                    <OrderDiscount order={order} />
                    {order.student && (
                        <Typography variant="caption" component="p" color="text.secondary">
                            {t('status_page.student_id')}
                        </Typography>
                    )}
                    <Divider sx={{ mt: 1 }} />
                    <Stack direction="row" justifyContent="space-between" alignItems="center" sx={{ pt: 1.5 }}>
                        <Typography fontWeight={600}>{t('common.total')}</Typography>
                        <Typography variant="h6" sx={{ fontWeight: 700, color: 'primary.dark' }}>
                            {npr(order.total_paisa)}
                        </Typography>
                    </Stack>
                    <Typography
                        variant="caption"
                        component="p"
                        align="right"
                        sx={{ color: order.payment_status === 'PAID' ? 'success.main' : 'text.secondary' }}
                    >
                        {order.payment_status === 'PAID'
                            ? paidLabel(order.payment_method)
                            : t('status_page.pay_at_counter')}
                    </Typography>
                </CardContent>
            </Card>

            <CustomerPayment order={order} payment={payment} />

            {open && <SaveLink code={order.code} texted={Boolean(order.customer_phone)} />}

            {order.shop && <ShopContact shop={order.shop} />}

            <Box sx={{ mt: 3 }}>
                <ShopHoursCard hours={shopHours} />
            </Box>

            <Stack spacing={1.5} alignItems="center" sx={{ mt: 3 }}>
                {order.shop && (
                    <Button component={RouterLink} href={`/s/${order.shop.slug}`} variant="outlined">
                        {t('status_page.send_more')}
                    </Button>
                )}
            </Stack>
        </PublicLayout>
    );
}

function queueText(ahead: number, status: OrderStatus): string {
    if (status === 'PRINTING') return t('status_page.queue.printing');
    if (ahead === 0) return t('status_page.queue.next');
    return t('status_page.queue.ahead', { count: ahead });
}

// SaveLink reminds customers that this page is the only way back to their
// order, and makes it easy to keep the link.
function SaveLink({ code, texted }: { code: string; texted: boolean }) {
    const [copied, setCopied] = useState(false);
    const canShare = typeof navigator !== 'undefined' && typeof navigator.share === 'function';
    const canCopy = typeof navigator !== 'undefined' && Boolean(navigator.clipboard);

    const copy = async () => {
        try {
            await navigator.clipboard.writeText(window.location.href);
            setCopied(true);
            window.setTimeout(() => setCopied(false), 2500);
        } catch {
            setCopied(false);
        }
    };

    const share = async () => {
        try {
            await navigator.share({ title: t('status_page.share_title', { code }), url: window.location.href });
        } catch {
            // The customer closed the share sheet; nothing to do.
        }
    };

    return (
        <Card component="section" sx={{ mt: 3, borderRadius: 4, bgcolor: 'rgba(23, 89, 93, 0.04)' }}>
            <CardContent sx={{ p: { xs: 2, sm: 3 }, pb: '16px !important' }}>
                <Stack direction="row" spacing={1.25} alignItems="flex-start">
                    <BookmarkBorderIcon color="primary" sx={{ mt: 0.25 }} />
                    <Box sx={{ flex: 1, minWidth: 0 }}>
                        <Typography fontWeight={600}>{t('status_page.save_link')}</Typography>
                        <Typography variant="body2" color="text.secondary">
                            {t(texted ? 'status_page.save_link_texted' : 'status_page.save_link_hint')}
                        </Typography>
                    </Box>
                </Stack>
                {(canCopy || canShare) && (
                    <Stack direction="row" spacing={1} sx={{ mt: 1.5, flexWrap: 'wrap', rowGap: 1 }}>
                        {canCopy && (
                            <Button variant="outlined" size="small" startIcon={<ContentCopyIcon />} onClick={copy}>
                                {copied ? t('status_page.link_copied') : t('status_page.copy_link')}
                            </Button>
                        )}
                        {canShare && (
                            <Button variant="outlined" size="small" startIcon={<IosShareIcon />} onClick={share}>
                                {t('status_page.share')}
                            </Button>
                        )}
                    </Stack>
                )}
            </CardContent>
        </Card>
    );
}

function ShopContact({ shop }: { shop: Shop }) {
    if (!shop.phone && !shop.address) return null;

    return (
        <Card component="section" sx={{ mt: 3, borderRadius: 4 }}>
            <CardContent sx={{ p: { xs: 2, sm: 3 }, pb: '16px !important' }}>
                <Typography component="h2" variant="h6" sx={{ fontSize: 17 }}>
                    {shop.name}
                </Typography>
                <Stack spacing={1} sx={{ mt: 1 }}>
                    {shop.address && (
                        <Stack direction="row" spacing={1} alignItems="flex-start">
                            <PlaceOutlinedIcon fontSize="small" sx={{ color: 'text.secondary', mt: 0.25 }} />
                            <Typography variant="body2">{shop.address}</Typography>
                        </Stack>
                    )}
                    {shop.phone && (
                        <Stack direction="row" spacing={1} alignItems="center">
                            <CallOutlinedIcon fontSize="small" sx={{ color: 'text.secondary' }} />
                            <MuiLink href={telHref(shop.phone)} variant="body2" fontWeight={600}>
                                {t('status_page.call', { phone: shop.phone })}
                            </MuiLink>
                        </Stack>
                    )}
                </Stack>
            </CardContent>
        </Card>
    );
}

function ItemRow({
    icon,
    title,
    detail,
    amount,
}: {
    icon: ReactNode;
    title: ReactNode;
    detail: ReactNode;
    amount: string;
}) {
    return (
        <Stack component="li" direction="row" spacing={1.5} alignItems="flex-start" sx={{ py: 1.25 }}>
            <Box sx={{ color: 'text.secondary', pt: 0.25, display: 'flex' }}>{icon}</Box>
            <Box sx={{ flex: 1, minWidth: 0 }}>
                <Typography variant="body2" fontWeight={600} noWrap>
                    {title}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    {detail}
                </Typography>
            </Box>
            <Typography variant="body2" fontWeight={600} sx={{ whiteSpace: 'nowrap' }}>
                {amount}
            </Typography>
        </Stack>
    );
}

// Lets MUI components render an Inertia <Link> (client-side visit) through their `component` prop.
function RouterLink(props: AnchorHTMLAttributes<HTMLAnchorElement> & { href: string; ref?: Ref<HTMLAnchorElement> }) {
    return <Link {...(props as InertiaLinkProps)} />;
}
