import { useForm } from '@inertiajs/react';
import AddIcon from '@mui/icons-material/Add';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import SaveIcon from '@mui/icons-material/Save';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import type { FormEvent } from 'react';

import { digits, latinDigits, t } from '@/i18n';
import type { Discounts } from '@/types';

/** Mirrors support/pricing's limits; the server checks them again. */
const MAX_PERCENT = 90;
const MIN_PAGES = 2;
const MAX_PAGES = 1_000_000;
const MAX_TIERS = 5;

interface TierRow {
    min_pages: string;
    percent: string;
}

function wholeNumber(text: string): number | null {
    const latin = latinDigits(text);
    return /^\s*\d{1,7}\s*$/.test(latin) ? Number(latin) : null;
}

/**
 * The owner's discounts: bulk tiers by the pages an order prints, and a
 * student rate the customer asks for and proves with an ID at the counter.
 * Both come off the printing only, and never add up.
 */
export default function DiscountSettings({ discounts }: { discounts?: Discounts }) {
    const form = useForm({
        student_percent: String(discounts?.student_percent ?? 0),
        tiers: (discounts?.tiers ?? []).map<TierRow>((tier) => ({
            min_pages: String(tier.min_pages),
            percent: String(tier.percent),
        })),
    });

    const problems: string[] = [];
    const student = wholeNumber(form.data.student_percent);
    if (student === null || student > MAX_PERCENT) {
        problems.push(t('discount.student_range', { max: MAX_PERCENT }));
    }
    const seen = new Set<number>();
    form.data.tiers.forEach((tier, i) => {
        const pages = wholeNumber(tier.min_pages);
        const percent = wholeNumber(tier.percent);
        if (pages === null || pages < MIN_PAGES || pages > MAX_PAGES) {
            problems.push(
                t('discount.tier_pages', { n: i + 1, min: MIN_PAGES, max: digits(MAX_PAGES.toLocaleString()) }),
            );
        } else if (seen.has(pages)) {
            problems.push(t('discount.tier_dup', { n: i + 1, pages }));
        } else {
            seen.add(pages);
        }
        if (percent === null || percent < 1 || percent > MAX_PERCENT) {
            problems.push(t('discount.tier_percent', { n: i + 1, max: MAX_PERCENT }));
        }
    });

    const setTier = (index: number, change: Partial<TierRow>) =>
        form.setData(
            'tiers',
            form.data.tiers.map((tier, i) => (i === index ? { ...tier, ...change } : tier)),
        );

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (problems.length > 0) return;
        form.transform((data) => ({
            student_percent: Number(latinDigits(data.student_percent)),
            tiers: data.tiers.map((tier) => ({
                min_pages: Number(latinDigits(tier.min_pages)),
                percent: Number(latinDigits(tier.percent)),
            })),
        }));
        form.put('/staff/settings/discounts', { preserveScroll: true });
    };

    const serverErrors = Object.values(form.errors as Record<string, string>);

    return (
        <Card component="section" className="no-print" sx={{ mt: 3 }}>
            <CardContent sx={{ p: { xs: 2, sm: 3 } }}>
                <Box component="form" onSubmit={submit} noValidate>
                    <Typography variant="h6" component="h2">
                        {t('discount.title')}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                        {t('discount.lead')}
                    </Typography>

                    <Stack spacing={3} sx={{ mt: 2 }}>
                        <Box>
                            <Typography variant="subtitle2">{t('discount.student_rate')}</Typography>
                            <Typography variant="caption" color="text.secondary" component="p" sx={{ mb: 1 }}>
                                {t('discount.student_hint')}
                            </Typography>
                            <TextField
                                label={t('discount.student_label')}
                                value={form.data.student_percent}
                                onChange={(e) => form.setData('student_percent', e.target.value)}
                                error={Boolean(form.errors.student_percent)}
                                helperText={form.errors.student_percent}
                                sx={{ maxWidth: 200 }}
                                slotProps={{
                                    input: { endAdornment: <InputAdornment position="end">%</InputAdornment> },
                                    htmlInput: { inputMode: 'numeric' },
                                }}
                            />
                        </Box>

                        <Box>
                            <Typography variant="subtitle2">{t('discount.bulk_tiers')}</Typography>
                            <Typography variant="caption" color="text.secondary" component="p" sx={{ mb: 1 }}>
                                {t('discount.bulk_hint')}
                            </Typography>
                            <Stack spacing={1.5}>
                                {form.data.tiers.map((tier, i) => (
                                    <Stack key={i} direction="row" spacing={1.5} alignItems="center">
                                        <TextField
                                            label={t('discount.from_pages')}
                                            value={tier.min_pages}
                                            onChange={(e) => setTier(i, { min_pages: e.target.value })}
                                            sx={{ flex: 1, maxWidth: 200 }}
                                            slotProps={{ htmlInput: { inputMode: 'numeric' } }}
                                        />
                                        <TextField
                                            label={t('discount.label')}
                                            value={tier.percent}
                                            onChange={(e) => setTier(i, { percent: e.target.value })}
                                            sx={{ flex: 1, maxWidth: 160 }}
                                            slotProps={{
                                                input: {
                                                    endAdornment: <InputAdornment position="end">%</InputAdornment>,
                                                },
                                                htmlInput: { inputMode: 'numeric' },
                                            }}
                                        />
                                        <IconButton
                                            aria-label={t('discount.remove_tier', { n: i + 1 })}
                                            onClick={() =>
                                                form.setData(
                                                    'tiers',
                                                    form.data.tiers.filter((_, j) => j !== i),
                                                )
                                            }
                                        >
                                            <DeleteOutlineIcon />
                                        </IconButton>
                                    </Stack>
                                ))}
                                {form.data.tiers.length < MAX_TIERS && (
                                    <Box>
                                        <Button
                                            startIcon={<AddIcon />}
                                            onClick={() =>
                                                form.setData('tiers', [
                                                    ...form.data.tiers,
                                                    { min_pages: '', percent: '' },
                                                ])
                                            }
                                        >
                                            {t('discount.add_tier')}
                                        </Button>
                                    </Box>
                                )}
                            </Stack>
                        </Box>

                        {(problems.length > 0 || serverErrors.length > 0) && (
                            <Alert severity={problems.length > 0 ? 'warning' : 'error'}>
                                <Box component="ul" sx={{ m: 0, pl: 2.5 }}>
                                    {[...new Set([...problems, ...serverErrors])].map((message) => (
                                        <li key={message}>{message}</li>
                                    ))}
                                </Box>
                            </Alert>
                        )}

                        <Box>
                            <Button
                                type="submit"
                                variant="contained"
                                startIcon={<SaveIcon />}
                                disabled={form.processing || problems.length > 0}
                            >
                                {form.processing ? t('common.saving') : t('discount.save')}
                            </Button>
                        </Box>
                    </Stack>
                </Box>
            </CardContent>
        </Card>
    );
}
