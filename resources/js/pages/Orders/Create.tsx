import { Head, router } from '@inertiajs/react';
import { useMemo, useRef, useState } from 'react';
import type { ChangeEvent, FormEvent } from 'react';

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

    return (
        <PublicLayout title={shop.name}>
            <Head title={`Print at ${shop.name}`} />
            <form onSubmit={submit} className="grid gap-6 pb-32">
                <div>
                    <h1 className="text-2xl font-bold">{shop.name}</h1>
                    {shop.address && <p className="text-sm text-stone-500">{shop.address}</p>}
                </div>

                {!open && (
                    <p className="rounded-xl bg-saffron-100 px-4 py-3 text-sm text-stone-800">
                        This shop isn't taking online orders right now. Please ask at the counter.
                    </p>
                )}
                {errors.shop && <p className="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{errors.shop}</p>}

                <Section step={1} title="Paper size">
                    <div className="grid grid-cols-3 gap-2">
                        {(Object.keys(paperLabels) as PaperSize[]).map((size) => (
                            <Choice
                                key={size}
                                selected={paperSize === size}
                                onSelect={() => setPaperSize(size)}
                                title={paperLabels[size]}
                                hint={`from ${npr(pagePrice(prices, size, { color_mode: 'BW', sides: 'DOUBLE' }))}/page`}
                                badge={
                                    size === 'A4' ? (
                                        <span className="rounded bg-ink-100 px-1.5 text-[10px] text-ink-800">
                                            Default
                                        </span>
                                    ) : undefined
                                }
                            />
                        ))}
                    </div>
                </Section>

                <Section step={2} title="How should we print your files?">
                    <div className="grid gap-2 sm:grid-cols-2">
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
                    </div>
                    {mode === 'UNIFORM' && (
                        <div className="mt-4 rounded-2xl border border-stone-200 bg-white p-4">
                            <SettingsEditor settings={uniform} onChange={(c) => setUniform((s) => ({ ...s, ...c }))} />
                        </div>
                    )}
                </Section>

                <Section
                    step={3}
                    title="Files to print"
                    hint="PDF, JPG, PNG or WEBP, up to 25 MB each. Photos print one per page."
                >
                    <ul className="grid gap-2">
                        {files.map((file) => (
                            <li key={file.key} className="rounded-2xl border border-stone-200 bg-white p-4">
                                <div className="flex items-start gap-3">
                                    <FileBadge entry={file} />
                                    <div className="min-w-0 flex-1">
                                        <p className="truncate font-medium">{file.name}</p>
                                        <FileStatus entry={file} />
                                    </div>
                                    {file.upload && (
                                        <span className="text-sm font-semibold text-ink-800">
                                            {npr(
                                                itemCost(
                                                    prices,
                                                    paperSize,
                                                    file.upload.page_count,
                                                    mode === 'UNIFORM' ? uniform : file.settings,
                                                ),
                                            )}
                                        </span>
                                    )}
                                    <button
                                        type="button"
                                        onClick={() => remove(file.key, setFiles)}
                                        className="text-sm text-stone-400 hover:text-red-600"
                                        aria-label={`Remove ${file.name}`}
                                    >
                                        ✕
                                    </button>
                                </div>
                                {mode === 'PER_FILE' && file.upload && (
                                    <div className="mt-3 border-t border-stone-100 pt-3">
                                        <SettingsEditor
                                            settings={file.settings}
                                            onChange={(c) => updateFile(file.key, c)}
                                        />
                                    </div>
                                )}
                            </li>
                        ))}
                    </ul>
                    <input
                        ref={fileInput}
                        type="file"
                        accept={accept}
                        multiple
                        hidden
                        onChange={(e) => add(e, setFiles)}
                    />
                    <button
                        type="button"
                        disabled={!open}
                        onClick={() => fileInput.current?.click()}
                        className="mt-2 w-full rounded-2xl border-2 border-dashed border-ink-600/40 bg-white px-4 py-5 font-semibold text-ink-700 hover:border-ink-600 disabled:opacity-50"
                    >
                        + Add files
                    </button>
                    {errors.items && <p className="mt-2 text-sm text-red-600">{errors.items}</p>}
                </Section>

                <Section
                    step={4}
                    title="Photo sheet (optional)"
                    hint={`Put up to ${perSheet} photos together on one colour ${paperLabels[paperSize]} sheet. Great for passport-style and project photos.`}
                >
                    {photos.length > 0 && (
                        <div className="mb-3 rounded-2xl border border-stone-200 bg-white p-3">
                            <div className="grid grid-cols-4 gap-2 sm:grid-cols-6">
                                {photos.map((photo) => (
                                    <div
                                        key={photo.key}
                                        className="relative aspect-square overflow-hidden rounded-lg bg-stone-100"
                                    >
                                        {photo.preview && (
                                            <img src={photo.preview} alt="" className="size-full object-cover" />
                                        )}
                                        {!photo.upload && !photo.error && (
                                            <span className="absolute inset-0 grid place-items-center bg-white/60 text-xs">
                                                …
                                            </span>
                                        )}
                                        {photo.error && (
                                            <span
                                                title={photo.error}
                                                className="absolute inset-0 grid place-items-center bg-red-50/90 text-xs text-red-700"
                                            >
                                                Failed
                                            </span>
                                        )}
                                        <button
                                            type="button"
                                            onClick={() => remove(photo.key, setPhotos)}
                                            className="absolute top-1 right-1 grid size-5 place-items-center rounded-full bg-black/60 text-[10px] text-white"
                                            aria-label="Remove photo"
                                        >
                                            ✕
                                        </button>
                                    </div>
                                ))}
                            </div>
                            <p className="mt-3 text-sm text-stone-600">
                                {readyPhotos.length} photo{readyPhotos.length === 1 ? '' : 's'} on{' '}
                                {collageSheets(readyPhotos.length, perSheet)} sheet
                                {collageSheets(readyPhotos.length, perSheet) === 1 ? '' : 's'} ·{' '}
                                <strong>{npr(collageCost(prices, paperSize, readyPhotos.length, perSheet))}</strong>
                            </p>
                        </div>
                    )}
                    <input
                        ref={photoInput}
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        multiple
                        hidden
                        onChange={(e) => add(e, setPhotos)}
                    />
                    <button
                        type="button"
                        disabled={!open}
                        onClick={() => photoInput.current?.click()}
                        className="w-full rounded-2xl border-2 border-dashed border-saffron-400/60 bg-white px-4 py-4 font-semibold text-saffron-500 hover:border-saffron-500 disabled:opacity-50"
                    >
                        + Add photos for a sheet
                    </button>
                    {errors.collage_upload_ids && (
                        <p className="mt-2 text-sm text-red-600">{errors.collage_upload_ids}</p>
                    )}
                </Section>

                <Section step={5} title="Your details" hint="The shop calls out your name when your prints are ready.">
                    <div className="grid gap-3 rounded-2xl border border-stone-200 bg-white p-4">
                        <Field label="Name" error={errors.customer_name}>
                            <input
                                value={name}
                                onChange={(e) => setName(e.target.value)}
                                maxLength={100}
                                required
                                className="rounded-lg border border-stone-300 px-3 py-2"
                            />
                        </Field>
                        <Field label="Phone (optional)" error={errors.customer_phone}>
                            <input
                                value={phone}
                                onChange={(e) => setPhone(e.target.value)}
                                inputMode="tel"
                                maxLength={20}
                                className="rounded-lg border border-stone-300 px-3 py-2"
                            />
                        </Field>
                        <Field label="Note for the shop (optional)" error={errors.note}>
                            <textarea
                                value={note}
                                onChange={(e) => setNote(e.target.value)}
                                maxLength={500}
                                rows={2}
                                placeholder="e.g. print pages 1 to 5 only"
                                className="rounded-lg border border-stone-300 px-3 py-2"
                            />
                        </Field>
                    </div>
                </Section>

                <div className="fixed inset-x-0 bottom-0 border-t border-stone-200 bg-white/95 backdrop-blur">
                    <div className="mx-auto flex max-w-2xl items-center gap-4 px-4 py-3">
                        <div className="flex-1">
                            <p className="text-xs text-stone-500">Estimated total · pay at the counter</p>
                            <p className="text-xl font-bold text-ink-800">{npr(total)}</p>
                        </div>
                        <button
                            type="submit"
                            disabled={!canSend}
                            className="rounded-xl bg-ink-700 px-5 py-3 font-semibold text-white disabled:opacity-50"
                        >
                            {uploading ? 'Uploading…' : sending ? 'Sending…' : 'Send to shop'}
                        </button>
                    </div>
                </div>
            </form>
        </PublicLayout>
    );
}

