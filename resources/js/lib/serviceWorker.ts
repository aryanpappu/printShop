import { useEffect } from 'react';

/**
 * Registers the service worker (/sw.js) that caches the built assets and
 * shows an offline page when the shop's connection drops. It never caches
 * pages, order data or uploads. Only the staff pages and the order page
 * call it; `installable` also adds the web app manifest, so phones offer to
 * install the staff app from the staff pages only.
 */
export function useServiceWorker(installable = false): void {
    useEffect(() => {
        if (installable && !document.querySelector('link[rel="manifest"]')) {
            const link = document.createElement('link');
            link.rel = 'manifest';
            link.href = '/manifest.webmanifest';
            document.head.appendChild(link);
        }

        // The development server serves modules that change on every save;
        // caching them would only get in the way.
        if (!import.meta.env.PROD || !('serviceWorker' in navigator)) {
            return;
        }

        navigator.serviceWorker.register('/sw.js', { scope: '/' }).catch(() => {
            // Without the worker the app still works; it just has no
            // offline page.
        });
    }, [installable]);
}
