import { createTheme } from '@mui/material/styles';

// Chhapo's look: deep teal "ink" with a warm saffron accent on paper-white.
export const theme = createTheme({
    palette: {
        primary: { main: '#17595d', dark: '#12464a', light: '#1f6f73', contrastText: '#ffffff' },
        secondary: { main: '#e08b0b', light: '#f4a52a', contrastText: '#1c1917' },
        background: { default: '#f7f5f0', paper: '#ffffff' },
        success: { main: '#2e7d32' },
    },
    shape: { borderRadius: 12 },
    typography: {
        fontFamily: "'Instrument Sans', ui-sans-serif, system-ui, sans-serif",
        button: { textTransform: 'none', fontWeight: 600 },
        h4: { fontWeight: 700 },
        h5: { fontWeight: 700 },
        h6: { fontWeight: 600 },
    },
    components: {
        MuiButton: { defaultProps: { disableElevation: true } },
        MuiCard: { defaultProps: { variant: 'outlined' } },
        MuiPaper: { styleOverrides: { outlined: { borderColor: '#e7e5e4' } } },
        MuiTextField: { defaultProps: { fullWidth: true, size: 'small' } },
    },
});
