// The app's font, served from this site (no third-party font CDN): works on
// a shop network without internet and tells no one else who visits.
import '@fontsource/instrument-sans/400.css';
import '@fontsource/instrument-sans/500.css';
import '@fontsource/instrument-sans/600.css';
import '@fontsource/instrument-sans/700.css';
import '../css/app.css';
import { createInertiaApp, http, router } from '@inertiajs/react';
import CssBaseline from '@mui/material/CssBaseline';
import { ThemeProvider } from '@mui/material/styles';

import { getLocale, isLocale, setLocale } from '@/i18n';
import { theme } from '@/theme';

// Every request names the language the page shows, so the server answers
// form errors and toasts in it (see support/i18n).
http.onRequest((config) => ({ ...config, headers: { ...config.headers, 'X-Locale': getLocale() } }));

// Keep <html lang> in step with the page's language.
router.on('navigate', (event) => {
    const locale = event.detail.page.props.locale;
    if (isLocale(locale)) {
        setLocale(locale);
        document.documentElement.lang = locale;
    }
});

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#17595d',
    },
    withApp: (app) => (
        <ThemeProvider theme={theme}>
            <CssBaseline />
            {app}
        </ThemeProvider>
    ),
});
