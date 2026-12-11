import AccessTimeIcon from '@mui/icons-material/AccessTime';
import Box from '@mui/material/Box';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import { useT } from '@/i18n';
import { hoursSummary } from '@/lib/hours';
import type { ShopHours } from '@/types';

/** ShopHoursNotice says on the order page whether the shop is open now. */
export default function ShopHoursNotice({ hours, ordering }: { hours?: ShopHours | null; ordering: boolean }) {
    useT();
    const summary = hoursSummary(hours?.status, ordering);
    if (!summary) return null;

    return (
        <Stack
            direction="row"
            spacing={1}
            alignItems="flex-start"
            role="status"
            sx={{
                mt: 1.5,
                px: 1.5,
                py: 1,
                borderRadius: 3,
                bgcolor: summary.open ? 'rgba(22, 163, 74, 0.08)' : 'rgba(217, 119, 6, 0.1)',
                color: summary.open ? '#166534' : '#92400e',
            }}
        >
            <AccessTimeIcon fontSize="small" sx={{ mt: '2px' }} />
            <Box>
                <Typography variant="body2" fontWeight={600}>
                    {summary.title}
                </Typography>
                {summary.detail && (
                    <Typography variant="caption" component="p">
                        {summary.detail}
                    </Typography>
                )}
            </Box>
        </Stack>
    );
}