function Section({
    step,
    title,
    hint,
    children,
}: {
    step: number;
    title: string;
    hint?: string;
    children: React.ReactNode;
}) {
    return (
        <section>
            <h2 className="flex items-center gap-2 font-semibold">
                <span className="grid size-6 place-items-center rounded-full bg-ink-700 text-xs text-white">
                    {step}
                </span>
                {title}
            </h2>
            {hint && <p className="mt-1 text-sm text-stone-500">{hint}</p>}
            <div className="mt-3">{children}</div>
        </section>
    );
}

function Field({ label, error, children }: { label: string; error?: string; children: React.ReactNode }) {
    return (
        <label className="grid gap-1 text-sm font-medium">
            {label}
            {children}
            {error && <span className="text-xs font-normal text-red-600">{error}</span>}
        </label>
    );
}

function FileBadge({ entry }: { entry: FileEntry }) {
    if (entry.preview) {
        return <img src={entry.preview} alt="" className="size-10 rounded-lg object-cover" />;
    }
    return (
        <span className="grid size-10 place-items-center rounded-lg bg-red-50 text-[10px] font-bold text-red-700">
            PDF
        </span>
    );
}

function FileStatus({ entry }: { entry: FileEntry }) {
    if (entry.error) return <p className="text-xs text-red-600">{entry.error}</p>;
    if (!entry.upload) return <p className="text-xs text-stone-500">Uploading…</p>;
    const pages = entry.upload.page_count;
    return (
        <p className="text-xs text-stone-500">
            {pages} page{pages === 1 ? '' : 's'}
        </p>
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
        <div className="grid gap-3">
            <div className="grid grid-cols-2 gap-2">
                {(['BW', 'COLOR'] as ColorMode[]).map((c) => (
                    <Choice
                        key={c}
                        selected={settings.color_mode === c}
                        onSelect={() => onChange({ color_mode: c })}
                        title={colorLabels[c]}
                    />
                ))}
            </div>
            <div className="grid grid-cols-2 gap-2">
                {(['SINGLE', 'DOUBLE'] as Sides[]).map((s) => (
                    <Choice
                        key={s}
                        selected={settings.sides === s}
                        onSelect={() => onChange({ sides: s })}
                        title={sidesLabels[s]}
                    />
                ))}
            </div>
            <div className="flex flex-wrap items-center gap-3 text-sm">
                <label className="flex items-center gap-2">
                    Copies
                    <input
                        type="number"
                        min={1}
                        max={500}
                        value={settings.copies}
                        onChange={(e) => onChange({ copies: Math.min(500, Math.max(1, Number(e.target.value) || 1)) })}
                        className="w-20 rounded-lg border border-stone-300 px-2 py-1.5"
                    />
                </label>
                <label className="flex items-center gap-2">
                    Binding
                    <select
                        value={settings.binding}
                        onChange={(e) => onChange({ binding: e.target.value as Binding })}
                        className="rounded-lg border border-stone-300 px-2 py-1.5"
                    >
                        {(Object.keys(bindingLabels) as Binding[]).map((b) => (
                            <option key={b} value={b}>
                                {bindingLabels[b]}
                            </option>
                        ))}
                    </select>
                </label>
            </div>
        </div>
    );
}
