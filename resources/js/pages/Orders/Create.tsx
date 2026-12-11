import { Head, router } from '@inertiajs/react';
import AddPhotoAlternateOutlinedIcon from '@mui/icons-material/AddPhotoAlternateOutlined';
import CloseIcon from '@mui/icons-material/Close';
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline';
import PictureAsPdfOutlinedIcon from '@mui/icons-material/PictureAsPdfOutlined';
import SendIcon from '@mui/icons-material/Send';
import UploadFileOutlinedIcon from '@mui/icons-material/UploadFileOutlined';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Container from '@mui/material/Container';
import Divider from '@mui/material/Divider';
import IconButton from '@mui/material/IconButton';
import LinearProgress from '@mui/material/LinearProgress';
import Paper from '@mui/material/Paper';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useMemo, useRef, useState } from 'react';
import type { ChangeEvent, FormEvent, ReactNode } from 'react';

import Choice from '@/components/Choice';
import PublicLayout from '@/layouts/PublicLayout';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels } from '@/lib/format';
import { collageCost, collageSheets, itemCost, pagePrice } from '@/lib/pricing';
import type { Binding, ColorMode, OrderMode, PaperSize, Prices, PrintSettings, Shop, Sides, Upload } from '@/types';

interface Props {
    shop: Shop;
    prices: Prices;
    photos_per_collage_sheet: number;
}

interface FileEntry {
    key: string;
    name: string;
    preview?: string;
    upload?: Upload;
    error?: string;
    settings: PrintSettings;
}

const defaults: PrintSettings = { copies: 1, color_mode: 'BW', sides: 'SINGLE', binding: 'NONE' };
const accept = 'application/pdf,image/jpeg,image/png,image/webp';

async function uploadFile(slug: string, file: File): Promise<Upload> {
    const body = new FormData();
    body.append('file', file);

    const response = await fetch(`/api/shops/${slug}/uploads`, {
        method: 'POST',
        body,
        headers: { Accept: 'application/json' },
    });
    const json = await response.json().catch(() => ({}));

    if (!response.ok) {
        const message = json?.errors?.file?.[0] ?? json?.errors?.shop?.[0] ?? json?.message;
        throw new Error(message || 'Upload failed. Please try again.');
    }

    return json as Upload;
}

