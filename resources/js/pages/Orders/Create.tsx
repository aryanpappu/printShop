import { Head, router } from '@inertiajs/react';
import AddIcon from '@mui/icons-material/Add';
import AddPhotoAlternateOutlinedIcon from '@mui/icons-material/AddPhotoAlternateOutlined';
import CloseIcon from '@mui/icons-material/Close';
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline';
import PictureAsPdfOutlinedIcon from '@mui/icons-material/PictureAsPdfOutlined';
import RefreshIcon from '@mui/icons-material/Refresh';
import RemoveIcon from '@mui/icons-material/Remove';
import SendIcon from '@mui/icons-material/Send';
import UploadFileOutlinedIcon from '@mui/icons-material/UploadFileOutlined';
import Alert from '@mui/material/Alert';
import AlertTitle from '@mui/material/AlertTitle';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import ButtonBase from '@mui/material/ButtonBase';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Container from '@mui/material/Container';
import IconButton from '@mui/material/IconButton';
import LinearProgress from '@mui/material/LinearProgress';
import Paper from '@mui/material/Paper';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useEffect, useMemo, useRef, useState } from 'react';
import type { ChangeEvent, Dispatch, FormEvent, ReactNode, SetStateAction } from 'react';

import Choice from '@/components/Choice';
import PublicLayout from '@/layouts/PublicLayout';
import { bindingLabels, colorLabels, isNepaliMobile, npr, paperLabels, sidesLabels } from '@/lib/format';
import {
    cheapestPage,
    collageCost,
    collageSheets,
    fitSettings,
    itemCost,
    offeredBindings,
    offeredColors,
    offeredSides,
    offeredSizes,
    offersCollage,
} from '@/lib/pricing';
import { acceptedTypes, checkFile, formatSize, photoTypes, pool, shrinkPhoto, uploadFile } from '@/lib/uploads';
import type { OrderMode, PaperSize, Prices, PrintSettings, Shop, Upload } from '@/types';

interface Props {
    shop: Shop;
    prices: Prices;
    photos_per_collage_sheet: number;
    max_upload_kb?: number;
}

interface FileEntry {
    key: string;
    name: string;
    // The file to send, kept so a failed upload can be retried. It is missing
    // when the file was refused before upload (wrong type or too big).
    file?: File;
    preview?: string;
    upload?: Upload;
    error?: string;
    preparing?: boolean;
    progress: number;
    settings: PrintSettings;
}

type SetList = Dispatch<SetStateAction<FileEntry[]>>;

const defaults: PrintSettings = { copies: 1, color_mode: 'BW', sides: 'SINGLE', binding: 'NONE' };
const maxCopies = 500;
const placedKeys = /^(shop|items|customer_name|customer_phone|note|collage_upload_ids(\.\d+)?)$/;
const itemKey = /^items\.(\d+)(\.|$)/;

