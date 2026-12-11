import AccessTimeIcon from '@mui/icons-material/AccessTime';
import MapOutlinedIcon from '@mui/icons-material/MapOutlined';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import { useT } from '@/i18n';
import type { TKey } from '@/i18n';
import { clock12, closureText, hoursSummary } from '@/lib/hours';
import type { ShopHours } from '@/types';

const weekdayLabels: Record<string, TKey> = {
    Sunday: 'weekday.short.sunday',
    Monday: 'weekday.short.monday',
    Tuesday: 'weekday.short.tuesday',
    Wednesday: 'weekday.short.wednesday',
    Thursday: 'weekday.short.thursday',
    Friday: 'weekday.short.friday',
    Saturday: 'weekday.short.saturday',
};

/** ShopHoursCard shows the shop's weekly hours, closures and map link on an order's status page. */
export default function ShopHoursCard({ hours }: { hours?: ShopHours | null }) {
    const { t } = useT();
    if (!hours) return null;
    const summary = hoursSummary(hours.status, false);
    const hasWeek = hours.status.configured && hours.week.length > 0;
    if (!hasWeek && !hours.map_url) return null;

    return (
        <Card sx={{ p: 2, borderRadius: 4 }}>
            <Stack direction="row" spacing={1} alignItems="center" sx={{ mb: hasWeek ? 1.5 : 0 }}>
                <AccessTimeIcon fontSize="small" color="primary" />
                <Typography variant="subtitle2" component="h2" sx={{ flex: 1 }}>
                    {summary ? summary.title : t('hours.find_shop')}
                </Typography>
            </Stack>
            {hasWeek && (
                <Box
                    component="dl"
                    sx={{ display: 'grid', gridTemplateColumns: 'auto 1fr', columnGap: 2, rowGap: 0.5, m: 0 }}
                >
                    {hours.week.map((day) => (
                        <Box key={day.weekday} sx={{ display: 'contents' }}>
                            <Typography component="dt" variant="body2" color="text.secondary">
                                {weekdayLabels[day.weekday] ? t(weekdayLabels[day.weekday]) : day.weekday}
                            </Typography>
                            <Typography component="dd" variant="body2" sx={{ m: 0 }}>
                                {day.closed || !day.opens || !day.closes
                                    ? t('hours.closed_day')
                                    : `${clock12(day.opens)} – ${clock12(day.closes)}`}
                            </Typography>
                        </Box>
                    ))}
                </Box>
            )}
            {hours.closures.length > 0 && (
                <Box sx={{ mt: 1.5 }}>
                    <Typography variant="caption" color="text.secondary" component="p">
                        {t('hours.closed_on')}
                    </Typography>
                    {hours.closures.map((closure) => (
                        <Typography key={`${closure.from}-${closure.to}`} variant="body2">
                            {closureText(closure)}
                        </Typography>
                    ))}
                </Box>
            )}
            {hours.map_url && (
                <Button
                    href={hours.map_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    startIcon={<MapOutlinedIcon />}
                    variant="outlined"
                    size="small"
                    sx={{ mt: 1.5, borderRadius: 3 }}
                >
                    {t('hours.open_maps')}
                </Button>
            )}
        </Card>
    );
}