export default function Create({ shop, prices, photos_per_collage_sheet: perSheet }: Props) {
    const open = shop.accepting_orders !== false;
    const [paperSize, setPaperSize] = useState<PaperSize>('A4');
    const [mode, setMode] = useState<OrderMode>('UNIFORM');
    const [uniform, setUniform] = useState<PrintSettings>(defaults);
    const [files, setFiles] = useState<FileEntry[]>([]);
    const [photos, setPhotos] = useState<FileEntry[]>([]);
    const [name, setName] = useState('');
    const [phone, setPhone] = useState('');
    const [note, setNote] = useState('');
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [sending, setSending] = useState(false);
    const fileInput = useRef<HTMLInputElement>(null);
    const photoInput = useRef<HTMLInputElement>(null);

    const add = async (
        event: ChangeEvent<HTMLInputElement>,
        setList: React.Dispatch<React.SetStateAction<FileEntry[]>>,
    ) => {
        const picked = Array.from(event.target.files ?? []);
        event.target.value = '';

        const entries = picked.map<FileEntry>((file) => ({
            key: crypto.randomUUID(),
            name: file.name,
            preview: file.type.startsWith('image/') ? URL.createObjectURL(file) : undefined,
            settings: { ...defaults },
        }));
        setList((list) => [...list, ...entries]);

        await Promise.all(
            picked.map(async (file, i) => {
                const key = entries[i].key;
                try {
                    const upload = await uploadFile(shop.slug, file);
                    setList((list) => list.map((e) => (e.key === key ? { ...e, upload } : e)));
                } catch (error) {
                    const message = error instanceof Error ? error.message : 'Upload failed.';
                    setList((list) => list.map((e) => (e.key === key ? { ...e, error: message } : e)));
                }
            }),
        );
    };

    const remove = (key: string, setList: React.Dispatch<React.SetStateAction<FileEntry[]>>) =>
        setList((list) => list.filter((e) => e.key !== key));

    const updateFile = (key: string, change: Partial<PrintSettings>) =>
        setFiles((list) => list.map((e) => (e.key === key ? { ...e, settings: { ...e.settings, ...change } } : e)));

    const readyFiles = files.filter((f) => f.upload);
    const readyPhotos = photos.filter((p) => p.upload);
    const uploading = [...files, ...photos].some((e) => !e.upload && !e.error);

    const total = useMemo(() => {
        const items = readyFiles.reduce(
            (sum, f) =>
                sum + itemCost(prices, paperSize, f.upload!.page_count, mode === 'UNIFORM' ? uniform : f.settings),
            0,
        );
        return items + collageCost(prices, paperSize, readyPhotos.length, perSheet);
    }, [readyFiles, readyPhotos.length, prices, paperSize, mode, uniform, perSheet]);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        setSending(true);
        router.post(
            `/s/${shop.slug}/orders`,
            {
                customer_name: name,
                customer_phone: phone,
                paper_size: paperSize,
                mode,
                note: note.trim() === '' ? null : note,
                items: readyFiles.map((f) => ({
                    upload_id: f.upload!.id,
                    ...(mode === 'UNIFORM' ? uniform : f.settings),
                })),
                collage_upload_ids: readyPhotos.map((p) => p.upload!.id),
            },
            {
                onError: (errs) => setErrors(errs),
                onFinish: () => setSending(false),
            },
        );
    };

    const canSend =
        open && !uploading && !sending && name.trim() !== '' && (readyFiles.length > 0 || readyPhotos.length > 0);
    const sheets = collageSheets(readyPhotos.length, perSheet);

    return (
        <PublicLayout title={shop.name}>
            <Head title={`Print at ${shop.name}`} />
            <Stack component="form" onSubmit={submit} spacing={4} sx={{ pb: 16 }}>
                <Box>
                    <Typography component="h1" variant="h5" sx={{ fontSize: { xs: 24, sm: 28 } }}>
                        {shop.name}
                    </Typography>
                    {shop.address && (
                        <Typography variant="body2" color="text.secondary">
                            {shop.address}
                        </Typography>
                    )}
                    {(!open || errors.shop) && (
                        <Stack spacing={1.5} sx={{ mt: 2 }}>
                            {!open && (
                                <Alert severity="warning" sx={{ borderRadius: 3 }}>
                                    This shop isn't taking online orders right now. Please ask at the counter.
                                </Alert>
                            )}
                            {errors.shop && (
                                <Alert severity="error" sx={{ borderRadius: 3 }}>
                                    {errors.shop}
                                </Alert>
                            )}
                        </Stack>
                    )}
                </Box>

                <Section step={1} title="Paper size">
                    <Box sx={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 1 }}>
                        {(Object.keys(paperLabels) as PaperSize[]).map((size) => (
                            <Choice
                                key={size}
                                selected={paperSize === size}
                                onSelect={() => setPaperSize(size)}
                                title={paperLabels[size]}
                                hint={`from ${npr(pagePrice(prices, size, { color_mode: 'BW', sides: 'DOUBLE' }))}/page`}
                                badge={
                                    size === 'A4' ? (
                                        <Chip
                                            label="Default"
                                            size="small"
                                            sx={{
                                                height: 18,
                                                fontSize: 10,
                                                fontWeight: 600,
                                                bgcolor: 'rgba(23, 89, 93, 0.1)',
                                                color: 'primary.dark',
                                                '& .MuiChip-label': { px: 0.75 },
                                            }}
                                        />
                                    ) : undefined
                                }
                            />
                        ))}
                    </Box>
                </Section>

                <Section step={2} title="How should we print your files?">
                    <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 1 }}>
                        <Choice
                            selected={mode === 'UNIFORM'}
                            onSelect={() => setMode('UNIFORM')}
                            title="Same for every file"
                            hint="One colour, sides and binding choice for the whole order."
                        />
                        <Choice
                            selected={mode === 'PER_FILE'}
                            onSelect={() => setMode('PER_FILE')}
                            title="Choose per file"
                            hint="Set colour, sides, copies and binding for each file."
                        />
                    </Box>
                    {mode === 'UNIFORM' && (
                        <Card sx={{ mt: 2, p: 2, borderRadius: 4 }}>
                            <SettingsEditor settings={uniform} onChange={(c) => setUniform((s) => ({ ...s, ...c }))} />
                        </Card>
                    )}
                </Section>

                <Section
                    step={3}
                    title="Files to print"
                    hint="PDF, JPG, PNG or WEBP, up to 25 MB each. Photos print one per page."
                >
                    {files.length > 0 && (
                        <Stack component="ul" spacing={1} sx={{ listStyle: 'none', p: 0, m: 0, mb: 1 }}>
                            {files.map((file) => (
                                <Card component="li" key={file.key} sx={{ p: 1.5, borderRadius: 4 }}>
                                    <Stack direction="row" spacing={1.5} alignItems="center">
                                        <FileBadge entry={file} />
                                        <Box sx={{ flex: 1, minWidth: 0 }}>
                                            <Typography variant="body2" fontWeight={600} noWrap title={file.name}>
                                                {file.name}
                                            </Typography>
                                            <FileStatus entry={file} />
                                        </Box>
                                        {file.upload && (
                                            <Typography
                                                variant="body2"
                                                fontWeight={700}
                                                sx={{ color: 'primary.dark', whiteSpace: 'nowrap' }}
                                            >
                                                {npr(
                                                    itemCost(
                                                        prices,
                                                        paperSize,
                                                        file.upload.page_count,
                                                        mode === 'UNIFORM' ? uniform : file.settings,
                                                    ),
                                                )}
                                            </Typography>
                                        )}
                                        <IconButton
                                            size="small"
                                            onClick={() => remove(file.key, setFiles)}
                                            aria-label={`Remove ${file.name}`}
                                            sx={{ color: 'text.disabled', '&:hover': { color: 'error.main' } }}
                                        >
                                            <CloseIcon fontSize="small" />
                                        </IconButton>
                                    </Stack>
                                    {mode === 'PER_FILE' && file.upload && (
                                        <>
                                            <Divider sx={{ my: 1.5 }} />
                                            <SettingsEditor
                                                settings={file.settings}
                                                onChange={(c) => updateFile(file.key, c)}
                                            />
                                        </>
                                    )}
                                </Card>
                            ))}
                        </Stack>
                    )}
                    <input
                        ref={fileInput}
                        type="file"
                        accept={accept}
                        multiple
                        hidden
                        onChange={(e) => add(e, setFiles)}
                    />
                    <AddButton
                        color="primary"
                        disabled={!open}
                        onClick={() => fileInput.current?.click()}
                        icon={<UploadFileOutlinedIcon />}
                    >
                        Add files
                    </AddButton>
                    {errors.items && <ErrorText>{errors.items}</ErrorText>}
                </Section>

                <Section
                    step={4}
                    title="Photo sheet (optional)"
                    hint={`Put up to ${perSheet} photos together on one colour ${paperLabels[paperSize]} sheet. Great for passport-style and project photos.`}
                >
                    {photos.length > 0 && (
                        <Card sx={{ mb: 1, p: 1.5, borderRadius: 4 }}>
                            <Box
                                sx={{
                                    display: 'grid',
                                    gridTemplateColumns: {
                                        xs: 'repeat(4, minmax(0, 1fr))',
                                        sm: 'repeat(6, minmax(0, 1fr))',
                                    },
                                    gap: 1,
                                }}
                            >
                                {photos.map((photo) => (
                                    <Box
                                        key={photo.key}
                                        sx={{
                                            position: 'relative',
                                            aspectRatio: '1 / 1',
                                            overflow: 'hidden',
                                            borderRadius: 2,
                                            bgcolor: 'grey.100',
                                        }}
                                    >
                                        {photo.preview && (
                                            <Box
                                                component="img"
                                                src={photo.preview}
                                                alt=""
                                                sx={{
                                                    display: 'block',
                                                    width: '100%',
                                                    height: '100%',
                                                    objectFit: 'cover',
                                                }}
                                            />
                                        )}
                                        {!photo.upload && !photo.error && (
                                            <Overlay sx={{ bgcolor: 'rgba(255, 255, 255, 0.6)' }}>
                                                <CircularProgress size={20} aria-label="Uploading" />
                                            </Overlay>
                                        )}
                                        {photo.error && (
                                            <Overlay
                                                title={photo.error}
                                                sx={{ bgcolor: 'rgba(254, 242, 242, 0.9)', color: 'error.dark' }}
                                            >
                                                <Stack alignItems="center" spacing={0.25}>
                                                    <ErrorOutlineIcon fontSize="small" />
                                                    <Typography variant="caption" sx={{ lineHeight: 1 }}>
                                                        Failed
                                                    </Typography>
                                                </Stack>
                                            </Overlay>
                                        )}
                                        <IconButton
                                            size="small"
                                            onClick={() => remove(photo.key, setPhotos)}
                                            aria-label="Remove photo"
                                            sx={{
                                                position: 'absolute',
                                                top: 4,
                                                right: 4,
                                                p: 0.25,
                                                color: 'common.white',
                                                bgcolor: 'rgba(0, 0, 0, 0.6)',
                                                '&:hover': { bgcolor: 'rgba(0, 0, 0, 0.75)' },
                                            }}
                                        >
                                            <CloseIcon sx={{ fontSize: 14 }} />
                                        </IconButton>
                                    </Box>
                                ))}
                            </Box>
                            <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>
                                {readyPhotos.length} photo{readyPhotos.length === 1 ? '' : 's'} on {sheets} sheet
                                {sheets === 1 ? '' : 's'} ·{' '}
                                <Box component="strong" sx={{ color: 'text.primary' }}>
                                    {npr(collageCost(prices, paperSize, readyPhotos.length, perSheet))}
                                </Box>
                            </Typography>
                        </Card>
                    )}
                    <input
                        ref={photoInput}
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        multiple
                        hidden
                        onChange={(e) => add(e, setPhotos)}
                    />
                    <AddButton
                        color="secondary"
                        disabled={!open}
                        onClick={() => photoInput.current?.click()}
                        icon={<AddPhotoAlternateOutlinedIcon />}
                    >
                        Add photos for a sheet
                    </AddButton>
                    {errors.collage_upload_ids && <ErrorText>{errors.collage_upload_ids}</ErrorText>}
                </Section>

                <Section step={5} title="Your details" hint="The shop calls out your name when your prints are ready.">
                    <Card sx={{ p: 2, borderRadius: 4 }}>
                        <Stack spacing={2}>
                            <TextField
                                label="Name"
                                value={name}
                                onChange={(e) => setName(e.target.value)}
                                required
                                autoComplete="name"
                                error={Boolean(errors.customer_name)}
                                helperText={errors.customer_name}
                                slotProps={{ htmlInput: { maxLength: 100 } }}
                            />
                            <TextField
                                label="Phone (optional)"
                                type="tel"
                                value={phone}
                                onChange={(e) => setPhone(e.target.value)}
                                autoComplete="tel"
                                error={Boolean(errors.customer_phone)}
                                helperText={errors.customer_phone}
                                slotProps={{ htmlInput: { maxLength: 20, inputMode: 'tel' } }}
                            />
                            <TextField
                                label="Note for the shop (optional)"
                                value={note}
                                onChange={(e) => setNote(e.target.value)}
                                multiline
                                minRows={2}
                                placeholder="e.g. print pages 1 to 5 only"
                                error={Boolean(errors.note)}
                                helperText={errors.note}
                                slotProps={{ htmlInput: { maxLength: 500 } }}
                            />
                        </Stack>
                    </Card>
                </Section>

                <Paper
                    square
                    elevation={0}
                    sx={{
                        position: 'fixed',
                        insetInline: 0,
                        bottom: 0,
                        zIndex: 'appBar',
                        borderTop: 1,
                        borderColor: 'divider',
                        bgcolor: 'rgba(255, 255, 255, 0.95)',
                        backdropFilter: 'blur(8px)',
                        boxShadow: '0 -4px 16px rgba(28, 25, 23, 0.06)',
                        pb: 'env(safe-area-inset-bottom)',
                    }}
                >
                    <Container maxWidth="sm">
                        <Stack direction="row" spacing={2} alignItems="center" sx={{ py: 1.5 }}>
                            <Box sx={{ flex: 1, minWidth: 0 }}>
                                <Typography variant="caption" color="text.secondary" component="p" noWrap>
                                    Estimated total · pay at the counter
                                </Typography>
                                <Typography
                                    sx={{ fontSize: 22, fontWeight: 700, lineHeight: 1.2, color: 'primary.dark' }}
                                >
                                    {npr(total)}
                                </Typography>
                            </Box>
                            <Button
                                type="submit"
                                variant="contained"
                                size="large"
                                disabled={!canSend}
                                endIcon={
                                    uploading || sending ? <CircularProgress size={16} color="inherit" /> : <SendIcon />
                                }
                                sx={{ flexShrink: 0, px: 2.5, py: 1.25, borderRadius: 3 }}
                            >
                                {uploading ? 'Uploading…' : sending ? 'Sending…' : 'Send to shop'}
                            </Button>
                        </Stack>
                    </Container>
                </Paper>
            </Stack>
        </PublicLayout>
    );
}