export default function Create({
    shop,
    prices,
    photos_per_collage_sheet: perSheet,
    max_upload_kb: maxKb = 25600,
}: Props) {
    const open = shop.accepting_orders !== false;
    const sizes = offeredSizes(prices);
    const [paperSize, setPaperSize] = useState<PaperSize>(sizes.includes('A4') ? 'A4' : (sizes[0] ?? 'A4'));
    const [mode, setMode] = useState<OrderMode>('UNIFORM');
    const [uniform, setUniform] = useState<PrintSettings>(() => fitSettings(prices, paperSize, defaults));
    const [files, setFiles] = useState<FileEntry[]>([]);
    const [photos, setPhotos] = useState<FileEntry[]>([]);
    const [name, setName] = useState('');
    const [phone, setPhone] = useState('');
    const [phoneTouched, setPhoneTouched] = useState(false);
    const [note, setNote] = useState('');
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [sending, setSending] = useState(false);
    const fileInput = useRef<HTMLInputElement>(null);
    const photoInput = useRef<HTMLInputElement>(null);
    const previews = useRef(new Set<string>());
    const removed = useRef(new Set<string>());
    // The file entry behind each items.N the last time the order was sent, so
    // the server's items.N.* errors land on the right file card.
    const sentKeys = useRef<string[]>([]);
    const run = useMemo(() => pool(3), []);

    useEffect(() => {
        const urls = previews.current;
        return () => urls.forEach((url) => URL.revokeObjectURL(url));
    }, []);

    const update = (setList: SetList, key: string, change: Partial<FileEntry>) =>
        setList((list) => list.map((e) => (e.key === key ? { ...e, ...change } : e)));

    const send = (setList: SetList, key: string, original: File) =>
        run(async () => {
            if (removed.current.has(key)) return;
            update(setList, key, { error: undefined, progress: 0, preparing: true });
            const file = await shrinkPhoto(original);
            if (removed.current.has(key)) return;
            update(setList, key, { file, preparing: false });
            try {
                const upload = await uploadFile(shop.slug, file, (progress) => update(setList, key, { progress }));
                update(setList, key, { upload, progress: 1 });
            } catch (error) {
                const message = error instanceof Error ? error.message : 'Upload failed. Please tap Retry.';
                update(setList, key, { error: message });
            }
        });

    const add = (event: ChangeEvent<HTMLInputElement>, setList: SetList, allowed: string[]) => {
        const picked = Array.from(event.target.files ?? []);
        event.target.value = '';

        const entries = picked.map<FileEntry>((file) => {
            const problem = checkFile(file, allowed, maxKb);
            let preview: string | undefined;
            if (!problem && file.type.startsWith('image/')) {
                preview = URL.createObjectURL(file);
                previews.current.add(preview);
            }
            return {
                key: crypto.randomUUID(),
                name: file.name,
                file: problem ? undefined : file,
                preview,
                error: problem ?? undefined,
                preparing: !problem,
                progress: 0,
                settings: fitSettings(prices, paperSize, defaults),
            };
        });
        setList((list) => [...list, ...entries]);
        entries.forEach((entry) => {
            if (entry.file) void send(setList, entry.key, entry.file);
        });
    };

    const remove = (setList: SetList, entry: FileEntry) => {
        removed.current.add(entry.key);
        if (entry.preview) {
            URL.revokeObjectURL(entry.preview);
            previews.current.delete(entry.preview);
        }
        setList((list) => list.filter((e) => e.key !== entry.key));
    };

    const retry = (setList: SetList, entry: FileEntry) => {
        if (entry.file) void send(setList, entry.key, entry.file);
    };

    const choosePaper = (size: PaperSize) => {
        setPaperSize(size);
        setUniform((s) => fitSettings(prices, size, s));
        setFiles((list) => list.map((e) => ({ ...e, settings: fitSettings(prices, size, e.settings) })));
    };

    const updateFile = (key: string, change: Partial<PrintSettings>) =>
        setFiles((list) => list.map((e) => (e.key === key ? { ...e, settings: { ...e.settings, ...change } } : e)));

    const settingsOf = (entry: FileEntry) => (mode === 'UNIFORM' ? uniform : entry.settings);
    const readyFiles = files.filter((f) => f.upload);
    const readyPhotos = photos.filter((p) => p.upload);
    const everything = [...files, ...photos];
    const inFlight = everything.filter((e) => !e.upload && !e.error);
    const uploading = inFlight.length > 0;
    const failed = everything.some((e) => e.error);
    const collageOffered = offersCollage(prices, paperSize);
    const phoneInvalid = phone.trim() !== '' && !isNepaliMobile(phone);

    const total = useMemo(() => {
        const items = readyFiles.reduce(
            (sum, f) =>
                sum + itemCost(prices, paperSize, f.upload!.page_count, mode === 'UNIFORM' ? uniform : f.settings),
            0,
        );
        return items + collageCost(prices, paperSize, readyPhotos.length, perSheet);
    }, [readyFiles, readyPhotos.length, prices, paperSize, mode, uniform, perSheet]);

    const fileErrors: Record<string, string[]> = {};
    const otherErrors: string[] = [];
    for (const [key, message] of Object.entries(errors)) {
        const match = key.match(itemKey);
        const entryKey = match ? sentKeys.current[Number(match[1])] : undefined;
        if (entryKey && files.some((f) => f.key === entryKey)) {
            (fileErrors[entryKey] ??= []).push(message);
        } else if (!placedKeys.test(key)) {
            otherErrors.push(message);
        }
    }
    const hasErrors = Object.keys(errors).length > 0;

    const reason = (() => {
        if (!open) return "This shop isn't taking online orders right now";
        if (sizes.length === 0) return "This shop hasn't set its prices yet";
        if (everything.length === 0) return 'Add a file to continue';
        if (uploading) {
            const percent = Math.round((inFlight.reduce((sum, e) => sum + e.progress, 0) / inFlight.length) * 100);
            return `Uploading… ${percent}%`;
        }
        if (failed) return 'Retry or remove the file that didn’t upload';
        if (readyPhotos.length > 0 && !collageOffered)
            return `Photo sheets aren't available on ${paperLabels[paperSize]} paper`;
        if (name.trim() === '') return 'Enter your name';
        if (phoneInvalid) return 'Check your mobile number';
        return null;
    })();
    const canSend = reason === null && !sending;

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (!canSend) {
            setPhoneTouched(true);
            return;
        }
        setSending(true);
        setErrors({});
        sentKeys.current = readyFiles.map((f) => f.key);
        router.post(
            `/s/${shop.slug}/orders`,
            {
                customer_name: name,
                customer_phone: phone,
                paper_size: paperSize,
                mode,
                note: note.trim() === '' ? null : note,
                items: readyFiles.map((f) => ({ upload_id: f.upload!.id, ...settingsOf(f) })),
                collage_upload_ids: readyPhotos.map((p) => p.upload!.id),
            },
            {
                onError: (errs) => setErrors(errs),
                onFinish: () => setSending(false),
            },
        );
    };

    const sheets = collageSheets(readyPhotos.length, perSheet);
    const failedPhotos = photos.filter((p) => p.error);

    return (
        <PublicLayout title={shop.name}>
            <Head title={`Print at ${shop.name}`} />
            <Stack component="form" onSubmit={submit} noValidate spacing={4} sx={{ pb: hasErrors ? 30 : 16 }}>
                <Box>
                    <Typography component="h1" variant="h5" sx={{ fontSize: { xs: 24, sm: 28 } }}>
                        {shop.name}
                    </Typography>
                    {shop.address && (
                        <Typography variant="body2" color="text.secondary">
                            {shop.address}
                        </Typography>
                    )}
                    {(!open || errors.shop || sizes.length === 0) && (
                        <Stack spacing={1.5} sx={{ mt: 2 }}>
                            {!open && (
                                <Alert severity="warning" sx={{ borderRadius: 3 }}>
                                    This shop isn't taking online orders right now. Please ask at the counter.
                                </Alert>
                            )}
                            {open && sizes.length === 0 && (
                                <Alert severity="warning" sx={{ borderRadius: 3 }}>
                                    This shop hasn't set its prices yet, so it can't take online orders. Please ask at
                                    the counter.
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

                <Section
                    step={1}
                    title="Add your files"
                    hint={`PDF, JPG, PNG or WebP, up to ${formatSize(maxKb * 1024)} each. Photos print one per page.`}
                >
                    {files.length > 0 && (
                        <Stack component="ul" spacing={1} sx={{ listStyle: 'none', p: 0, m: 0, mb: 1 }}>
                            {files.map((file) => (
                                <Card
                                    component="li"
                                    key={file.key}
                                    sx={{
                                        p: 1.5,
                                        borderRadius: 4,
                                        borderColor: fileErrors[file.key] || file.error ? 'error.main' : undefined,
                                    }}
                                >
                                    <Stack direction="row" spacing={1.5} alignItems="center">
                                        <FileBadge entry={file} />
                                        <Box sx={{ flex: 1, minWidth: 0 }}>
                                            <Typography variant="body2" fontWeight={600} noWrap title={file.name}>
                                                {file.name}
                                            </Typography>
                                            <FileStatus
                                                entry={file}
                                                copies={settingsOf(file).copies}
                                                onRetry={() => retry(setFiles, file)}
                                            />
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
                                                        settingsOf(file),
                                                    ),
                                                )}
                                            </Typography>
                                        )}
                                        <IconButton
                                            size="small"
                                            onClick={() => remove(setFiles, file)}
                                            aria-label={`Remove ${file.name}`}
                                            sx={{ color: 'text.disabled', '&:hover': { color: 'error.main' } }}
                                        >
                                            <CloseIcon fontSize="small" />
                                        </IconButton>
                                    </Stack>
                                    {fileErrors[file.key]?.map((message) => (
                                        <ErrorText key={message}>{message}</ErrorText>
                                    ))}
                                </Card>
                            ))}
                        </Stack>
                    )}
                    <input
                        ref={fileInput}
                        type="file"
                        accept={acceptedTypes.join(',')}
                        multiple
                        hidden
                        onChange={(e) => add(e, setFiles, acceptedTypes)}
                    />
                    <AddButton
                        color="primary"
                        disabled={!open || sizes.length === 0}
                        onClick={() => fileInput.current?.click()}
                        icon={<UploadFileOutlinedIcon />}
                    >
                        {files.length > 0 ? 'Add more files' : 'Add files'}
                    </AddButton>
                    {errors.items && <ErrorText>{errors.items}</ErrorText>}
                </Section>

                <Section step={2} title="Print settings">
                    <Typography variant="subtitle2" component="h3" sx={{ mb: 1 }}>
                        Paper size
                    </Typography>
                    <Box
                        sx={{
                            display: 'grid',
                            gridTemplateColumns: `repeat(${Math.max(1, sizes.length)}, minmax(0, 1fr))`,
                            gap: 1,
                        }}
                    >
                        {sizes.map((size) => (
                            <Choice
                                key={size}
                                selected={paperSize === size}
                                onSelect={() => choosePaper(size)}
                                title={paperLabels[size]}
                                hint={`from ${npr(cheapestPage(prices, size))}/page`}
                                badge={size === 'A4' && sizes.length > 1 ? <DefaultChip /> : undefined}
                            />
                        ))}
                    </Box>

                    <Typography variant="subtitle2" component="h3" sx={{ mt: 2.5, mb: 1 }}>
                        Colour, sides, copies and binding
                    </Typography>
                    <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 1 }}>
                        <Choice
                            selected={mode === 'UNIFORM'}
                            onSelect={() => setMode('UNIFORM')}
                            title="Same for every file"
                            hint="One choice for the whole order."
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
                            <SettingsEditor
                                prices={prices}
                                size={paperSize}
                                settings={uniform}
                                onChange={(c) => setUniform((s) => ({ ...s, ...c }))}
                            />
                        </Card>
                    )}
                    {mode === 'PER_FILE' && files.length === 0 && (
                        <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
                            Add your files first. Each file's settings show up here.
                        </Typography>
                    )}
                    {mode === 'PER_FILE' && files.length > 0 && (
                        <Stack spacing={1} sx={{ mt: 2 }}>
                            {files.map((file) => (
                                <Card key={file.key} sx={{ p: 2, borderRadius: 4 }}>
                                    <Stack direction="row" spacing={1} alignItems="baseline" sx={{ mb: 1.5 }}>
                                        <Typography variant="body2" fontWeight={600} noWrap sx={{ flex: 1 }}>
                                            {file.name}
                                        </Typography>
                                        {file.upload && (
                                            <Typography variant="body2" fontWeight={700} sx={{ color: 'primary.dark' }}>
                                                {npr(
                                                    itemCost(prices, paperSize, file.upload.page_count, file.settings),
                                                )}
                                            </Typography>
                                        )}
                                    </Stack>
                                    <SettingsEditor
                                        prices={prices}
                                        size={paperSize}
                                        settings={file.settings}
                                        onChange={(c) => updateFile(file.key, c)}
                                    />
                                </Card>
                            ))}
                        </Stack>
                    )}
                </Section>

                <Section
                    step={3}
                    title="Photo sheet (optional)"
                    hint={
                        collageOffered
                            ? `Put up to ${perSheet} photos together on one colour ${paperLabels[paperSize]} sheet. Great for passport-style and project photos.`
                            : `This shop doesn't print photo sheets on ${paperLabels[paperSize]} paper.`
                    }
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
                                    <PhotoTile
                                        key={photo.key}
                                        photo={photo}
                                        onRemove={() => remove(setPhotos, photo)}
                                        onRetry={() => retry(setPhotos, photo)}
                                    />
                                ))}
                            </Box>
                            {failedPhotos.length > 0 && (
                                <ErrorText>
                                    {failedPhotos.length === 1
                                        ? "1 photo didn't upload: "
                                        : `${failedPhotos.length} photos didn't upload: `}
                                    {failedPhotos[0].error}
                                </ErrorText>
                            )}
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
                        accept={photoTypes.join(',')}
                        multiple
                        hidden
                        onChange={(e) => add(e, setPhotos, photoTypes)}
                    />
                    {collageOffered && (
                        <AddButton
                            color="secondary"
                            disabled={!open}
                            onClick={() => photoInput.current?.click()}
                            icon={<AddPhotoAlternateOutlinedIcon />}
                        >
                            Add photos for a sheet
                        </AddButton>
                    )}
                    {errors.collage_upload_ids && <ErrorText>{errors.collage_upload_ids}</ErrorText>}
                    {Object.entries(errors)
                        .filter(([key]) => key.startsWith('collage_upload_ids.'))
                        .slice(0, 1)
                        .map(([key, message]) => (
                            <ErrorText key={key}>{message}</ErrorText>
                        ))}
                </Section>

                <Section step={4} title="Your details" hint="The shop calls out your name when your prints are ready.">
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
                                label="Mobile number (optional)"
                                type="tel"
                                value={phone}
                                onChange={(e) => setPhone(e.target.value)}
                                onBlur={() => setPhoneTouched(true)}
                                autoComplete="tel"
                                placeholder="98XXXXXXXX"
                                error={Boolean(errors.customer_phone) || (phoneTouched && phoneInvalid)}
                                helperText={
                                    errors.customer_phone ??
                                    (phoneTouched && phoneInvalid
                                        ? 'Enter a 10-digit mobile number that starts with 98 or 97.'
                                        : "We'll text you when it's ready.")
                                }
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
                        {hasErrors && (
                            <Alert
                                severity="error"
                                onClose={() => setErrors({})}
                                sx={{ mt: 1.5, borderRadius: 3, maxHeight: 160, overflowY: 'auto' }}
                            >
                                <AlertTitle sx={{ mb: otherErrors.length > 0 ? 0.5 : 0 }}>
                                    Your order wasn't sent
                                </AlertTitle>
                                {otherErrors.length > 0 && (
                                    <Box component="ul" sx={{ m: 0, pl: 2.5 }}>
                                        {otherErrors.map((message) => (
                                            <li key={message}>{message}</li>
                                        ))}
                                    </Box>
                                )}
                                {otherErrors.length < Object.keys(errors).length && (
                                    <Typography variant="body2">
                                        Please fix the messages marked in red above.
                                    </Typography>
                                )}
                            </Alert>
                        )}
                        <Stack direction="row" spacing={2} alignItems="center" sx={{ py: 1.5 }}>
                            <Box sx={{ flex: 1, minWidth: 0 }}>
                                <Typography
                                    variant="caption"
                                    component="p"
                                    noWrap
                                    id="send-hint"
                                    sx={{
                                        color: reason ? 'text.primary' : 'text.secondary',
                                        fontWeight: reason ? 600 : 400,
                                    }}
                                >
                                    {reason ?? 'Estimated total · pay at the counter'}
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
                                aria-describedby="send-hint"
                                endIcon={
                                    uploading || sending ? <CircularProgress size={16} color="inherit" /> : <SendIcon />
                                }
                                sx={{ flexShrink: 0, px: 2.5, py: 1.25, borderRadius: 3 }}
                            >
                                {sending ? 'Sending…' : 'Send to shop'}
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

