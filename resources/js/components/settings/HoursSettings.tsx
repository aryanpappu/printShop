import AddIcon from '@mui/icons-material/Add';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import SaveIcon from '@mui/icons-material/Save';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import FormControlLabel from '@mui/material/FormControlLabel';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useEffect, useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import { getLocale, latinDigits, t } from '@/i18n';
import { closureText, hoursSummary, weekdayName } from '@/lib/hours';
import { xsrfToken } from '@/lib/uploads';
import type { ShopHoursStatus } from '@/types';

/** One weekday as handlers/shophours sends it (0 is Sunday). */
interface DayHours {
    weekday: number;
    open: boolean;
    opens: string;
    closes: string;
}

interface ClosureRow {
    id: number;
    starts_on: string;
    ends_on: string;
    note: string;
}

interface HoursState {
    days: DayHours[];
    closures: ClosureRow[];
    map_url: string;
    pp_set_paisa: number | null;
    status: ShopHoursStatus;
}

type Errors = Record<string, string>;

const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

class RequestError extends Error {
    constructor(
        message: string,
        readonly errors: Errors = {},
    ) {
        super(message);
    }
}

// call sends JSON to the hours endpoints and returns the shop's new state.
async function call(method: string, url: string, body?: unknown): Promise<HoursState> {
    const headers: Record<string, string> = { Accept: 'application/json', 'X-Locale': getLocale() };
    const token = xsrfToken();
    if (token) headers['X-XSRF-TOKEN'] = token;
    if (body !== undefined) headers['Content-Type'] = 'application/json';

    let response: Response;
    try {
        response = await fetch(url, {
            method,
            headers,
            credentials: 'same-origin',
            body: body === undefined ? undefined : JSON.stringify(body),
        });
    } catch {
        throw new RequestError(t('hours.unreachable'));
    }
    const json = (await response.json().catch(() => null)) as Record<string, unknown> | null;
    if (response.ok && json) return json as unknown as HoursState;

    const raw = (json?.errors ?? {}) as Record<string, string | string[]>;
    const errors: Errors = {};
    for (const [key, value] of Object.entries(raw)) errors[key] = Array.isArray(value) ? value[0] : value;
    if (response.status === 403) throw new RequestError(t('hours.owner_only'));
    if (response.status === 419) throw new RequestError(t('hours.expired'));
    throw new RequestError(
        Object.values(errors)[0] ?? (json?.message as string | undefined) ?? t('hours.went_wrong'),
        errors,
    );
}

function rupees(paisa: number | null): string {
    return paisa === null ? '' : String(paisa / 100);
}

/**
 * HoursSettings is the owner's card for the shop's weekly opening hours,
 * dated closures (Dashain, Tihar), map link and passport-size photo price.
 * Times are Nepal time. It saves straight to handlers/shophours as JSON.
 */
export default function HoursSettings() {
    const [state, setState] = useState<HoursState | null>(null);
    const [loadError, setLoadError] = useState<string | null>(null);

    useEffect(() => {
        let current = true;
        call('GET', '/staff/settings/hours')
            .then((loaded) => current && setState(loaded))
            .catch((error: unknown) => current && setLoadError(error instanceof Error ? error.message : String(error)));
        return () => {
            current = false;
        };
    }, []);

    if (loadError) {
        return (
            <Alert severity="warning" className="no-print" sx={{ mt: 3 }}>
                {t('hours.load_error', { error: loadError })}
            </Alert>
        );
    }
    if (!state) return null;

    return (
        <Stack spacing={3} className="no-print" sx={{ mt: 3 }}>
            <WeeklyHours state={state} onSaved={setState} />
            <Closures state={state} onSaved={setState} />
            <PhotoSetPrice state={state} onSaved={setState} />
        </Stack>
    );
}

function Panel({ title, subtitle, children }: { title: string; subtitle: ReactNode; children: ReactNode }) {
    return (
        <Card component="section">
            <CardContent sx={{ p: { xs: 2, sm: 3 } }}>
                <Typography variant="h6" component="h2">
                    {title}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    {subtitle}
                </Typography>
                <Box sx={{ mt: 2 }}>{children}</Box>
            </CardContent>
        </Card>
    );
}

function Feedback({ error, saved }: { error: string | null; saved: string | null }) {
    if (error) return <Alert severity="error">{error}</Alert>;
    if (saved) return <Alert severity="success">{saved}</Alert>;
    return null;
}