function Section({ step, title, hint, children }: { step: number; title: string; hint?: string; children: ReactNode }) {
    return (
        <Box component="section">
            <Stack direction="row" spacing={1.25} alignItems="center">
                <Box
                    sx={{
                        display: 'grid',
                        placeItems: 'center',
                        width: 26,
                        height: 26,
                        flexShrink: 0,
                        borderRadius: '50%',
                        bgcolor: 'primary.main',
                        color: 'primary.contrastText',
                        fontSize: 13,
                        fontWeight: 700,
                    }}
                >
                    {step}
                </Box>
                <Typography component="h2" variant="h6" sx={{ fontSize: 17, lineHeight: 1.3 }}>
                    {title}
                </Typography>
            </Stack>
            {hint && (
                <Typography variant="body2" color="text.secondary" sx={{ mt: 0.75 }}>
                    {hint}
                </Typography>
            )}
            <Box sx={{ mt: 1.5 }}>{children}</Box>
        </Box>
    );
}

function AddButton({
    color,
    disabled,
    onClick,
    icon,
    children,
}: {
    color: 'primary' | 'secondary';
    disabled: boolean;
    onClick: () => void;
    icon: ReactNode;
    children: ReactNode;
}) {
    return (
        <Button
            fullWidth
            variant="outlined"
            color={color}
            disabled={disabled}
            onClick={onClick}
            startIcon={icon}
            sx={{
                py: 2,
                borderRadius: 4,
                borderWidth: 2,
                borderStyle: 'dashed',
                bgcolor: 'background.paper',
                fontSize: 15,
                color: color === 'secondary' ? '#b86f05' : undefined,
                '&:hover': { borderWidth: 2, borderStyle: 'dashed' },
                '&.Mui-disabled': { borderWidth: 2, borderStyle: 'dashed' },
            }}
        >
            {children}
        </Button>
    );
}

