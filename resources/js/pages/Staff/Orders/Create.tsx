import { Head, router } from '@inertiajs/react';
import AddIcon from '@mui/icons-material/Add';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import AttachFileIcon from '@mui/icons-material/AttachFile';
import CloseIcon from '@mui/icons-material/Close';
import InsertDriveFileIcon from '@mui/icons-material/InsertDriveFile';
import RemoveIcon from '@mui/icons-material/Remove';
import SearchIcon from '@mui/icons-material/Search';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import CircularProgress from '@mui/material/CircularProgress';
import Divider from '@mui/material/Divider';
import FormControlLabel from '@mui/material/FormControlLabel';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import MenuItem from '@mui/material/MenuItem';
import Stack from '@mui/material/Stack';
import { alpha } from '@mui/material/styles';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import ToggleButton from '@mui/material/ToggleButton';
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup';
import Typography from '@mui/material/Typography';
import { useMemo, useRef, useState } from 'react';
import type { ChangeEvent, FormEvent, MouseEvent } from 'react';

import { getLocale, t, useT } from '@/i18n';
import type { TKey } from '@/i18n';
import StaffLayout from '@/layouts/StaffLayout';
import { perUnit } from '@/lib/counter';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels } from '@/lib/format';
import { discountLabel, itemCost, orderDiscount } from '@/lib/pricing';
import type { Binding, ColorMode, PaperSize, Prices, PrintSettings, Service, Shop, Sides, Upload } from '@/types';

interface Props {
    shop: Shop;
    services: Service[];
    prices: Prices;
    is_owner: boolean;
}

type StartAs = 'PENDING' | 'READY' | 'COLLECTED';

interface FileLine {
    key: string;
    name: string;
    upload?: Upload;
    error?: string;
    settings: PrintSettings;
}

const defaults: PrintSettings = { copies: 1, color_mode: 'BW', sides: 'SINGLE', binding: 'NONE' };
const accept = 'application/pdf,image/jpeg,image/png,image/webp';
const MAX_QUANTITY = 10000;

const startOptions: { value: StartAs; label: TKey; hint: TKey }[] = [
    { value: 'PENDING', label: 'counter.start.queue', hint: 'counter.start.queue_hint' },
    { value: 'READY', label: 'status.READY', hint: 'counter.start.ready_hint' },
    { value: 'COLLECTED', label: 'counter.start.done', hint: 'counter.start.done_hint' },
];

async function uploadFile(slug: string, file: File): Promise<Upload> {
    const body = new FormData();
    body.append('file', file);

    const response = await fetch(`/api/shops/${slug}/uploads`, {
        method: 'POST',
        body,
        headers: { Accept: 'application/json', 'X-Locale': getLocale() },
    });
    const json = await response.json().catch(() => ({}));

    if (!response.ok) {
        if (response.status === 413) throw new Error(t('counter.too_large'));
        if (response.status === 429) throw new Error(t('counter.too_many'));
        const message = json?.errors?.file?.[0] ?? json?.message;
        throw new Error(message || t('counter.upload_failed'));
    }

    return json as Upload;
}

