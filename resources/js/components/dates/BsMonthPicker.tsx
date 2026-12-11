import MenuItem from '@mui/material/MenuItem';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';

import { useT } from '@/i18n';
import { shopToday } from '@/lib/dates';
import { adToBs, BS_MAX_YEAR, BS_MIN_YEAR, BS_MONTHS, bsLabel, bsMonthName, bsMonthRange } from '@/lib/nepaliDate';

/** BsDay is an AD day's Bikram Sambat date, small, beside the AD date. */
export function BsDay({ day }: { day: string }) {
    useT();
    const label = bsLabel(day);
    if (!label) return null;

    return (
        <Typography variant="caption" color="text.secondary" component="span" sx={{ display: 'block' }}>
            {label}
        </Typography>
    );
}

/**
 * BsMonthPicker chooses a whole Nepali (BS) month as an AD date range, up to
 * today, for reports.
 */
export default function BsMonthPicker({
    from,
    onPick,
}: {
    from: string;
    onPick: (range: { from: string; to: string }) => void;
}) {
    const { t, digits } = useT();
    const today = shopToday();
    const now = adToBs(today);
    const shown = adToBs(from) ?? now;
    if (!now || !shown) return null;

    const years: number[] = [];
    for (let y = Math.min(now.year, BS_MAX_YEAR); y >= Math.max(now.year - 5, BS_MIN_YEAR); y--) years.push(y);

    const pick = (year: number, month: number) => {
        const range = bsMonthRange(year, month);
        if (!range || range.from > today) return;
        onPick({ from: range.from, to: range.to > today ? today : range.to });
    };

    return (
        <Stack direction="row" spacing={1} sx={{ mt: 1.5, alignItems: 'center', flexWrap: 'wrap' }} useFlexGap>
            <Typography variant="body2" color="text.secondary">
                {t('bs.picker.month_prefix')}
            </Typography>
            <TextField
                select
                size="small"
                label={t('bs.picker.month')}
                value={shown.month}
                onChange={(e) => pick(shown.year, Number(e.target.value))}
                sx={{ minWidth: 130 }}
            >
                {BS_MONTHS.map((name, i) => (
                    <MenuItem key={name} value={i + 1} disabled={shown.year === now.year && i + 1 > now.month}>
                        {bsMonthName(i + 1)}
                    </MenuItem>
                ))}
            </TextField>
            <TextField
                select
                size="small"
                label={t('bs.picker.year')}
                value={shown.year}
                onChange={(e) => {
                    const year = Number(e.target.value);
                    pick(year, year === now.year ? Math.min(shown.month, now.month) : shown.month);
                }}
                sx={{ minWidth: 110 }}
            >
                {years.map((y) => (
                    <MenuItem key={y} value={y}>
                        {digits(String(y))}
                    </MenuItem>
                ))}
            </TextField>
        </Stack>
    );
}
