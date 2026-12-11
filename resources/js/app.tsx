import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import CssBaseline from '@mui/material/CssBaseline';
import { ThemeProvider } from '@mui/material/styles';

import { theme } from '@/theme';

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
