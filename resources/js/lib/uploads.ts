import type { Upload } from '@/types';

export const acceptedTypes = ['application/pdf', 'image/jpeg', 'image/png', 'image/webp'];
export const photoTypes = ['image/jpeg', 'image/png', 'image/webp'];
const extensions: Record<string, string> = {
    pdf: 'application/pdf',
    jpg: 'image/jpeg',
    jpeg: 'image/jpeg',
    png: 'image/png',
    webp: 'image/webp',
};

// Some phones send files without a type, so fall back to the extension.
export function typeOf(file: File): string {
    if (file.type) return file.type;
    const ext = file.name.split('.').pop()?.toLowerCase() ?? '';
    return extensions[ext] ?? '';
}

export function formatSize(bytes: number): string {
    if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

// checkFile catches what the server would refuse before any data is sent, so
// nobody uploads a video over mobile data just to be told no.
export function checkFile(file: File, allowed: string[], maxKilobytes: number): string | null {
    if (!allowed.includes(typeOf(file))) {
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

function xsrfToken(): string | null {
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