export default function CounterOrderCreate({ shop, services, prices }: Props) {
    useT();
    const [quantities, setQuantities] = useState<Record<number, number>>({});
    const [filter, setFilter] = useState('');
    const [files, setFiles] = useState<FileLine[]>([]);
    const [paperSize, setPaperSize] = useState<PaperSize>('A4');
    const [name, setName] = useState('');
    const [phone, setPhone] = useState('');
    const [note, setNote] = useState('');
    const [paidNow, setPaidNow] = useState(true);
    const [student, setStudent] = useState(false);
    const [startAs, setStartAs] = useState<StartAs>('COLLECTED');
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [sending, setSending] = useState(false);
    const fileInput = useRef<HTMLInputElement>(null);

    const sizes = useMemo(() => [...new Set(prices.pages.map((p) => p.paper_size))], [prices]);
    const canUpload = shop.accepting_orders !== false;

    const shown = useMemo(() => {
        const q = filter.trim().toLowerCase();
        return q ? services.filter((s) => s.name.toLowerCase().includes(q)) : services;
    }, [services, filter]);

    const setQuantity = (id: number, quantity: number) =>
        setQuantities((all) => ({ ...all, [id]: Math.min(MAX_QUANTITY, Math.max(0, Math.trunc(quantity) || 0)) }));

    const chosen = services.filter((s) => (quantities[s.id] ?? 0) > 0);
    const readyFiles = files.filter((f) => f.upload);
    const uploading = files.some((f) => !f.upload && !f.error);

    const total =
        chosen.reduce((sum, s) => sum + s.price_paisa * quantities[s.id], 0) +
        readyFiles.reduce((sum, f) => sum + itemCost(prices, paperSize, f.upload!.page_count, f.settings), 0);
    const studentPercent = prices.discounts?.student_percent ?? 0;
    const discount = orderDiscount(
        prices,
        paperSize,
        readyFiles.map((f) => ({ pages: f.upload!.page_count, settings: f.settings })),
        student,
    );
    const toPay = total - (discount?.paisa ?? 0);

    const addFiles = async (event: ChangeEvent<HTMLInputElement>) => {
        const picked = Array.from(event.target.files ?? []);
        event.target.value = '';

        const entries = picked.map<FileLine>((file) => ({
            key: crypto.randomUUID(),
            name: file.name,
            settings: { ...defaults },
            error: file.size > 25 * 1024 * 1024 ? t('counter.too_large') : undefined,
        }));
        setFiles((list) => [...list, ...entries]);

        await Promise.all(
            picked.map(async (file, i) => {
                const key = entries[i].key;
                if (entries[i].error) return;
                try {
                    const upload = await uploadFile(shop.slug, file);
                    setFiles((list) => list.map((f) => (f.key === key ? { ...f, upload } : f)));
                } catch (error) {
                    const message = error instanceof Error ? error.message : t('counter.upload_failed');
                    setFiles((list) => list.map((f) => (f.key === key ? { ...f, error: message } : f)));
                }
            }),
        );
    };

    const updateFile = (key: string, change: Partial<PrintSettings>) =>
        setFiles((list) => list.map((f) => (f.key === key ? { ...f, settings: { ...f.settings, ...change } } : f)));

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (sending || uploading) return;

        router.post(
            '/staff/orders',
            {
                customer_name: name.trim(),
                customer_phone: phone.trim(),
                paper_size: paperSize,
                note: note.trim() === '' ? null : note.trim(),
                services: chosen.map((s) => ({ service_id: s.id, quantity: quantities[s.id] })),
                items: readyFiles.map((f) => ({
                    upload_id: f.upload!.id,
                    copies: f.settings.copies,
                    color_mode: f.settings.color_mode,
                    sides: f.settings.sides,
                    binding: f.settings.binding,
                })),
                status: startAs,
                paid_now: paidNow,
                student: studentPercent > 0 && student,
            },
            {
                onStart: () => setSending(true),
                onFinish: () => setSending(false),
                onError: (errs) => setErrors(errs as Record<string, string>),
            },
        );
    };

    const nothing = chosen.length === 0 && readyFiles.length === 0;
    const blocker = uploading ? t('counter.wait_uploads') : nothing ? t('counter.pick_something') : null;
    const errorList = Object.entries(errors);

    return (
        <StaffLayout shopName={shop.name}>
            <Head title={t('queue.new_counter')} />

            <Button
                href="/staff"
                onClick={(e: MouseEvent) => {
                    e.preventDefault();
                    router.visit('/staff');
                }}
                startIcon={<ArrowBackIcon />}
                color="inherit"
                size="small"
                sx={{ mb: 1, color: 'text.secondary' }}
            >
                {t('queue.title')}
            </Button>

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    {t('queue.new_counter')}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    {t('counter.lead')}
                </Typography>
            </Box>

            <Box
                component="form"
                onSubmit={submit}
                noValidate
                sx={{
                    display: 'grid',
                    gap: 2.5,
                    gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'minmax(0, 2fr) minmax(0, 1fr)' },
                    alignItems: 'start',
                }}
            >
                <Stack spacing={2.5} sx={{ minWidth: 0 }}>
                    <Card>
                        <CardContent>
                            <Stack
                                direction="row"
                                spacing={1}
                                sx={{ alignItems: 'center', justifyContent: 'space-between', mb: 1.5 }}
                            >
                                <Typography variant="h6" component="h2">
                                    {t('order_show.services')}
                                </Typography>
                                {services.length > 6 && (
                                    <TextField
                                        placeholder={t('counter.find_service')}
                                        value={filter}
                                        onChange={(e) => setFilter(e.target.value)}
                                        sx={{ maxWidth: 220 }}
                                        slotProps={{
                                            input: {
                                                startAdornment: (
                                                    <InputAdornment position="start">
                                                        <SearchIcon fontSize="small" />
                                                    </InputAdornment>
                                                ),
                                            },
                                            htmlInput: { 'aria-label': t('counter.find_service') },
                                        }}
                                    />
                                )}
                            </Stack>

                            {services.length === 0 && <Alert severity="info">{t('counter.no_services')}</Alert>}

                            <Stack divider={<Divider flexItem />}>
                                {shown.map((service) => {
                                    const quantity = quantities[service.id] ?? 0;
                                    return (
                                        <Stack
                                            key={service.id}
                                            direction="row"
                                            spacing={1}
                                            sx={{
                                                alignItems: 'center',
                                                py: 1,
                                                px: 1,
                                                mx: -1,
                                                borderRadius: 1,
                                                bgcolor: (theme) =>
                                                    quantity > 0 ? alpha(theme.palette.primary.main, 0.07) : undefined,
                                            }}
                                        >
                                            <Box sx={{ flex: 1, minWidth: 0 }}>
                                                <Typography variant="body2" sx={{ fontWeight: 600 }}>
                                                    {service.name}
                                                </Typography>
                                                <Typography variant="caption" color="text.secondary">
                                                    {perUnit(service.price_paisa, service.unit)}
                                                    {quantity > 0 && ` · ${npr(service.price_paisa * quantity)}`}
                                                </Typography>
                                            </Box>
                                            {quantity === 0 ? (
                                                <Button
                                                    variant="outlined"
                                                    startIcon={<AddIcon />}
                                                    onClick={() => setQuantity(service.id, 1)}
                                                    sx={{ minHeight: 44 }}
                                                    aria-label={t('counter.add_named', { name: service.name })}
                                                >
                                                    {t('common.add')}
                                                </Button>
                                            ) : (
                                                <Stack direction="row" spacing={0.5} sx={{ alignItems: 'center' }}>
                                                    <IconButton
                                                        onClick={() => setQuantity(service.id, quantity - 1)}
                                                        aria-label={t('counter.one_less', { name: service.name })}
                                                        sx={{ border: 1, borderColor: 'divider' }}
                                                    >
                                                        <RemoveIcon />
                                                    </IconButton>
                                                    <TextField
                                                        value={quantity}
                                                        onChange={(e) =>
                                                            setQuantity(service.id, Number(e.target.value) || 1)
                                                        }
                                                        onFocus={(e) => e.target.select()}
                                                        sx={{ width: 72 }}
                                                        slotProps={{
                                                            htmlInput: {
                                                                inputMode: 'numeric',
                                                                'aria-label': t('counter.how_many', {
                                                                    name: service.name,
                                                                }),
                                                                style: { textAlign: 'center' },
                                                            },
                                                        }}
                                                    />
                                                    <IconButton
                                                        onClick={() => setQuantity(service.id, quantity + 1)}
                                                        aria-label={t('counter.one_more', { name: service.name })}
                                                        sx={{ border: 1, borderColor: 'divider' }}
                                                    >
                                                        <AddIcon />
                                                    </IconButton>
                                                </Stack>
                                            )}
                                        </Stack>
                                    );
                                })}
                            </Stack>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardContent>
                            <Stack
                                direction="row"
                                spacing={1}
                                sx={{
                                    alignItems: 'center',
                                    justifyContent: 'space-between',
                                    mb: 1.5,
                                    flexWrap: 'wrap',
                                }}
                                useFlexGap
                            >
                                <Typography variant="h6" component="h2">
                                    {t('counter.files_to_print')}
                                </Typography>
                                {canUpload && (
                                    <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
                                        {files.length > 0 && (
                                            <TextField
                                                select
                                                label={t('receipt.paper')}
                                                value={paperSize}
                                                onChange={(e) => setPaperSize(e.target.value as PaperSize)}
                                                sx={{ width: 110 }}
                                            >
                                                {sizes.map((size) => (
                                                    <MenuItem key={size} value={size}>
                                                        {paperLabels[size]}
                                                    </MenuItem>
                                                ))}
                                            </TextField>
                                        )}
                                        <Button
                                            variant="outlined"
                                            startIcon={<AttachFileIcon />}
                                            onClick={() => fileInput.current?.click()}
                                            sx={{ minHeight: 40 }}
                                        >
                                            {t('counter.add_files')}
                                        </Button>
                                    </Stack>
                                )}
                                <input
                                    ref={fileInput}
                                    type="file"
                                    accept={accept}
                                    multiple
                                    hidden
                                    onChange={addFiles}
                                />
                            </Stack>

                            {!canUpload && <Alert severity="info">{t('counter.files_off')}</Alert>}
                            {canUpload && files.length === 0 && (
                                <Typography variant="body2" color="text.secondary">
                                    {t('counter.files_hint')}
                                </Typography>
                            )}

                            <Stack spacing={1.5}>
                                {files.map((file) => (
                                    <Box
                                        key={file.key}
                                        sx={{
                                            border: 1,
                                            borderColor: file.error ? 'error.light' : 'divider',
                                            borderRadius: 1.5,
                                            p: 1.5,
                                        }}
                                    >
                                        <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
                                            <InsertDriveFileIcon fontSize="small" color="action" />
                                            <Typography
                                                variant="body2"
                                                sx={{
                                                    fontWeight: 600,
                                                    flex: 1,
                                                    minWidth: 0,
                                                    overflow: 'hidden',
                                                    textOverflow: 'ellipsis',
                                                    whiteSpace: 'nowrap',
                                                }}
                                            >
                                                {file.name}
                                            </Typography>
                                            {!file.upload && !file.error && <CircularProgress size={18} />}
                                            {file.upload && (
                                                <Typography variant="body2" sx={{ fontWeight: 600 }}>
                                                    {npr(
                                                        itemCost(
                                                            prices,
                                                            paperSize,
                                                            file.upload.page_count,
                                                            file.settings,
                                                        ),
                                                    )}
                                                </Typography>
                                            )}
                                            <IconButton
                                                size="small"
                                                aria-label={t('counter.remove_named', { name: file.name })}
                                                onClick={() =>
                                                    setFiles((list) => list.filter((f) => f.key !== file.key))
                                                }
                                            >
                                                <CloseIcon fontSize="small" />
                                            </IconButton>
                                        </Stack>
                                        {file.error && (
                                            <Typography variant="caption" color="error" component="p">
                                                {file.error}
                                            </Typography>
                                        )}
                                        {file.upload && (
                                            <Box
                                                sx={{
                                                    display: 'grid',
                                                    gap: 1,
                                                    mt: 1.5,
                                                    gridTemplateColumns: {
                                                        xs: 'repeat(2, minmax(0, 1fr))',
                                                        sm: '80px repeat(3, minmax(0, 1fr))',
                                                    },
                                                }}
                                            >
                                                <TextField
                                                    label={t('counter.copies')}
                                                    value={file.settings.copies}
                                                    onChange={(e) =>
                                                        updateFile(file.key, {
                                                            copies: Math.min(
                                                                500,
                                                                Math.max(1, Math.trunc(Number(e.target.value)) || 1),
                                                            ),
                                                        })
                                                    }
                                                    onFocus={(e) => e.target.select()}
                                                    slotProps={{ htmlInput: { inputMode: 'numeric' } }}
                                                />
                                                <TextField
                                                    select
                                                    label={t('counter.colour')}
                                                    value={file.settings.color_mode}
                                                    onChange={(e) =>
                                                        updateFile(file.key, {
                                                            color_mode: e.target.value as ColorMode,
                                                        })
                                                    }
                                                >
                                                    {(['BW', 'COLOR'] as ColorMode[]).map((c) => (
                                                        <MenuItem key={c} value={c}>
                                                            {colorLabels[c]}
                                                        </MenuItem>
                                                    ))}
                                                </TextField>
                                                <TextField
                                                    select
                                                    label={t('counter.sides')}
                                                    value={file.settings.sides}
                                                    onChange={(e) =>
                                                        updateFile(file.key, { sides: e.target.value as Sides })
                                                    }
                                                >
                                                    {(['SINGLE', 'DOUBLE'] as Sides[]).map((s) => (
                                                        <MenuItem key={s} value={s}>
                                                            {sidesLabels[s]}
                                                        </MenuItem>
                                                    ))}
                                                </TextField>
                                                <TextField
                                                    select
                                                    label={t('counter.binding')}
                                                    value={file.settings.binding}
                                                    onChange={(e) =>
                                                        updateFile(file.key, { binding: e.target.value as Binding })
                                                    }
                                                >
                                                    <MenuItem value="NONE">{bindingLabels.NONE}</MenuItem>
                                                    {prices.bindings.map((b) => (
                                                        <MenuItem key={b.binding} value={b.binding}>
                                                            {bindingLabels[b.binding]}
                                                        </MenuItem>
                                                    ))}
                                                </TextField>
                                                <Typography
                                                    variant="caption"
                                                    color="text.secondary"
                                                    sx={{ gridColumn: '1 / -1' }}
                                                >
                                                    {t('order.page_count', { count: file.upload.page_count })}
                                                </Typography>
                                            </Box>
                                        )}
                                    </Box>
                                ))}
                            </Stack>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardContent>
                            <Typography variant="h6" component="h2" sx={{ mb: 1.5 }}>
                                {t('common.customer')}
                            </Typography>
                            <Stack spacing={2}>
                                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                                    <TextField
                                        label={t('common.name')}
                                        placeholder={t('counter.walk_in')}
                                        value={name}
                                        onChange={(e) => setName(e.target.value)}
                                        error={Boolean(errors.customer_name)}
                                        helperText={errors.customer_name ?? t('common.optional')}
                                        slotProps={{ htmlInput: { maxLength: 100 } }}
                                    />
                                    <TextField
                                        label={t('counter.mobile')}
                                        placeholder="98XXXXXXXX"
                                        value={phone}
                                        onChange={(e) => setPhone(e.target.value)}
                                        error={Boolean(errors.customer_phone)}
                                        helperText={errors.customer_phone ?? t('counter.mobile_hint')}
                                        slotProps={{ htmlInput: { inputMode: 'tel', maxLength: 20 } }}
                                    />
                                </Stack>
                                <TextField
                                    label={t('counter.note')}
                                    value={note}
                                    onChange={(e) => setNote(e.target.value)}
                                    error={Boolean(errors.note)}
                                    helperText={errors.note}
                                    multiline
                                    minRows={2}
                                    slotProps={{ htmlInput: { maxLength: 500 } }}
                                />
                            </Stack>
                        </CardContent>
                    </Card>
                </Stack>

                <Card sx={{ position: { md: 'sticky' }, top: { md: 88 } }}>
                    <CardContent>
                        <Typography variant="caption" color="text.secondary" component="p">
                            {t('common.total')}
                        </Typography>
                        <Typography variant="h4" component="p" sx={{ fontWeight: 700 }} aria-live="polite">
                            {npr(toPay)}
                        </Typography>
                        {discount && (
                            <Typography variant="body2" component="p" sx={{ color: 'success.dark', fontWeight: 600 }}>
                                {discountLabel(discount.kind, discount.percent)}: −{npr(discount.paisa)}
                            </Typography>
                        )}
                        <Typography variant="caption" color="text.secondary" component="p" sx={{ mb: 2 }}>
                            {t('counter.summary', {
                                services: t('counter.service_count', { count: chosen.length }),
                                files: t('counter.file_count', { count: readyFiles.length }),
                            })}
                        </Typography>

                        {studentPercent > 0 && (
                            <FormControlLabel
                                control={<Switch checked={student} onChange={(e) => setStudent(e.target.checked)} />}
                                label={t('counter.student', { percent: studentPercent })}
                                sx={{ display: 'flex' }}
                            />
                        )}
                        <FormControlLabel
                            control={<Switch checked={paidNow} onChange={(e) => setPaidNow(e.target.checked)} />}
                            label={t('counter.paid_now')}
                            sx={{ mb: 1.5 }}
                        />

                        <Typography variant="subtitle2" sx={{ mb: 1 }}>
                            {t('common.status')}
                        </Typography>
                        <ToggleButtonGroup
                            exclusive
                            fullWidth
                            color="primary"
                            value={startAs}
                            onChange={(_, value: StartAs | null) => value && setStartAs(value)}
                            aria-label={t('counter.start_as')}
                            size="small"
                        >
                            {startOptions.map((option) => (
                                <ToggleButton key={option.value} value={option.value} sx={{ minHeight: 44 }}>
                                    {t(option.label)}
                                </ToggleButton>
                            ))}
                        </ToggleButtonGroup>
                        <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 0.75 }}>
                            {t(startOptions.find((o) => o.value === startAs)!.hint)}
                        </Typography>

                        {errorList.length > 0 && (
                            <Alert severity="error" sx={{ mt: 2 }}>
                                {errorList.map(([key, message]) => (
                                    <div key={key}>{message}</div>
                                ))}
                            </Alert>
                        )}

                        <Button
                            type="submit"
                            variant="contained"
                            size="large"
                            fullWidth
                            disabled={blocker !== null || sending}
                            sx={{ mt: 2, minHeight: 52 }}
                        >
                            {sending ? t('common.saving') : t('counter.save', { amount: npr(toPay) })}
                        </Button>
                        {blocker && (
                            <Typography
                                variant="caption"
                                color="text.secondary"
                                component="p"
                                sx={{ mt: 0.75, textAlign: 'center' }}
                            >
                                {blocker}
                            </Typography>
                        )}
                    </CardContent>
                </Card>
            </Box>
        </StaffLayout>
    );
}
