import { router, usePage } from '@inertiajs/react';
import LogoutIcon from '@mui/icons-material/Logout';
import Alert from '@mui/material/Alert';
import AppBar from '@mui/material/AppBar';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Container from '@mui/material/Container';
import Snackbar from '@mui/material/Snackbar';
import Toolbar from '@mui/material/Toolbar';
import Typography from '@mui/material/Typography';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';

import Logo from '@/components/Logo';

interface SharedProps {
    auth: { name: string; role: string; super_admin?: boolean; has_shop?: boolean } | null;
    [key: string]: unknown;
}

export default function StaffLayout({ children, shopName }: { children: ReactNode; shopName: string }) {
    const { props, flash, url } = usePage<SharedProps>();
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;
    const [open, setOpen] = useState(false);

    useEffect(() => setOpen(toast !== null), [toast, flash]);

    const tab = (href: string, label: string) => {
        const active = url === href || url.startsWith(href + '?');
        return (
            <Button
                href={href}
                onClick={(event) => {
                    event.preventDefault();
                    router.visit(href);
                }}
                variant={active ? 'contained' : 'text'}
                color={active ? 'primary' : 'inherit'}
                size="small"
            >
                {label}
            </Button>
        );
    };

    return (
        <Box sx={{ minHeight: '100vh', bgcolor: 'background.default' }}>
            <AppBar
                className="no-print"
                position="sticky"
                color="inherit"
                elevation={0}
                sx={{ borderBottom: 1, borderColor: 'divider' }}
            >
                <Container maxWidth="xl">
                    <Toolbar disableGutters sx={{ gap: 2, flexWrap: 'wrap', py: 1 }}>
                        <Logo />
                        <Typography variant="body2" color="text.secondary" noWrap>
                            {shopName}
                        </Typography>
                        <Box sx={{ ml: 'auto', display: 'flex', flexWrap: 'wrap', gap: 1, alignItems: 'center' }}>
                            {props.auth?.has_shop !== false && tab('/staff', 'Print queue')}
                            {props.auth?.has_shop !== false && tab('/staff/orders', 'Orders')}
                            {props.auth?.role === 'owner' && tab('/staff/settings', 'Prices & QR')}
                            {props.auth?.role === 'owner' &&
                                props.auth.has_shop !== false &&
                                tab('/staff/team', 'Team')}
                            {props.auth?.role === 'owner' &&
                                props.auth.has_shop !== false &&
                                tab('/staff/reports', 'Reports')}
                            {props.auth?.super_admin === true && tab('/admin', 'Shops')}
                            {tab('/staff/account', 'Account')}
                            <Button
                                size="small"
                                color="inherit"
                                startIcon={<LogoutIcon />}
                                onClick={() => router.post('/staff/logout')}
                            >
                                Log out
                            </Button>
                        </Box>
                    </Toolbar>
                </Container>
            </AppBar>
            <Container maxWidth="xl" sx={{ py: 3 }}>
                {children}
            </Container>
            <Snackbar
                open={open}
                autoHideDuration={3000}
                onClose={() => setOpen(false)}
                anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
            >
                <Alert severity="success" variant="filled" onClose={() => setOpen(false)}>
                    {toast}
                </Alert>
            </Snackbar>
        </Box>
    );
}