function WeeklyHours({ state, onSaved }: { state: HoursState; onSaved: (s: HoursState) => void }) {
    const [days, setDays] = useState(state.days);
    const [mapUrl, setMapUrl] = useState(state.map_url);
    const [errors, setErrors] = useState<Errors>({});
    const [error, setError] = useState<string | null>(null);
    const [saved, setSaved] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);
    const summary = hoursSummary(state.status, false);

    const setDay = (weekday: number, change: Partial<DayHours>) =>
        setDays((list) => list.map((d) => (d.weekday === weekday ? { ...d, ...change } : d)));

    const submit = async (event: FormEvent) => {
        event.preventDefault();
        setBusy(true);
        setError(null);
        setSaved(null);
        setErrors({});
        try {
            const next = await call('PUT', '/staff/settings/hours', { days, map_url: mapUrl.trim() });
            onSaved(next);
            setDays(next.days);
            setMapUrl(next.map_url);
            setSaved(t('hours.saved'));
        } catch (e) {
            setError(e instanceof Error ? e.message : String(e));
            if (e instanceof RequestError) setErrors(e.errors);
        } finally {
            setBusy(false);
        }
    };

    return (
        <Panel
            title={t('hours.title')}
            subtitle={
                <>
                    {t('hours.lead')}{' '}
                    {summary ? t('hours.right_now', { status: summary.title }) : t('hours.turn_on_days')}
                </>
            }
        >
            <Stack component="form" spacing={1.5} onSubmit={submit} noValidate>
                {days.map((day, index) => (
                    <Stack
                        key={day.weekday}
                        direction={{ xs: 'column', sm: 'row' }}
                        spacing={1}
                        alignItems={{ xs: 'stretch', sm: 'center' }}
                    >
                        <FormControlLabel
                            sx={{ minWidth: 160, m: 0 }}
                            control={
                                <Switch
                                    checked={day.open}
                                    onChange={(e) => setDay(day.weekday, { open: e.target.checked })}
                                />
                            }
                            label={
                                weekdays[day.weekday]
                                    ? weekdayName(weekdays[day.weekday])
                                    : t('hours.day_n', { n: day.weekday })
                            }
                        />
                        {day.open ? (
                            <Stack direction="row" spacing={1} sx={{ flex: 1 }}>
                                <TextField
                                    type="time"
                                    size="small"
                                    label={t('hours.opens')}
                                    value={day.opens}
                                    onChange={(e) => setDay(day.weekday, { opens: e.target.value })}
                                    error={Boolean(errors[`days.${index}.opens`])}
                                    helperText={errors[`days.${index}.opens`]}
                                    slotProps={{ inputLabel: { shrink: true } }}
                                    sx={{ flex: 1 }}
                                />
                                <TextField
                                    type="time"
                                    size="small"
                                    label={t('hours.closes')}
                                    value={day.closes}
                                    onChange={(e) => setDay(day.weekday, { closes: e.target.value })}
                                    error={Boolean(errors[`days.${index}.closes`])}
                                    helperText={errors[`days.${index}.closes`]}
                                    slotProps={{ inputLabel: { shrink: true } }}
                                    sx={{ flex: 1 }}
                                />
                            </Stack>
                        ) : (
                            <Typography variant="body2" color="text.secondary" sx={{ flex: 1 }}>
                                {t('hours.closed')}
                            </Typography>
                        )}
                    </Stack>
                ))}
                <TextField
                    label={t('hours.map')}
                    value={mapUrl}
                    onChange={(e) => setMapUrl(e.target.value)}
                    placeholder="https://maps.app.goo.gl/…"
                    error={Boolean(errors.map_url)}
                    helperText={errors.map_url ?? t('hours.map_hint')}
                    slotProps={{ htmlInput: { maxLength: 500, inputMode: 'url' } }}
                    sx={{ mt: 1 }}
                />
                <Feedback error={error} saved={saved} />
                <Box>
                    <Button type="submit" variant="contained" startIcon={<SaveIcon />} disabled={busy}>
                        {t('hours.save')}
                    </Button>
                </Box>
            </Stack>
        </Panel>
    );
}