function ErrorText({ children }: { children: ReactNode }) {
    return (
        <Typography variant="body2" color="error" sx={{ mt: 1 }}>
            {children}
        </Typography>
    );
}

function Overlay({ children, title, sx }: { children: ReactNode; title?: string; sx?: object }) {
    return (
        <Box title={title} sx={{ position: 'absolute', inset: 0, display: 'grid', placeItems: 'center', ...sx }}>
            {children}
        </Box>
    );
}

function FileBadge({ entry }: { entry: FileEntry }) {
    if (entry.preview) {
        return (
            <Box
                component="img"
                src={entry.preview}
                alt=""
                sx={{ width: 44, height: 44, flexShrink: 0, borderRadius: 2, objectFit: 'cover' }}
            />
        );
    }
    return (
        <Box
            sx={{
                display: 'grid',
                placeItems: 'center',
                width: 44,
                height: 44,
                flexShrink: 0,
                borderRadius: 2,
                bgcolor: '#fef2f2',
                color: '#b91c1c',
            }}
        >
            <PictureAsPdfOutlinedIcon />
        </Box>
    );
}

function FileStatus({ entry }: { entry: FileEntry }) {
    if (entry.error) {
        return (
            <Typography variant="caption" color="error" component="p">
                {entry.error}
            </Typography>
        );
    }
    if (!entry.upload) {
        return (
            <Box sx={{ pt: 0.5 }}>
                <Typography variant="caption" color="text.secondary" component="p">
                    Uploading…
                </Typography>
                <LinearProgress sx={{ mt: 0.5, height: 4, borderRadius: 2 }} />
            </Box>
        );
    }
    const pages = entry.upload.page_count;
    return (
        <Typography variant="caption" color="text.secondary" component="p">
            {pages} page{pages === 1 ? '' : 's'}
        </Typography>
    );
}

