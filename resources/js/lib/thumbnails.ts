// First-page thumbnails of PDFs, drawn in the browser with pdf.js. pdf.js is
// large, so it loads only when a thumbnail is first needed, and its worker is
// a same-origin file Vite emits with the build: the page's CSP allows
// workers from 'self' (support/security), with no eval and no WebAssembly.

import { pool } from '@/lib/uploads';

/** Files larger than this get an icon instead of a thumbnail. */
const maxBytes = 30 * 1024 * 1024;
/** Thumbnails are drawn this many CSS pixels wide (doubled for sharp screens). */
const thumbWidth = 96;

type PdfJs = typeof import('pdfjs-dist');

let library: Promise<PdfJs> | null = null;

function loadPdfJs(): Promise<PdfJs> {
    library ??= Promise.all([import('pdfjs-dist'), import('pdfjs-dist/build/pdf.worker.min.mjs?url')]).then(
        ([pdfjs, worker]) => {
            pdfjs.GlobalWorkerOptions.workerSrc = worker.default;
            return pdfjs;
        },
    );
    library.catch(() => {
        library = null;
    });
    return library;
}

// Drawing several PDFs at once makes a phone stutter, so draw one at a time.
const one = pool(1);
const cache = new Map<string, Promise<string | null>>();

export type ThumbnailSource = { key: string; file: Blob } | { key: string; url: string };

async function bytesOf(source: ThumbnailSource): Promise<ArrayBuffer | null> {
    if ('file' in source) {
        return source.file.size > maxBytes ? null : source.file.arrayBuffer();
    }
    const response = await fetch(source.url, { credentials: 'same-origin' });
    if (!response.ok) return null;
    const length = Number(response.headers.get('Content-Length') ?? '0');
    if (length > maxBytes) return null;
    return response.arrayBuffer();
}

async function draw(source: ThumbnailSource): Promise<string | null> {
    const data = await bytesOf(source);
    if (!data) return null;

    const pdfjs = await loadPdfJs();
    const task = pdfjs.getDocument({
        data: new Uint8Array(data),
        useWasm: false,
        enableXfa: false,
        stopAtErrors: false,
    });
    try {
        const document = await task.promise;
        const page = await document.getPage(1);
        const base = page.getViewport({ scale: 1 });
        const scale = (thumbWidth * 2) / base.width;
        const viewport = page.getViewport({ scale });

        const canvas = window.document.createElement('canvas');
        canvas.width = Math.max(1, Math.floor(viewport.width));
        canvas.height = Math.max(1, Math.floor(viewport.height));
        await page.render({ canvas, viewport }).promise;

        const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'));
        return blob ? URL.createObjectURL(blob) : null;
    } finally {
        await task.destroy();
    }
}

/**
 * pdfThumbnail resolves to an object URL of the first page drawn small, or
 * null when the file can't be drawn (too large, damaged or password-locked).
 * The same key is drawn once per page load.
 */
export function pdfThumbnail(source: ThumbnailSource): Promise<string | null> {
    let thumbnail = cache.get(source.key);
    if (!thumbnail) {
        thumbnail = one(() => draw(source)).catch(() => null);
        cache.set(source.key, thumbnail);
    }
    return thumbnail;
}