function DefaultChip() {
    return (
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
                // The theme's amber is too light for text on white (WCAG AA needs 4.5:1).
                color: color === 'secondary' ? '#8a5204' : undefined,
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

function PhotoTile({ photo, onRemove, onRetry }: { photo: FileEntry; onRemove: () => void; onRetry: () => void }) {
    return (
        <Box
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
                    sx={{ display: 'block', width: '100%', height: '100%', objectFit: 'cover' }}
                />
            )}
            {!photo.upload && !photo.error && (
                <Overlay sx={{ bgcolor: 'rgba(255, 255, 255, 0.6)' }}>
                    <CircularProgress
                        size={24}
                        variant={photo.preparing ? 'indeterminate' : 'determinate'}
                        value={Math.max(5, photo.progress * 100)}
                        aria-label={photo.preparing ? 'Preparing photo' : 'Uploading'}
                    />
                </Overlay>
            )}
            {photo.error && (
                <Overlay title={photo.error} sx={{ bgcolor: 'rgba(254, 242, 242, 0.92)', color: 'error.dark' }}>
                    {photo.file ? (
                        <ButtonBase
                            onClick={onRetry}
                            aria-label="Retry this photo"
                            sx={{ flexDirection: 'column', gap: 0.25, p: 1, borderRadius: 2 }}
                        >
                            <RefreshIcon fontSize="small" />
                            <Typography variant="caption" sx={{ lineHeight: 1, fontWeight: 600 }}>
                                Retry
                            </Typography>
                        </ButtonBase>
                    ) : (
                        <Stack alignItems="center" spacing={0.25}>
                            <ErrorOutlineIcon fontSize="small" />
                            <Typography variant="caption" sx={{ lineHeight: 1 }}>
                                Can't use
                            </Typography>
                        </Stack>
                    )}
                </Overlay>
            )}
            <IconButton
                size="small"
                onClick={onRemove}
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

function FileStatus({ entry, copies, onRetry }: { entry: FileEntry; copies: number; onRetry: () => void }) {
    if (entry.error) {
        return (
            <Stack direction="row" spacing={1} alignItems="center" sx={{ mt: 0.25 }}>
                <Typography variant="caption" color="error" component="p" sx={{ flex: 1 }}>
                    {entry.error}
                </Typography>
                {entry.file && (
                    <Button size="small" startIcon={<RefreshIcon />} onClick={onRetry} sx={{ flexShrink: 0 }}>
                        Retry
                    </Button>
                )}
            </Stack>
        );
    }
    if (!entry.upload) {
        const percent = Math.round(entry.progress * 100);
        return (
            <Box sx={{ pt: 0.5 }}>
                <Typography variant="caption" color="text.secondary" component="p">
                    {entry.preparing ? 'Preparing…' : `Uploading… ${percent}%`}
                </Typography>
                <LinearProgress
                    variant={entry.preparing ? 'indeterminate' : 'determinate'}
                    value={percent}
                    sx={{ mt: 0.5, height: 4, borderRadius: 2 }}
                />
            </Box>
        );
    }
    const pages = entry.upload.page_count;
    return (
        <Typography variant="caption" color="text.secondary" component="p">
            {pages} page{pages === 1 ? '' : 's'}
            {copies > 1 && ` × ${copies} copies`}
        </Typography>
    );
}

function SettingsEditor({
    prices,
    size,
    settings,
    onChange,
}: {
    prices: Prices;
    size: PaperSize;
    settings: PrintSettings;
    onChange: (change: Partial<PrintSettings>) => void;
}) {
    const colors = offeredColors(prices, size);
    const sides = offeredSides(prices, size, settings.color_mode);
    const bindings = offeredBindings(prices);
    const columns = (count: number) => `repeat(${Math.max(1, count)}, minmax(0, 1fr))`;

    const chooseColor = (color_mode: PrintSettings['color_mode']) =>
        onChange(fitSettings(prices, size, { ...settings, color_mode }));

    return (
        <Stack spacing={1.5}>
            <Box sx={{ display: 'grid', gridTemplateColumns: columns(colors.length), gap: 1 }}>
                {colors.map((c) => (
                    <Choice
                        key={c}
                        selected={settings.color_mode === c}
                        onSelect={() => chooseColor(c)}
                        title={colorLabels[c]}
                    />
                ))}
            </Box>
            <Box sx={{ display: 'grid', gridTemplateColumns: columns(sides.length), gap: 1 }}>
                {sides.map((s) => (
                    <Choice
                        key={s}
                        selected={settings.sides === s}
                        onSelect={() => onChange({ sides: s })}
                        title={sidesLabels[s]}
                    />
                ))}
            </Box>
            <Box
                sx={{
                    display: 'grid',
                    gridTemplateColumns: bindings.length > 1 ? { xs: '1fr', sm: '1fr 1fr' } : '1fr',
                    gap: 1.5,
                    pt: 0.5,
                }}
            >
                <CopiesStepper value={settings.copies} onChange={(copies) => onChange({ copies })} />
                {bindings.length > 1 && (
                    <TextField
                        select
                        label="Binding"
                        value={settings.binding}
                        onChange={(e) => onChange({ binding: e.target.value as PrintSettings['binding'] })}
                        slotProps={{ select: { native: true } }}
                    >
                        {bindings.map((b) => (
                            <option key={b} value={b}>
                                {bindingLabels[b]}
                            </option>
                        ))}
                    </TextField>
                )}
            </Box>
        </Stack>
    );
}

// CopiesStepper keeps a whole number from 1 to 500. While typing, the box may
// be empty; it settles back on a valid number when it loses focus.
function CopiesStepper({ value, onChange }: { value: number; onChange: (copies: number) => void }) {
    const [draft, setDraft] = useState(String(value));
    const [focused, setFocused] = useState(false);
    const shown = focused ? draft : String(value);

    const set = (copies: number) => {
        const next = Math.min(maxCopies, Math.max(1, copies));
        setDraft(String(next));
        onChange(next);
    };

    return (
        <Stack direction="row" alignItems="center" spacing={1}>
            <IconButton
                onClick={() => set(value - 1)}
                disabled={value <= 1}
                aria-label="One copy fewer"
                sx={{ border: 1, borderColor: 'grey.300', width: 48, height: 48 }}
            >
                <RemoveIcon />
            </IconButton>
            <TextField
                label="Copies"
                value={shown}
                onFocus={() => {
                    setDraft(String(value));
                    setFocused(true);
                }}
                onChange={(e) => {
                    const digits = e.target.value.replace(/\D/g, '').slice(0, 3);
                    setDraft(digits);
                    const copies = Number.parseInt(digits, 10);
                    if (copies >= 1) onChange(Math.min(maxCopies, copies));
                }}
                onBlur={() => {
                    setFocused(false);
                    const copies = Number.parseInt(draft, 10);
                    set(Number.isNaN(copies) ? value : copies);
                }}
                sx={{ flex: 1, minWidth: 72 }}
                slotProps={{
                    htmlInput: {
                        inputMode: 'numeric',
                        pattern: '[0-9]*',
                        style: { textAlign: 'center' },
                    },
                }}
            />
            <IconButton
                onClick={() => set(value + 1)}
                disabled={value >= maxCopies}
                aria-label="One copy more"
                sx={{ border: 1, borderColor: 'grey.300', width: 48, height: 48 }}
            >
                <AddIcon />
            </IconButton>
        </Stack>
    );
}
