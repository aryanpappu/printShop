import FaceIcon from '@mui/icons-material/Face';
import PictureAsPdfIcon from '@mui/icons-material/PictureAsPdf';
import Box from '@mui/material/Box';
import Chip from '@mui/material/Chip';
import MuiLink from '@mui/material/Link';
import { alpha } from '@mui/material/styles';
import Typography from '@mui/material/Typography';

import { t } from '@/i18n';
import FileThumb, { officeKind } from '@/components/files/FileThumb';
import { officeTypes } from '@/lib/uploads';
import type { Order, OrderItem } from '@/types';

/** fileUrl is where staff download an item's printable file (the PDF of a Word/PowerPoint file). */
export function fileUrl(order: Pick<Order, 'id'>, item: Pick<OrderItem, 'id'>) {
    return `/staff/orders/${order.id}/files/${item.id}`;
}

/** isConverted tells a Word/PowerPoint file, which staff print as its PDF. */
export function isConverted(item: OrderItem) {
    return Boolean(item.upload && officeTypes.includes(item.upload.content_type));
}

/** PageRangeChip stands out on a file row when only some of its pages are to be printed. */
export function PageRangeChip({ item }: { item: OrderItem }) {
    if (!item.page_range) return null;
    return (
        <Chip
            size="small"
            color="warning"
            label={t('files.print_pages_only', { range: item.page_range })}
            sx={{ mt: 0.5, height: 22, fontWeight: 600, '& .MuiChip-label': { px: 1 } }}
        />
    );
}

/** OriginalFileLink offers the Word/PowerPoint file the customer sent, beside its PDF. */
export function OriginalFileLink({ order, item }: { order: Pick<Order, 'id'>; item: OrderItem }) {
    if (!isConverted(item)) return null;
    const ext = item.upload?.original_name.split('.').pop()?.toLowerCase() ?? 'original';
    return (
        <Typography variant="caption" component="p" color="text.secondary" sx={{ mt: 0.25 }}>
            {t('files.converted')} ·{' '}
            <MuiLink href={`${fileUrl(order, item)}?original=1`} sx={{ fontWeight: 600 }}>
                {t('files.download_original', { ext })}
            </MuiLink>
        </Typography>
    );
}

/** PPSheetBlock lists an order's passport-size photo sheets with their print-ready PDF. */
export function PPSheetBlock({ order }: { order: Order }) {
    const sheets = (order.items ?? []).filter((i) => i.kind === 'pp_photo');
    if (sheets.length === 0) return null;

    return (
        <>
            {sheets.map((item) => {
                const perSheet = item.photos_per_sheet ?? 8;
                return (
                    <Box
                        key={item.id}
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
                            <FaceIcon sx={{ fontSize: 18, color: 'secondary.dark' }} />
                            {t('files.pp_sheet', {
                                per: perSheet,
                                sheets: t('order.sheet_count', { count: item.copies }),
                            })}
                        </Typography>
                        <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 0.25 }}>
                            {t('files.pp_hint')}
                        </Typography>
                        <Box sx={{ display: 'flex', flexWrap: 'wrap', columnGap: 1.5, mt: 0.5 }}>
                            <MuiLink
                                href={`/staff/orders/${order.id}/pp-sheets/${item.id}`}
                                variant="caption"
                                sx={{ fontWeight: 600, display: 'inline-flex', alignItems: 'center', gap: 0.5 }}
                            >
                                <PictureAsPdfIcon sx={{ fontSize: 16 }} />
                                {t('files.print_ready')}
                            </MuiLink>
                            <MuiLink href={fileUrl(order, item)} variant="caption" sx={{ fontWeight: 600 }}>
                                {t('files.the_photo')}
                            </MuiLink>
                        </Box>
                    </Box>
                );
            })}
        </>
    );
}

/** StaffFileThumb shows the first page of an order's file (or the photo itself) for staff. */
export function StaffFileThumb({
    order,
    item,
    size = 40,
}: {
    order: Pick<Order, 'id'>;
    item: OrderItem;
    size?: number;
}) {
    const upload = item.upload;
    if (!upload) return null;
    const url = fileUrl(order, item);
    if (upload.content_type.startsWith('image/')) return <FileThumb image={url} size={size} />;
    return (
        <FileThumb
            kind={isConverted(item) ? officeKind(upload.content_type) : 'pdf'}
            pdf={{ key: `staff-${item.id}`, url }}
            size={size}
        />
    );
}