function Closures({ state, onSaved }: { state: HoursState; onSaved: (s: HoursState) => void }) {
    const [startsOn, setStartsOn] = useState('');
    const [endsOn, setEndsOn] = useState('');
    const [note, setNote] = useState('');
    const [errors, setErrors] = useState<Errors>({});
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);

    const run = async (request: () => Promise<HoursState>, after?: () => void) => {
        setBusy(true);
        setError(null);
        setErrors({});
        try {
            onSaved(await request());
            after?.();
        } catch (e) {
            setError(e instanceof Error ? e.message : String(e));
            if (e instanceof RequestError) setErrors(e.errors);
        } finally {
            setBusy(false);
        }
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        void run(
            () =>
                call('POST', '/staff/settings/closures', {
                    starts_on: startsOn,
                    ends_on: endsOn || startsOn,
                    note: note.trim(),
                }),
            () => {
                setStartsOn('');
                setEndsOn('');
                setNote('');
            },
        );
    };

    return (
        <Panel title={t('hours.closures')} subtitle={t('hours.closures_hint')}>
            {state.closures.length > 0 ? (
                <Stack component="ul" spacing={1} sx={{ listStyle: 'none', p: 0, m: 0, mb: 2 }}>
                    {state.closures.map((closure) => (
                        <Stack
                            component="li"
                            key={closure.id}
                            direction="row"
                            spacing={1}
                            alignItems="center"
                            sx={{
                                px: 1.5,
                                py: 0.75,
                                borderRadius: 2,
                                bgcolor: 'grey.50',
                                border: 1,
                                borderColor: 'grey.200',
                            }}
                        >
                            <Typography variant="body2" sx={{ flex: 1 }}>
                                {closureText({ from: closure.starts_on, to: closure.ends_on, note: closure.note })}
                            </Typography>
                            <IconButton
                                size="small"
                                disabled={busy}
                                aria-label={t('hours.remove_closure', { name: closure.note || closure.starts_on })}
                                onClick={() => void run(() => call('DELETE', `/staff/settings/closures/${closure.id}`))}
                            >
                                <DeleteOutlineIcon fontSize="small" />
                            </IconButton>
                        </Stack>
                    ))}
                </Stack>
            ) : (
                <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
                    {t('hours.no_closures')}
                </Typography>
            )}
            <Stack component="form" spacing={1.5} onSubmit={submit} noValidate>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1}>
                    <TextField
                        type="date"
                        size="small"
                        label={t('hours.first_day')}
                        value={startsOn}
                        onChange={(e) => setStartsOn(e.target.value)}
                        error={Boolean(errors.starts_on)}
                        helperText={errors.starts_on}
                        slotProps={{ inputLabel: { shrink: true } }}
                        sx={{ flex: 1 }}
                    />
                    <TextField
                        type="date"
                        size="small"
                        label={t('hours.last_day')}
                        value={endsOn}
                        onChange={(e) => setEndsOn(e.target.value)}
                        error={Boolean(errors.ends_on)}
                        helperText={errors.ends_on ?? t('hours.one_day')}
                        slotProps={{ inputLabel: { shrink: true } }}
                        sx={{ flex: 1 }}
                    />
                </Stack>
                <TextField
                    size="small"
                    label={t('hours.note')}
                    placeholder={t('hours.note_hint')}
                    value={note}
                    onChange={(e) => setNote(e.target.value)}
                    error={Boolean(errors.note)}
                    helperText={errors.note}
                    slotProps={{ htmlInput: { maxLength: 100 } }}
                />
                <Feedback error={error} saved={null} />
                <Box>
                    <Button type="submit" variant="outlined" startIcon={<AddIcon />} disabled={busy || startsOn === ''}>
                        {t('hours.add_closure')}
                    </Button>
                </Box>
            </Stack>
        </Panel>
    );
}

function PhotoSetPrice({ state, onSaved }: { state: HoursState; onSaved: (s: HoursState) => void }) {
    const [offered, setOffered] = useState(state.pp_set_paisa !== null);
    const [price, setPrice] = useState(rupees(state.pp_set_paisa ?? 15000));
    const [error, setError] = useState<string | null>(null);
    const [saved, setSaved] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);

    const submit = async (event: FormEvent) => {
        event.preventDefault();
        setError(null);
        setSaved(null);
        const typed = latinDigits(price.trim());
        const value = Number(typed);
        if (offered && (!/^\d{1,5}(\.\d{1,2})?$/.test(typed) || value > 10000)) {
            setError(t('hours.pp_price_error'));
            return;
        }
        setBusy(true);
        try {
            const next = await call('PUT', '/staff/settings/pp-photos', {
                pp_set_paisa: offered ? Math.round(value * 100) : null,
            });
            onSaved(next);
            setSaved(offered ? t('hours.pp_saved') : t('hours.pp_off'));
        } catch (e) {
            setError(e instanceof Error ? e.message : String(e));
        } finally {
            setBusy(false);
        }
    };

    return (
        <Panel title={t('status_page.pp_photos')} subtitle={t('hours.pp_hint')}>
            <Stack component="form" spacing={1.5} onSubmit={submit} noValidate>
                <FormControlLabel
                    control={<Switch checked={offered} onChange={(e) => setOffered(e.target.checked)} />}
                    label={t('hours.pp_offer')}
                />
                {offered && (
                    <TextField
                        size="small"
                        label={t('hours.pp_set_price')}
                        value={price}
                        onChange={(e) => setPrice(e.target.value)}
                        helperText={t('hours.pp_16')}
                        slotProps={{
                            input: {
                                startAdornment: <InputAdornment position="start">{t('common.rs')}</InputAdornment>,
                            },
                            htmlInput: { inputMode: 'decimal', maxLength: 8 },
                        }}
                        sx={{ maxWidth: 260 }}
                    />
                )}
                <Feedback error={error} saved={saved} />
                <Box>
                    <Button type="submit" variant="contained" startIcon={<SaveIcon />} disabled={busy}>
                        {t('common.save')}
                    </Button>
                </Box>
            </Stack>
        </Panel>
    );
}
