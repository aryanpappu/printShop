import DesignServicesIcon from '@mui/icons-material/DesignServices';
import Box from '@mui/material/Box';
import Stack from '@mui/material/Stack';
import { alpha } from '@mui/material/styles';
import Typography from '@mui/material/Typography';

import { perUnit, quantityLabel } from '@/lib/counter';
import { npr } from '@/lib/format';
import type { OrderServiceLine } from '@/types';

/** An order's non-print services, such as lamination, as staff read them. */
export default function ServiceLines({
    lines,
    showPrices = true,
}: {
    lines: OrderServiceLine[];
    showPrices?: boolean;
}) {
    if (lines.length === 0) return null;

    return (
        <Stack spacing={1}>
            {lines.map((line) => (
                <Box
                    key={line.id}
                    sx={{
                        bgcolor: (theme) => alpha(theme.palette.primary.main, 0.07),
                        borderRadius: 1,
                        px: 1.5,
                        py: 1,
                    }}
                >
                    <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
                        <DesignServicesIcon sx={{ fontSize: 18, color: 'primary.main', flexShrink: 0 }} />
                        <Typography variant="body2" sx={{ fontWeight: 600, flex: 1, minWidth: 0 }}>
                            {line.name}
                        </Typography>
                        {showPrices && (
                            <Typography variant="body2" sx={{ fontWeight: 600, flexShrink: 0 }}>
                                {npr(line.subtotal_paisa)}
                            </Typography>
                        )}
                    </Stack>
                    <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 0.25 }}>
                        {quantityLabel(line.quantity, line.unit)}
                        {showPrices && ` × ${perUnit(line.unit_paisa, line.unit)}`}
                    </Typography>
                </Box>
            ))}
        </Stack>
    );
}
