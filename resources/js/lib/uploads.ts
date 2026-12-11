import type { Upload } from '@/types';

export const acceptedTypes = ['application/pdf', 'image/jpeg', 'image/png', 'image/webp'];
export const photoTypes = ['image/jpeg', 'image/png', 'image/webp'];
// Word, PowerPoint and OpenDocument files, which the shop's server turns into
// PDFs (support/pages/office.go lists the same types).
export const officeTypes = [
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    'application/vnd.openxmlformats-officedocument.presentationml.presentation',
    'application/msword',
    'application/vnd.ms-powerpoint',
    'application/vnd.oasis.opendocument.text',
    'application/vnd.oasis.opendocument.presentation',
];
const extensions: Record<string, string> = {
    pdf: 'application/pdf',
    jpg: 'image/jpeg',
    jpeg: 'image/jpeg',
    png: 'image/png',
    webp: 'image/webp',
    docx: officeTypes[0],
    pptx: officeTypes[1],
    doc: officeTypes[2],
    ppt: officeTypes[3],
    odt: officeTypes[4],
    odp: officeTypes[5],
};

/** The file chooser's accept list: types plus extensions, for phones that don't know office types. */
export function acceptList(allowed: string[]): string {
    const exts = Object.entries(extensions)
        .filter(([, type]) => allowed.includes(type))
        .map(([ext]) => `.${ext}`);
    return [...allowed, ...exts].join(',');
}

export function isOfficeFile(file: File): boolean {
    return officeTypes.includes(typeOf(file));
}

// Some phones send files without a type, or a generic one for office
// files, so fall back to the extension.
export function typeOf(file: File): string {
    const ext = file.name.split('.').pop()?.toLowerCase() ?? '';
    if (file.type && file.type !== 'application/octet-stream' && file.type !== 'application/zip') return file.type;
    return extensions[ext] ?? file.type;
}

export function formatSize(bytes: number): string {
    if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

// checkFile catches what the server would refuse before any data is sent, so
// nobody uploads a video over mobile data just to be told no.
export function checkFile(file: File, allowed: string[], maxKilobytes: number): string | null {
    if (!allowed.includes(typeOf(file))) {
        if (officeTypes.includes(typeOf(file))) {
            return 'This shop can’t print Word or PowerPoint files online. Please save it as a PDF and add that.';
        }
        if (allowed.includes(officeTypes[0])) {
            return 'This type of file can’t be printed here. Please choose a PDF, Word, PowerPoint, JPG, PNG or WebP file.';
        }
        return allowed.includes('application/pdf')
            ? 'This type of file can’t be printed here. Please choose a PDF, JPG, PNG or WebP.'
            : 'Please choose a JPG, PNG or WebP photo.';
    }
    if (file.size > maxKilobytes * 1024) {
        return `This file is ${formatSize(file.size)}. Files can be up to ${formatSize(maxKilobytes * 1024)}.`;
    }
    return null;
}

const shrinkAbove = 1.5 * 1024 * 1024;
const maxEdge = 2500;

// shrinkPhoto scales a large phone photo down to at most 2500 px on its long
// edge as a JPEG, which still prints sharply on A4 and uploads far faster.
// Small photos, and any photo the browser can't redraw, are sent unchanged.
export async function shrinkPhoto(file: File): Promise<File> {
    if (!photoTypes.includes(typeOf(file)) || file.size <= shrinkAbove || typeof createImageBitmap !== 'function') {
        return file;
    }

    try {
        const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' });
        const scale = Math.min(1, maxEdge / Math.max(bitmap.width, bitmap.height));
        const width = Math.max(1, Math.round(bitmap.width * scale));
        const height = Math.max(1, Math.round(bitmap.height * scale));

        const canvas = document.createElement('canvas');
        canvas.width = width;
        canvas.height = height;
        const context = canvas.getContext('2d');
        if (!context) {
            bitmap.close();
            return file;
        }
        // JPEG has no transparency, so paint the paper colour first.
        context.fillStyle = '#ffffff';
        context.fillRect(0, 0, width, height);
        context.drawImage(bitmap, 0, 0, width, height);
        bitmap.close();

        const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.85));
        if (!blob || blob.size >= file.size) return file;

        const name = file.name.replace(/\.[^.]+$/, '') + '.jpg';
        return new File([blob], name, { type: 'image/jpeg', lastModified: file.lastModified });
    } catch {
        return file;
    }
}