function SettingsEditor({
    settings,
    onChange,
}: {
    settings: PrintSettings;
    onChange: (change: Partial<PrintSettings>) => void;
}) {
    return (
        <Stack spacing={1.5}>
            <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 1 }}>
                {(['BW', 'COLOR'] as ColorMode[]).map((c) => (
                    <Choice
                        key={c}
                        selected={settings.color_mode === c}
                        onSelect={() => onChange({ color_mode: c })}
                        title={colorLabels[c]}
                    />
                ))}
            </Box>
            <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 1 }}>
                {(['SINGLE', 'DOUBLE'] as Sides[]).map((s) => (
                    <Choice
                        key={s}
                        selected={settings.sides === s}
                        onSelect={() => onChange({ sides: s })}
                        title={sidesLabels[s]}
                    />
                ))}
            </Box>
            <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 1, pt: 0.5 }}>
                <TextField
                    label="Copies"
                    type="number"
                    value={settings.copies}
                    onChange={(e) => onChange({ copies: Math.min(500, Math.max(1, Number(e.target.value) || 1)) })}
                    slotProps={{ htmlInput: { min: 1, max: 500, inputMode: 'numeric' } }}
                />
                <TextField
                    select
                    label="Binding"
                    value={settings.binding}
                    onChange={(e) => onChange({ binding: e.target.value as Binding })}
                    slotProps={{ select: { native: true } }}
                >
                    {(Object.keys(bindingLabels) as Binding[]).map((b) => (
                        <option key={b} value={b}>
                            {bindingLabels[b]}
                        </option>
                    ))}
                </TextField>
            </Box>
        </Stack>
    );
}