export class UploadError extends Error {}

export function xsrfToken(): string | null {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : null;
}

function messageFor(status: number, json: Record<string, unknown> | null): string {
    const errors = (json?.errors ?? {}) as Record<string, string[] | string | undefined>;
    const first = (value: string[] | string | undefined) => (Array.isArray(value) ? value[0] : value);
    const serverMessage = first(errors.file) ?? first(errors.shop);

    if (status === 413) return 'This file is too big to upload. Please choose a smaller file.';
    if (status === 429) return 'Too many uploads in a short time. Wait a minute, then tap Retry.';
    if (serverMessage) return serverMessage;
    if (status >= 500) return 'The shop’s server had a problem. Please tap Retry.';
    return 'Upload failed. Please tap Retry.';
}

// uploadFile sends one file to the shop and reports progress from 0 to 1.
// fetch can't report upload progress, so this uses XMLHttpRequest.
export function uploadFile(slug: string, file: File, onProgress: (fraction: number) => void): Promise<Upload> {
    return new Promise((resolve, reject) => {
        const request = new XMLHttpRequest();
        request.open('POST', `/api/shops/${encodeURIComponent(slug)}/uploads`);
        request.setRequestHeader('Accept', 'application/json');
        const token = xsrfToken();
        if (token) request.setRequestHeader('X-XSRF-TOKEN', token);

        request.upload.onprogress = (event) => {
            if (event.lengthComputable && event.total > 0) onProgress(event.loaded / event.total);
        };
        request.onload = () => {
            let json: Record<string, unknown> | null = null;
            try {
                json = JSON.parse(request.responseText) as Record<string, unknown>;
            } catch {
                json = null;
            }
            if (request.status >= 200 && request.status < 300 && json) {
                resolve(json as unknown as Upload);
            } else {
                reject(new UploadError(messageFor(request.status, json)));
            }
        };
        request.onerror = () => reject(new UploadError('Upload failed. Check your internet connection and tap Retry.'));
        request.ontimeout = request.onerror;

        const body = new FormData();
        body.append('file', file);
        request.send(body);
    });
}

// pool runs tasks with at most `limit` at once, so a phone on a weak
// connection doesn't start twenty uploads together.
export function pool(limit: number) {
    let running = 0;
    const waiting: (() => void)[] = [];

    return async function run<T>(task: () => Promise<T>): Promise<T> {
        // A finished task hands its slot straight to the next waiting one.
        if (running >= limit) await new Promise<void>((resolve) => waiting.push(resolve));
        else running++;
        try {
            return await task();
        } finally {
            const next = waiting.shift();
            if (next) next();
            else running--;
        }
    };
}

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

/**
 * waitForConversion polls a Word or PowerPoint upload every 2 seconds until
 * the server has turned it into a PDF (status ready, with its page count) or
 * given up (status failed, with a message). `stopped` ends the wait early,
 * such as when the customer removes the file; it then resolves to null.
 */
export async function waitForConversion(slug: string, upload: Upload, stopped: () => boolean): Promise<Upload | null> {
    let misses = 0;
    for (;;) {
        await sleep(misses > 0 ? Math.min(15000, 2000 * 2 ** misses) : 2000);
        if (stopped()) return null;

        try {
            const response = await fetch(
                `/api/shops/${encodeURIComponent(slug)}/uploads/${encodeURIComponent(upload.id)}`,
                { headers: { Accept: 'application/json' }, credentials: 'same-origin', cache: 'no-store' },
            );
            if (response.status === 404) {
                throw new UploadError(
                    'This file is no longer on the shop’s server. Please tap Retry to send it again.',
                );
            }
            if (!response.ok) throw new Error(`status ${response.status}`);
            const latest = (await response.json()) as Upload;
            misses = 0;
            if (latest.status !== 'converting') return latest;
        } catch (error) {
            if (error instanceof UploadError) throw error;
            // A phone on a weak connection misses a few polls: keep trying,
            // more slowly, for about two minutes before giving up.
            misses++;
            if (misses > 8) {
                throw new UploadError('We lost touch with the shop while your file was converting. Please tap Retry.');
            }
        }
    }
}
